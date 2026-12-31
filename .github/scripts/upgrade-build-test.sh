#!/usr/bin/env bash
# Exercise the actual fetch, tag peeling and detached checkout using an offline fixture.
set -euo pipefail
cd "$(dirname "$0")/../.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export RUNNER_TEMP="$tmp"
export GIT_CONFIG_GLOBAL="$tmp/config" GIT_CONFIG_NOSYSTEM=1
git config --global user.name Test
git config --global user.email test@example.invalid
git config --global "url.file://$tmp/gaia.insteadOf" https://github.com/cosmos/gaia.git
git init -q "$tmp/gaia"
git -C "$tmp/gaia" commit -qm fixture --allow-empty
git -C "$tmp/gaia" tag -a v1.2.3 -m annotated
git -C "$tmp/gaia" tag v1.2.4
export CHAIN=gaia TAG=v1.2.3 COMMIT REQUEST
export REAL_RECIPE="$tmp/recipe-fixture"
go build -mod=readonly -o "$REAL_RECIPE" ./cmd/upgrade-recipe
COMMIT=$(git -C "$tmp/gaia" rev-parse HEAD)
request_id() {
  printf '%s\n%s\n%s' "$CHAIN" "$TAG" "$COMMIT" | sha256sum | cut -d' ' -f1
}
REQUEST=$(request_id)
mkdir "$tmp/bin"
export PATH="$tmp/bin:$PATH"
cat > "$tmp/bin/go" <<'MOCK'
#!/usr/bin/env bash
set -eu
[[ $1 == build && $3 == -o ]]
if [[ $5 == ./cmd/upgrade-recipe ]]; then cp "$REAL_RECIPE" "$4"; exit; fi
cat > "$4" <<'BUILD'
#!/usr/bin/env bash
set -eu
[[ $(git rev-parse HEAD) == "$COMMIT" ]]
[[ "$*" == "build --local --skip --chain $EXPECTED_NAME --file $EXPECTED_FILE --git-ref $TAG --tag $COMMIT "* ]]
[[ "$*" != *--dockerfile* && "$*" != *--build-env* && "$*" != *--build-target* ]]
BUILD
chmod +x "$4"
MOCK
cat > "$tmp/bin/docker" <<'MOCK'
#!/usr/bin/env bash
set -eu
case $1 in
 image) echo linux/amd64 ;;
 run) [[ "$*" == *"--entrypoint $EXPECTED_BINARY $CHAIN:$COMMIT version" ]]; echo "${VERSION:-$TAG}" ;;
 tag) [[ $2 == "$EXPECTED_NAME:$COMMIT" && $3 == "$CHAIN:$COMMIT" ]] ;;
 save) touch "$3" ;;
 *) exit 1 ;;
esac
MOCK
chmod +x "$tmp/bin/"*
check() {
 local recipe
 recipe=$("$REAL_RECIPE" "$PWD/chains" "$CHAIN") || return
 export EXPECTED_NAME EXPECTED_FILE EXPECTED_BINARY
 EXPECTED_NAME=$(jq -r .name <<< "$recipe")
 EXPECTED_FILE=$(jq -r .file <<< "$recipe")
 EXPECTED_BINARY=$(jq -r .binary <<< "$recipe")
 git config --global "url.file://$tmp/gaia.insteadOf" "https://github.com/$(jq -r .repository <<< "$recipe").git"
 bash .github/scripts/upgrade-build.sh
}
reject() {
  if check; then echo "Invalid input unexpectedly succeeded" >&2; exit 1; fi
}
for CHAIN in gaia orai oraichain provenance terra terra-classic osmosis; do
 REQUEST=$(request_id)
 check
 [[ -f "$tmp/image.tar" ]]
done
CHAIN=gaia
REQUEST=$(request_id)
CHAIN=other reject
TAG='v1.2.3; echo hello' reject
REQUEST=bad reject
VERSION=v0.0.0 reject
TAG=v1.2.4
REQUEST=$(request_id)
check
COMMIT=0000000000000000000000000000000000000000
REQUEST=$(request_id)
reject
