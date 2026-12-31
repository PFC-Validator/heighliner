#!/usr/bin/env bash
# Executed only on the read-only runner. Never run a chain binary in the publish job.
set -euo pipefail

case "$CHAIN" in
  gaia) repo=cosmos/gaia; binary=gaiad ;;
  *) echo "Unsupported chain" >&2; exit 1 ;;
esac
[[ "$TAG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9][a-zA-Z0-9.-]*)?$ ]]
[[ "$COMMIT" =~ ^[0-9a-f]{40}$ ]]
expected=$(printf '%s\n%s\n%s' "$CHAIN" "$TAG" "$COMMIT" | sha256sum | cut -d' ' -f1)
[[ "$REQUEST" == "$expected" ]] || { echo "Invalid request ID" >&2; exit 1; }

# Fetch only the tag into a new checkout. Peel annotated tags and compare before building.
source_dir=$(mktemp -d "$RUNNER_TEMP/source.XXXXXXXX")
git -C "$source_dir" init --quiet
git -C "$source_dir" fetch --depth=1 --no-tags "https://github.com/$repo.git" "refs/tags/$TAG:refs/tags/$TAG"
[[ "$(git -C "$source_dir" rev-parse "refs/tags/$TAG^{commit}")" == "$COMMIT" ]] || {
  echo "Source tag does not match requested commit" >&2
  exit 1
}
git -C "$source_dir" checkout --quiet --detach "$COMMIT"
go build -mod=readonly -o "$RUNNER_TEMP/heighliner" .
config="$PWD/chains/$CHAIN.yaml"
cd "$source_dir"
# The cargo template clones by name. Only the embedded local Cosmos template builds
# the exact detached checkout here. Pass the trusted recipe explicitly.
"$RUNNER_TEMP/heighliner" build --local --skip --chain "$CHAIN" --file "$config" \
  --dockerfile cosmos --tag "$COMMIT" --go-version 1.27.5 --alpine-version 3.24 \
  --build-env 'LEDGER_ENABLED=false BUILD_TAGS=muslc' \
  --build-target "make install VERSION=$TAG COMMIT=$COMMIT"

image="$CHAIN:$COMMIT"
[[ "$(docker image inspect --format '{{.Os}}/{{.Architecture}}' "$image")" == linux/amd64 ]]
version=$(timeout 60 docker run --rm --network none --cap-drop ALL --security-opt=no-new-privileges \
  --user 1025:1025 --entrypoint "/bin/$binary" "$image" version)
[[ "${version#v}" == "${TAG#v}" ]] || { echo "Unexpected chain binary version" >&2; exit 1; }
docker save --output "$RUNNER_TEMP/image.tar" "$image"
