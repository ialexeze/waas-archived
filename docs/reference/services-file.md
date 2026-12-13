# The services file

A services file lists what repositories deliver. It lives in the GitOps repository (or a service repository, with `--services-from repository`), either as a repository's own file, named as the repository, or as entries in a shared catalog many repositories use. It is YAML or JSON, by its extension. Where a path is asked for, the extension may be left off: `services` reads whichever of `services.yaml`, `services.yml` and `services.json` exists, and it is an error for more than one to.

```yaml
metadata:
  deliver_on: merged
  signing: { keyless: { enabled: true } }
  environments:
    - { name: staging, branch: dev, domain: shop-staging, build_configuration: Release, deliver_on: push }
    - { name: production, branch: main, domain: shop, build_configuration: Release }

repositories:
  shop-web: { project: { type: nx, version: "22" } }
  shop-api:
    project: { type: dotnet, version: "9.0.x" }
    values: { image: { repository: image.repository, tag: image.tag } }

services:
  - { repository: shop-web, name: storefront }
  - { repository: shop-web, name: admin, environments: [staging] }
  - repository: shop-api
    name: api
    directory: src/Api
    tests:
      - { name: unit, run: dotnet test }
      - { name: smoke, jig: test/jig.yaml, phase: post_build }
```

`waas validate` checks a file and lists every problem at once: first its shape (a field the file doesn't declare, or a value of the wrong kind, each with the line it is on), then, once that is right, what it says. `plan` and `deliver` check what they read the same way.

The GitOps repository's file may also hold a `policy`: the platform's rules for what may be delivered ([Policy](#policy)).

A field this page doesn't list is refused, so a misspelt one never goes unnoticed. A team's own fields go under `extra`, on an entry, a repository or the metadata ([Your own fields](#your-own-fields)).

## `metadata`

| Field | Default | What it is |
|---|---|---|
| `environments` | staging on `dev`, production on `main` | where services deliver, in promotion order ([Environments](#environments)) |
| `default_environments` | every environment | where an entry without `environments` delivers |
| `deliver_on` | `merged` | which pushes deliver, for every environment that doesn't say ([Which pushes deliver](#which-pushes-deliver)) |
| `signing` | none | how images are signed ([Signing](#signing)) |
| `description`, `notes`, `maintainer`, `requires` | | for the people who read the file; WaaS doesn't act on them |
| `extra` | | your own fields ([Your own fields](#your-own-fields)) |

## Environments

```yaml
environments:
  - { name: staging, branch: dev, domain: shop-staging, build_configuration: Release }
  - { name: production, branch: main, domain: shop, build_configuration: Release }
```

| Field | What it is |
|---|---|
| `name` | the environment, such as `staging` |
| `branch` | the branch that delivers to it; a push to any other branch delivers nothing |
| `domain` | completes each service's values key, `<name>-<domain>` (the name alone when empty) |
| `build_configuration` | passed to the build: .NET's configuration |
| `deliver_on` | which pushes to `branch` deliver; this environment's own wins over `metadata.deliver_on` |
| `values` | where images are written in this environment ([Where the image is written](#where-the-image-is-written)) |

The order is the promotion path: an environment can promote the image the one before it built. A repository whose branches differ maps its own in `repositories.<repository>.branches`, an object of branch to environment (`{ develop: staging, main: production }`); it replaces the file's branches for that repository.

### Which pushes deliver

`deliver_on` delivers the pushes that meet every condition it sets:

- `merged`: only the commit a merged pull request (or GitLab merge request) made. A direct push delivers nothing.
- `message`: only a commit whose message `contains` some text, `starts_with` it, or `matches` a regular expression; every one set must hold.

Two shorthands cover the usual cases: `merged` is `{ merged: true }`, the default, and `push` is `{}`, every push.

```yaml
deliver_on:
  merged: true
  message: { contains: "[deliver]" }
```

The message is checked first, so a push it rules out never asks the forge. Whether a commit is a merged request's is asked of GitHub's API (`$WAAS_GITHUB_TOKEN`; the workflow passes the job's token, and the caller grants `pull-requests: read`) or GitLab's (`$WAAS_GITLAB_TOKEN`). Without one, the commit's message is read: GitHub's `Merge pull request #N` and squashed `title (#N)`, GitLab's `See merge request`. `$WAAS_MERGED` (`true` or `false`) or `plan --merged` says so instead.

## `repositories`

A repository's defaults, an object per repository name. Each of its entries is laid over them: the entry's own fields win, objects such as `project` merge key by key, and `tests` merge by name. `branches` and `values` say where the repository delivers, and aren't laid over the entries.

A repository without a file of its own is looked up in the catalog by its name. One entry delivers as a polyrepo under the entry's `name`; several deliver as a monorepo.

## `services`

One entry per service:

| Field | Default | What it is |
|---|---|---|
| `name` | required | what the service delivers as: its image is `<registry>/<name>-<domain>`, and its values key `<name>-<domain>` |
| `repository` | | the repository it's built from |
| `environments` | `metadata.default_environments` | where it delivers |
| `directory` | the root | the service's directory: .NET's `<directory>/<directory>.csproj` |
| `project` | none | how the code is built ([Projects](#projects)) |
| `nx_project` | `name` | the Nx project |
| `dockerfile` | `Dockerfile` | the Dockerfile |
| `docker_target` | the last stage | the Dockerfile stage |
| `service_type` | `unknown` | for the record and the notice, such as `backend` |
| `promote` | `true` | `false` always builds ([Promotion](#promotion)) |
| `tests` | none | the service's tests ([Tests](#tests)) |
| `values` | the environment's | where its image is written |
| `description`, `notes`, `maintainer`, `requires` | | for the people who read the file |
| `extra` | | your own fields ([Your own fields](#your-own-fields)) |

A repository's defaults take the same fields as an entry, `name` and `repository` aside, and `branches`.

## Your own fields

`extra` is an object of whatever a team wants to keep with a service: WaaS never reads it, and doesn't check what is in it.

```yaml
repositories:
  shop: { extra: { team: storefront, tier: 2 } }
services:
  - repository: shop
    name: web
    extra: { tier: 1, oncall: "#shop-oncall" }
```

An entry's `extra` is laid over its repository's key by key, like `project`, and is carried in the plan with the rest of the entry, numbers as written (web's is `{team: storefront, tier: 1, oncall: "#shop-oncall"}`). The metadata's is for the file's readers alone.

Two fields were retired, and the check names what replaced each: `project_type` is now `project: { type: … }`, and `version` is `project: { version: … }`.

## Projects

`project` is how a service's code is built before its image, in the toolchain's image: nothing is installed on the runner, only Docker is needed.

```yaml
project: { type: dotnet, version: "9.0.x", image: mirror.acme/dotnet-sdk:9.0 }
project: nx                     # the type alone: its default version and image
```

| `type` | Builds | Default image | Build arguments |
|---|---|---|---|
| `dotnet` | `dotnet restore <directory>/<directory>.csproj` | `mcr.microsoft.com/dotnet/sdk:<version>`, `9.0` | `ASPNETCORE_ENVIRONMENT`, `BUILD_CONFIGURATION`, `SERVICE_DIR` |
| `nx` | `npm install`, `nx build <nx_project> --configuration=<environment>`, then checks `dist/apps/<nx_project>` | `node:<version>`, `22` | `NX_PROJECT` |
| any other, or none | nothing: the Dockerfile builds it all | none | |

- `version` is the toolchain's: .NET's, Node's for `nx`. `9.0.x` is the tag `9.0`.
- `image` replaces the default, such as a mirror.
- The repository is mounted at `/src`, the commands run as the runner's user, and `HOME` is a directory kept on the runner (`waas/home` in its cache directory), so NuGet's and npm's caches outlive the run.
- A service's `project` merges over its repository's: `project: { version: "8.0.x" }` keeps the type.

## Tests

```yaml
tests:
  - { name: unit, run: dotnet test }
  - { name: lint, run: hadolint Dockerfile, image: hadolint/hadolint, continue_on_error: true }
  - { name: contract, run: dotnet test tests/Contract, phase: post_build, image: project }
  - { name: smoke, jig: test/jig.yaml, phase: post_build }
```

| Field | Default | What it is |
|---|---|---|
| `name` | required | letters, digits, `_` and `-` |
| `run` or `jig` | one of them | a shell command, or a [jig](https://github.com/intentd/jig) file run with `jig run <file> -s <image>` |
| `phase` | `pre_build` | `pre_build`, before anything is built; `post_build`, on the built image before it is pushed: an image whose tests fail is never published |
| `directory` | the root | where the test runs, from the repository's root |
| `image` | by phase | where a `run` test runs: an image, or `project` for the project's toolchain image. Without it, a `pre_build` test runs in the project's toolchain image and a `post_build` test on the runner, next to the built image. A jig test always runs on the runner |
| `continue_on_error` | `false` | report a failure without failing the delivery |

- Every path, and every `image: project` on a project without a toolchain, is checked before the first test runs.
- A failed test fails the delivery, after the phase's other tests have run.
- A service's tests are laid over its repository's by `name`: one named like a repository test replaces it.
- Each test gets `WAAS_TEST`, `WAAS_PHASE`, `WAAS_SERVICE` and, after the build, `WAAS_IMAGE`.
- A promoted image is not tested again.

## Where the image is written

By default each environment's values are in `environment/<environment>/`, YAML files with a `services` map, and a service's tag is `services.<name>-<domain>.tag`, in exactly one file there. `values` says where else to write, and what; set it on an environment, a repository or an entry, each laid over the one before:

```yaml
values:
  path: environment/{environment}   # a values file, or a directory with exactly one file holding the service
  key: services.{name}-{domain}     # the service's dotted path in that file
  image:
    tag: tag                        # the fields written, relative to key
```

A layer that sets `image` replaces the one below it whole:

| `image` | Writes | For |
|---|---|---|
| `{tag: tag}` | `build-12-sha-0bf6e22` | the default: a chart that sets the repository itself |
| `{repository: image.repository, tag: image.tag}` | `europe-docker.pkg.dev/p/r/api-staging` and the tag | the common Helm shape |
| `{ref: image}` | `europe-docker.pkg.dev/p/r/api-staging:build-12-sha-0bf6e22` | plain manifests, kustomize, or a chart that takes the whole image |
| `digest: image.digest`, beside any of them | `sha256:…` | running exactly the image that was signed |

- `path` and `key` take `{environment}`, `{name}` and `{domain}`. Paths stay inside the GitOps repository; keys are dotted paths of letters, digits, `_` and `-`.
- A write changes only the bytes of the fields it writes: comments, quoting, key order and blank lines stay, so the commit's diff is those lines alone. A missing field is added as the first entry of its service.
- A value shared through a YAML anchor, or reached through an alias, is refused: writing it would change every service that shares it.
- The push rebases on whatever was pushed meanwhile, and retries; a rebase that conflicts stops, since another run wrote the same field.
- A re-run changes nothing when every field already holds this run's image.

## Promotion

When an environment delivers code the environment before it already built, `deliver` copies that image to the new name and writes its tag, instead of building again: when comparing the commit the earlier image was built from with the commit being delivered lists no changed files. The image is read where that environment writes it. With signing on, only an image with a valid signature is promoted, and the copy is signed; an image without one is built again. A copy within one registry mounts the layers rather than pulling them. Images must take their settings at runtime for this to be safe. A service opts out with `promote: false`; `deliver --promote=false` (the workflow's `promote` input) turns it off for every service.

## Signing

`metadata.signing` signs every image WaaS builds or promotes, with [cosign](https://github.com/sigstore/cosign), by digest, before its tag is written:

```yaml
signing:
  keyless: { enabled: true }       # or: key: gcpkms://projects/<p>/locations/<l>/keyRings/<r>/cryptoKeys/<k>
```

- **Keyless** signs with the CI's OIDC identity: in GitHub Actions the job's token (`id-token: write`), elsewhere `$SIGSTORE_ID_TOKEN` (in GitLab, an `id_tokens` entry with the audience `sigstore`). A signature is trusted when a workflow of the same repository made it; `identity` (a regular expression of the signing workflows) and `issuer` narrow it, and delivering from GitLab, set them to GitLab's. Each signature is recorded in Sigstore's public transparency log; for private repositories, prefer a key.
- **A key** (any cosign key reference) keeps signatures in the registry, with nothing in a public log. The delivery's credentials need to sign with it.

**Every signed image carries its SBOM.** After signing, `deliver` has [Trivy](https://trivy.dev) read the pushed image's SBOM from the registry, in CycloneDX, and attests it with `cosign attest --type cyclonedx`, signed the same way (a promoted image gets its own). Without its attestation nothing is delivered. `sbom: false` turns it off, where attesting costs too much; `deliver --sbom=false` does too. The CI installs Trivy when the plan signs with an SBOM (the GitHub action and the GitLab template do); elsewhere `trivy` must be on `PATH`.

```yaml
signing:
  key: gcpkms://…
  sbom: false                      # sign, without the SBOM
```

From the GitOps repository to the cluster, an admission controller that reads cosign signatures (Kyverno's `verifyImages`, Sigstore's policy-controller) can refuse unsigned images, with the same key or identity, and require the SBOM attestation (`cosign verify-attestation --type cyclonedx`).

## Policy

`policy` is the platform's rules for what may be delivered: rules a service can't override, checked before anything is built. It sits at the top of the file, beside `metadata`, and only a services file in the GitOps repository may hold it (`--services-from gitops`): a repository's own file with a `policy` is an error, since a team would otherwise be checked against rules it can edit.

```yaml
policy:
  on_violation: warn                 # every rule's, unless it sets its own: warn, deny or off
  base_images:
    on_violation: deny
    allow:
      - { image: mcr.microsoft.com/dotnet/aspnet, version: ">= 8.0, < 11" }
      - { image: nginx, version: "^1.27" }
      - { image: gcr.io/distroless/* }   # any image under it, any tag
    environments:
      staging: { on_violation: warn }  # an environment's own
  exceptions:
    - { service: legacy-api, rule: base_images, reason: "on .NET 6 until the migration", until: 2027-03-31 }
```

| Field | What it is |
|---|---|
| `on_violation` | what a violation does: `warn` reports it, `deny` stops the run, `off` doesn't check. Default `warn` |
| `<rule>.on_violation` | the rule's own, over the policy's |
| `<rule>.environments.<name>.on_violation` | the rule's in one environment, over the rule's |
| `exceptions` | services excused from a rule: `service` (its name in the file), `rule`, `reason` and `until` (YYYY-MM-DD; excused through that day), all required |

**`base_images`** is the images a service's Dockerfile may build from. `allow` lists them:

- **`image`:** a reference without a tag (`nginx` is `docker.io/library/nginx`), or a prefix ending in `/*`.
- **`version`:** a constraint on the tag's version, in [Masterminds semver](https://github.com/Masterminds/semver) syntax: `^1.27` (1.27 or later, under 2), `~1.27` (patches of 1.27), `>= 8.0, < 11`, `= 1.27.3`. Terraform's `~>` is refused, since Masterminds would read it differently. Without a version, any tag.

The tag's version is its leading digits: `8.0-alpine` is 8.0, `v1.27.3-bookworm` is 1.27.3. Every `FROM` of the stage built (`docker_target`, else the last) and of the stages it reads (`FROM <stage>`, `COPY --from`, `RUN --mount=from=`) is checked, with the build arguments the delivery passes filled in over the `ARG` defaults. An earlier stage and `scratch` aren't images. A tag without a version, or a digest alone, can't meet a `version`.

**`image_scan`** scans the image a delivery builds for known vulnerabilities, with [Trivy](https://trivy.dev), after it's built and before it's pushed: a denial pushes nothing. The CI installs Trivy only when the policy has `image_scan` (the GitHub action and the GitLab template do); elsewhere `trivy` must be on `PATH`.

```yaml
policy:
  image_scan:
    on_violation: deny
    trivy: v0.77.0                     # the release to install; default the latest
    severity: [CRITICAL, HIGH]         # what counts; this is the default
    ignore_unfixed: true               # skip what has no fix yet; default false
    ignore_files:
      api: security/api.trivyignore    # in the GitOps repository, by service
```

| Field | What it is |
|---|---|
| `trivy` | the Trivy release, `vX.Y.Z`; without it, the latest |
| `severity` | the severities that count: `UNKNOWN`, `LOW`, `MEDIUM`, `HIGH`, `CRITICAL`. Default `[CRITICAL, HIGH]` |
| `ignore_unfixed` | skip vulnerabilities without a fixed version |
| `ignore_files.<service>` | a [`.trivyignore`](https://trivy.dev/latest/docs/configuration/filtering/) for the service, a path in the GitOps repository |

A service's ignore file lives in the GitOps repository, where the platform reviews it (a `CODEOWNERS` entry for its directory), never in the service's repository: Trivy is always given one, an empty file when the service has none, so a repository's own `.trivyignore` is never read. The finding names the vulnerabilities, the most severe first, with the version that fixes each. `WAAS_TRIVY_CACHE` keeps Trivy's database between runs.

**When it's checked:** `base_images` is checked by `plan`, for every service that changes, before anything is built. Each finding is reported where the CI shows it (GitHub: the summary's Policy section and annotations on the run; elsewhere, the log) and carried on its service in the plan; `policy_warnings` counts the warnings. One denial stops the whole run: nothing delivers, so a monorepo commit never delivers in part. `deliver --plan` checks its service again before it builds. A `deliver` without a plan reads no services file, and no policy applies to it. `image_scan` runs in each delivery instead, since only the delivery has the image: its denial fails that service's delivery, and the others go on.
