
🌌 Why use Heighliner?
=============================

![Heighliner photo](https://static.wikia.nocookie.net/dune/images/7/72/51mMK0akBOL._AC_SY400_-1.jpg/revision/latest)

We built Heighliner to streamline the management and building of production-grade container images for blockchain node software, Cosmos and beyond.

🌌🌌 Who benefits from Heighliner?
=============================

Heighliner container images are useful for anyone who's responsible for infrastructure deployments like

- validator + [horcrux](https://github.com/strangelove-ventures/horcrux),
- full nodes,
- archive nodes,
- end-to-end testing ([interchaintest](https://github.com/strangelove-ventures/interchaintest)),
- and more.

🌌🌌🌌 What does Heighliner do?
=============================

Heighliner images are minimally constructed from scratch images, packaging only the chain binary and a useful reduced set of busybox utilities.

This repository has a CI/CD pipeline to automatically build images when new git tags are detected on the chain repos in [chains/](chains). These images are hosted as packages in the Github Container Registry (ghcr) [here](https://github.com/orgs/PFC-Validator/packages?repo_name=heighliner)



🌌🌌🌌🌌 How do I use Heighliner?
=============================

## Add a New Chain

To add a chain to the heighliner built-in configuration and have your chain images available on our repository's [ghcr](https://github.com/orgs/PFC-Validator/packages?repo_name=heighliner), submit a PR adding it to the [chains directory](chains) so it will be included in the automatic builds.

For further instructions see: [addChain.md](./addChain.md)

## Add Heighliner Images to your Chain Repo

To publish heighliner images on your chain repository and/or incorporate heighliner images into your chain repo's CI/CD flow, see [heighliner-build-action](https://github.com/strangelove-ventures/heighliner-build-action)

## Build Your Own

If you would like to build the images yourself, heighliner is a CLI tool to help you do so.
Download the latest [release](https://github.com/strangelove-ventures/heighliner/releases), or build it yourself with:

```shell
make build
```

## Build and put binary in path. 

If you would like to build an image and put it in your local path , you can do the following.

```shell
make install
```



#### Example: build the docker image for gaia v6.0.0:

```shell
heighliner build --chain gaia --git-ref v6.0.0
```

Docker image `heighliner/gaia:v6.0.0` will now be available in your local docker images

#### Example: Cosmos SDK chain development cycle, build a local repository

```shell
cd ~/gaia-fork
heighliner build -c gaia --local
```

Docker image `gaia:local` will be built and stored in your local docker images.

#### Example: Build from a Github fork

```shell
cd ~/gaia-fork
heighliner build -c gaia -o strangelove-ventures -g working_branch -t image_tag
```

Heighliner will build the `working_branch` branch from the `strangelove-ventures/gaia` github organization/repository. Docker image `gaia:image_tag` will be stored in your local docker images.

#### Example: build with all overrides.

Heighliner can build without a chain present in chains.yaml if the necessary flags are provided.

```shell
heighliner build -c somegaia -o somefork --repo gaia --dockerfile cosmos --build-target "make install" --build-env "LEDGER_ENABLED=false BUILD_TAGS=muslc" --binaries "/go/bin/gaiad" -g v8.0.0 -t v8.0.0-somefork
```

Docker image `somegaia:v8.0.0-somefork` will be built and stored in your local docker images.

#### Example: build and push the gaia v6.0.0 docker image to ghcr:

```shell
# docker login ...
heighliner build -r ghcr.io/strangelove-ventures/heighliner -c gaia -g v6.0.0
```

Docker image `ghcr.io/strangelove-ventures/heighliner/gaia:v6.0.0` will be built and pushed to ghcr.io

#### Example: build and push last n releases of osmosis chain

```shell
# docker login ...
heighliner build -r ghcr.io/strangelove-ventures/heighliner -c osmosis -n 3
```

heighliner will fetch the last 3 osmosis release tags from github, build docker images, and push them, e.g.:
- `ghcr.io/strangelove-ventures/heighliner/osmosis:v6.1.0`
- `ghcr.io/strangelove-ventures/heighliner/osmosis:v6.0.0`
- `ghcr.io/strangelove-ventures/heighliner/osmosis:v5.0.0`

#### Example: build and push last n releases of all chains

This will make a request to each chain's Github repository to fetch all recent releases. Github rate-limits unauthenticated requests to 60 requests per hour. Authenticated requests have either 1000 (personal) or 15000 (enterprise) per hour. To add Github API authentication, set the `GH_USER` and `GH_PAT` environment variables with your Github username and Github Personal Access Token (PAT), respectively.

```shell
# docker login ...
export GH_USER=github_username GH_PAT=github_personal_access_token
heighliner build -r ghcr.io/strangelove-ventures/heighliner -n 3
```

heighliner will fetch the last 3 release tags from github for all chains in [chains](chains), build docker images, and push them.



🌌🌌🌌🌌🌌 Extras
=============================

## Cross compiling
Depends on docker [buildkit](https://github.com/moby/buildkit). Requires `buildkitd` server to be running.
Pass `-b` flag to use buildkit.

The build will look for the local buildkit unix socket by default. Change address with `--buildkit-addr` flag.

Customize the platform(s) to be built with the `--platform` flag.

#### Example: build x64 and arm64 docker images for gaia v7.0.1:

```shell
heighliner build -b -c gaia -g v7.0.1
```

Docker images for `heighliner/gaia:v7.0.1` will now be available in your local docker. The manifest for the tag will contain both amd64 and arm64 images.

#### Example: Use custom buildkit server, build x64 and arm64 docker images for gaia v7.0.1, and push:

```shell
heighliner build -b --buildkit-addr tcp://192.168.1.5:8125 -c gaia -g v7.0.1 -r ghcr.io/strangelove-ventures/heighliner
```

Docker images for `heighliner/gaia:v7.0.1` will be built on the remote buildkit server and then pushed to the container repository. The manifest for the tag will contain both amd64 and arm64 images.


## PFC scheduled upgrades

The [upgrade workflow](.github/workflows/upgrade-build.yml) accepts a
`workflow_dispatch` on `PFC-Validator/heighliner` main. Grant dispatch and
artifact read access only to trusted operators or the upgrade watcher.
The request hash correlates runs and inputs. It does not authorize a build.

| Input | Meaning |
| --- | --- |
| `chain` | Catalog name or single-entry filename, e.g. `gaia`, `orai`, `provenance`, `terra` (linux/amd64) |
| `tag` | Upstream release tag from the selected catalog repository |
| `commit` | Reviewed 40-character lowercase source commit, after peeling any annotated tag |
| `request` | Lowercase SHA-256 hex of the three preceding values separated by LF, without a trailing newline |

The watcher can calculate the request with
`printf '%s\n%s\n%s' "$chain" "$tag" "$commit" | sha256sum | cut -d' ' -f1`.
A fresh read-only build runner verifies the upstream tag and uses the detached
checkout with the catalog's Cosmos, Cargo or Avalanche native local template.
Build targets, environment, pre-build steps, binary paths and library settings
come from that reviewed recipe. It checks the primary binary version
as UID and GID 1025. A separate runner scans the same archive before registry
login. Fixable HIGH findings are reported. Fixable CRITICAL findings and
scanner errors stop publication.

The workflow serializes publication per commit and refuses to overwrite a
commit tag. Limit package write access to this publisher. Configure GHCR
access for the cluster before using a new package. Consume only a successful
main run named `upgrade-<request>`. Check `request.txt` in its `upgrade-image`
artifact against the expected request. Use `digest.txt` from the same artifact
to pin `ghcr.io/pfc-validator/heighliner/<selector>:<commit>@sha256:<digest-hex>`.
Retain the digest in GitOps before the artifact expires. If the tag exists but
the receipt is missing, verify provenance manually before proceeding.

### Selecting a catalog entry

The `chain` input resolves a YAML entry's `name`, or its filename when the file
contains one entry. For example `orai` and `oraichain` both select
[chains/orai.yaml](chains/orai.yaml). The selected name controls the build;
the supplied selector controls the published image path. Use the same selector
in watcher configuration and keep it stable across polls.

[Provenance](chains/provenance.yaml), [Terra](chains/terra.yaml) and
[Terra Classic](chains/terra-classic.yaml) retain their own source repositories,
binaries and build settings. Adding a compatible entry to `chains/` needs no
new workflow allowlist. Pin the reviewed builder commit before using it.

Gaia uses the Cosmos template with the muslc build tag and static WasmVM.
Its Go workspace is `/go`, so the native install produces `/go/bin/gaiad`.
The local template passes the verified tag to the build as `VERSION`.

The automated lane requires a public GitHub source repository and a Cosmos,
Cargo or Avalanche recipe. The checkout is verified against the requested commit;
the recipe still determines how binaries are obtained. For example, Carbon
downloads a release binary. Review recipe-specific provenance and dependency
downloads before authorizing a release; checkout verification alone does not
prove that every binary was compiled from that source. The imported template is rejected.
Binary renames must use a plain filename, such as `/go/bin/node:renamed`,
which becomes `/bin/renamed` in the final image. The selector rejects path
destinations for every binary because those copies stay in the build stage.
The first declared binary is the smoke-test binary (including any rename); its
`version` output must equal the requested release tag after stripping one leading
`v`. Recipes with a different version interface need an explicit adapter before
use. A catalog entry describes a build, not proof of Cosmos SDK upgrade API
compatibility or successful production bootstrap. Test a real release before
rollout; the offline fixture does not compile the chain.

Run `go test ./...`, `bash .github/scripts/upgrade-build-test.sh`, `actionlint`
and `shellcheck` for changes to this path. PR CI runs the Go tests and offline
fixture, including Gaia, Orai aliases, Provenance, Terra and Osmosis.
