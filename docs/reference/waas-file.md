# waas.yaml

`waas.yaml` is WaaS's own configuration: where the GitOps repository and the services file are, where images go, and how deliveries and notices run. [The services file](services-file.md) says what your repositories deliver and how they're built. `waas.yaml` says how WaaS runs.

```yaml
gitops:
  repo: acme/gitops
services:
  dir: services
  catalog: services
registry: europe-docker.pkg.dev/acme/images
dashboards:
  gitops: { name: Argo CD, url: "https://argocd.acme.dev/applications/argocd/{app}-{environment}" }
  deliveries: { waas: { url: https://waas.acme.dev } }
```

It is YAML or JSON (`waas.yaml`, `waas.yml` or `waas.json`; more than one of them in a directory is an error), and it is read strictly: a field this page doesn't list is refused, with the line it's on.

## Where it is read

Each field stands for a flag of `plan`, `deliver` or `notify`, and fills that flag when it isn't given, as jig's own file does: `waas plan` and `waas deliver` read what they need from it, and a flag overrides it when you want to. In order, the first that says wins:

1. **The flag.** A flag given empty (`--services-dir ''`) counts as not given, so a CI can pass every setting it has, set or not.
2. **The repository's `waas.yaml`:** the one `-f` names (the file, or a directory holding one), else the one in the working directory. Paths in it are from its own directory.
3. **The GitOps repository's `waas.yaml`,** at its root: the platform's settings, once, for every repository delivering through it. `plan` reads it when it checks the GitOps repository out, and the plan carries it to `deliver --plan`.
4. **The environment** (`$ARTIFACT_REGISTRY` for `registry`), then the flag's default.

The GitOps repository's file can't set what is needed to read it, or what is read without it: `repository`, `plan`, `gitops.repo`, `gitops.host`, `gitops.ref` and `gitops.user`, `services.from`, and `notify`. Set them in the repository's file, or with their flags; the workflows' inputs pass them.

## Fields

| Field | Flag | Default | What it is |
|---|---|---|---|
| `repository.name` | `--repository` | the CI's | the repository delivering, as the catalog names it |
| `repository.monorepo` | `--monorepo` | `true` | `false`: the repository delivers one service, `repository.service` |
| `repository.service` | `--service` | the repository's name | the service a polyrepo delivers as |
| `plan` | `plan --output`, `deliver --plan` | stdout | the plan's file: `plan` writes it, `deliver` reads it |
| `gitlab.pipeline` | `--gitlab-pipeline` | | in GitLab CI/CD, the child pipeline `plan` writes |
| `gitlab.include` | `--gitlab-include` | `$WAAS_GITLAB_INCLUDE` | the files it includes, defining `.waas-deliver` and `.waas-notify`: URLs, or GitLab include entries as JSON |
| `gitops.repo` | `--gitops-repo` | | the GitOps repository: owner/name, or a git URL or path |
| `gitops.host` | `--gitops-host` | `$CI_SERVER_HOST` in GitLab CI/CD, else `github.com` | the host of an owner/name `repo` |
| `gitops.ref` | `--git-ref` | `main` | its branch |
| `gitops.user` | `--git-user` | `oauth2` in GitLab CI/CD, else `x-access-token` | the user `$GIT_TOKEN` goes with |
| `gitops.author.name`, `.email` | `--author-name`, `--author-email` | `waas`, `waas@users.noreply.github.com` | who a delivery's commit is by |
| `gitops.attempts` | `--attempts` | `3` | how many times a delivery tries its push |
| `services.from` | `--services-from` | `repository` | where the services file is: `repository` (this one) or `gitops` |
| `services.dir` | `--services-dir` | the root | its directory there |
| `services.file` | `--services-file` | the repository's name | the repository's own services file |
| `services.catalog` | `--catalog` | none | the catalog a repository without its own file is looked up in |
| `registry` | `--registry` | `$ARTIFACT_REGISTRY` | where images go, registry/path |
| `deliver.promote` | `--promote` | `true` | `false` always builds, never promotes |
| `deliver.compare` | `--compare` | `github` in GitHub Actions, else `git` | how commits are compared for promotion |
| `deliver.packages.github` | `--github-packages` | `false` | builds read GitHub Packages with `$WAAS_PACKAGE_TOKEN` |
| `deliver.packages.nuget_sources` | `--nuget-source` | | the `nuget.config` sources given those credentials |
| `deliver.packages.user` | `--package-user` | `github` | the user for them |
| `deliver.signing.key` | `--signing-key` | | sign with this cosign key reference ([Signing](#signing)) |
| `deliver.signing.keyless.enabled` | `--signing-keyless` | `false` | sign keyless, with the CI's OIDC identity |
| `deliver.signing.keyless.identity`, `.issuer` | `--signing-identity`, `--signing-issuer` | any of the repository's GitHub workflows, GitHub Actions' | whose keyless signatures a promotion trusts |
| `deliver.signing.sbom` | `--sbom` | `true` | `false` signs without attesting each image's SBOM |
| `notify.mention` | `--mention` | | who a notice calls: `@channel`, `@here`, or a Slack id |
| `notify.always` | `--always` | `false` | notify even when nothing changed and nothing failed |
| `dashboards.gitops.name`, `.url` | `--gitops-dashboard-name`, `--gitops-dashboard` | | the GitOps controller's link to the delivery's app ([Dashboards](#dashboards)) |
| `dashboards.deliveries.waas.url` | `--waas-url` | | the WaaS UI: deliveries are recorded and linked there |
| `dashboards.deliveries.custom.name`, `.url`, `.service_link` | `--deliveries-name`, `--deliveries-url`, `--deliveries-link` | | a system of your own deliveries are recorded to, instead |

What changes run to run (the branch, the commit, the tag, which planned service `deliver` runs, `--result`) stays a flag. Secrets are never in the file: WaaS reads them from its environment, as [the environment reference](environment.md) lists.

## Dashboards

`dashboards` are where a delivery can be seen. Each delivery's summary, and each service's line in the notice, links them:

> **Argo CD live deployment:** [backend in staging](https://argocd.acme.dev/applications/argocd/backend-staging)
> **WaaS deliveries:** [api-staging in staging](https://waas.acme.dev/?environment=staging&service=api-staging)

```yaml
dashboards:
  gitops:
    name: Argo CD        # or Flux, or anything: the link's label
    url: "https://argocd.acme.dev/applications/argocd/{app}-{environment}"
  deliveries:
    waas:                # the WaaS UI
      url: https://waas.acme.dev
```

- **`gitops`** is the GitOps controller's view of the app the delivery wrote: `url` is a template of `{environment}`, `{app}` (the values file's name, `backend` for `backend.yaml`) and `{service}`. A service with `write: false` writes no app, so it has no such link.
- **`deliveries`** is where each delivery that changed something or failed is recorded, and seen: one of `waas` and `custom`.
  - **`waas`:** the [WaaS UI](../ui.md) at `url`. The record goes to `<url>/api/record`; the link is its page for the service in its environment.
  - **`custom`:** a system of your own, `name` its label. The record is posted to `url` as it is ([Recording deliveries](environment.md#recording-deliveries)); the link is `service_link`, a template of `{service}`, `{environment}`, `{status}`, `{image_tag}`, `{commit}` and `{run_id}`, else the `url` the endpoint answers with.

  ```yaml
  dashboards:
    deliveries:
      custom:
        name: Grafana
        url: https://metrics.acme.dev/deliveries
        service_link: "https://grafana.acme.dev/d/deliveries?var-service={service}&var-env={environment}"
  ```

Every URL is an http or https address, or the file is refused. The same file works in any CI: only the secret a record signs in with (`WAAS_API_KEY`, else the CI's OIDC token) is the environment's. A link a CI masked (`***/…`, when the URL is also a secret's value) is left out of the summary, with a warning, rather than linking the run's own page.

## Signing

`deliver.signing` signs every image WaaS builds or promotes, with [cosign](https://github.com/sigstore/cosign), by digest, before its tag is written. Set it in the GitOps repository's `waas.yaml`, for every repository; the policy's `signing` rule holds a repository's own `waas.yaml` to it ([Policy](services-file.md#policy)).

```yaml
deliver:
  signing:
    keyless: { enabled: true }     # or: key: gcpkms://projects/<p>/locations/<l>/keyRings/<r>/cryptoKeys/<k>
```

- **Keyless** signs with the CI's OIDC identity: in GitHub Actions the job's token (`id-token: write`), elsewhere `$SIGSTORE_ID_TOKEN` (in GitLab, an `id_tokens` entry with the audience `sigstore`). Key and keyless together are refused when the file is read. A signature is trusted when a workflow of the same repository made it; `identity` (a regular expression of the signing workflows) and `issuer` narrow it, and delivering from GitLab, set them to GitLab's. Each signature is recorded in Sigstore's public transparency log; for private repositories, prefer a key.
- **A key** (any cosign key reference) keeps signatures in the registry, with nothing in a public log. The delivery's credentials need to sign with it.

**Every signed image carries its SBOM.** After signing, `deliver` has [Trivy](https://trivy.dev) read the pushed image's SBOM from the registry, in CycloneDX, and attests it with `cosign attest --type cyclonedx`, signed the same way (a promoted image gets its own). Without its attestation nothing is delivered. `sbom: false` turns it off, where attesting costs too much; `--sbom=false` does too. The CI installs Trivy when the plan signs with an SBOM (the GitHub action and the GitLab template do); elsewhere `trivy` must be on `PATH`.

```yaml
deliver:
  signing:
    key: gcpkms://…
    sbom: false                    # sign, without the SBOM
```

From the GitOps repository to the cluster, an admission controller that reads cosign signatures (Kyverno's `verifyImages`, Sigstore's policy-controller) can refuse unsigned images, with the same key or identity, and require the SBOM attestation (`cosign verify-attestation --type cyclonedx`).
