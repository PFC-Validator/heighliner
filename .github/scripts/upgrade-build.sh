#!/usr/bin/env bash
# Executed only on the read-only runner. Never run a chain binary in the publish job.
set -euo pipefail

[[ "$CHAIN" =~ ^[a-z0-9]+([_-][a-z0-9]+)*$ ]]
[[ "$TAG" =~ ^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$ ]]
[[ "$COMMIT" =~ ^[0-9a-f]{40}$ ]]
git check-ref-format "refs/tags/$TAG"
expected=$(printf '%s\n%s\n%s' "$CHAIN" "$TAG" "$COMMIT" | sha256sum | cut -d' ' -f1)
[[ "$REQUEST" == "$expected" ]] || { echo "Invalid request ID" >&2; exit 1; }

# Resolve source, template, build flags and primary binary from the pinned catalog.
# No proposal-supplied repository, command or Dockerfile is accepted.
go build -mod=readonly -o "$RUNNER_TEMP/upgrade-recipe" ./cmd/upgrade-recipe
recipe=$("$RUNNER_TEMP/upgrade-recipe" "$PWD/chains" "$CHAIN")
repo=$(jq -er .repository <<< "$recipe")
binary=$(jq -er .binary <<< "$recipe")
name=$(jq -er .name <<< "$recipe")
config=$(jq -er .file <<< "$recipe")

# Fetch only the tag into a new checkout. Peel annotated tags and compare before building.
source_dir=$(mktemp -d "$RUNNER_TEMP/source.XXXXXXXX")
git -C "$source_dir" init --quiet
git -C "$source_dir" remote add origin "https://github.com/$repo.git"
git -C "$source_dir" fetch --depth=1 --no-tags origin "refs/tags/$TAG:refs/tags/$TAG"
[[ "$(git -C "$source_dir" rev-parse "refs/tags/$TAG^{commit}")" == "$COMMIT" ]] || {
  echo "Source tag does not match requested commit" >&2
  exit 1
}
git -C "$source_dir" checkout --quiet --detach "$COMMIT"
git -C "$source_dir" submodule update --init --recursive
go build -mod=readonly -o "$RUNNER_TEMP/heighliner" .
cd "$source_dir"
# Native local templates build this exact checkout and preserve catalog settings.
"$RUNNER_TEMP/heighliner" build --local --skip --chain "$name" --file "$config" \
  --git-ref "$TAG" --tag "$COMMIT" --go-version 1.27.5 --alpine-version 3.24
if [[ "$name" != "$CHAIN" ]]; then docker tag "$name:$COMMIT" "$CHAIN:$COMMIT"; fi

image="$CHAIN:$COMMIT"
[[ "$(docker image inspect --format '{{.Os}}/{{.Architecture}}' "$image")" == linux/amd64 ]]
version=$(timeout 60 docker run --rm --network none --cap-drop ALL --security-opt=no-new-privileges \
  --user 1025:1025 --entrypoint "$binary" "$image" version)
[[ "${version#v}" == "${TAG#v}" ]] || { echo "Unexpected chain binary version" >&2; exit 1; }
docker save --output "$RUNNER_TEMP/image.tar" "$image"
