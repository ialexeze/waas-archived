# The CLI

`waas` is one program: `validate` checks the files, `plan` decides, `deliver` carries out one service's decision, and `notify` reports the run.

## `waas validate`

```console
waas validate --services-file services/services
```

Checks a services file, and `waas.yaml` (`-f`, else the working directory's), and lists everything wrong with them at once. `plan` and `deliver` check what they read too.

## `waas plan`

```console
waas plan [-f waas.yaml] [--gitops-repo OWNER/NAME] [-o plan.json]
```

Every flag but the run's (`--branch`, `--offline`) can be a field of `waas.yaml` instead ([the reference](waas-file.md)).

| Flag | Default | What it is |
|---|---|---|
| `-f` | the working directory's | WaaS's settings: a `waas.yaml`, or a directory holding one |
| `--services-file` | the repository's name | the repository's own services file, YAML or JSON, the extension optional |
| `--catalog` | none | the shared file a repository without its own is looked up in, by its name |
| `--services-from` | `repository` | where those files are: `repository` (this one) or `gitops` (the GitOps repository, cloned once with `$GIT_TOKEN`) |
| `--services-dir` | none | the directory `--services-file` and `--catalog` are in, there: relative to the GitOps repository's root, or from this repository a path of any kind |
| `--gitops-repo` | | the GitOps repository: `owner/name` on `--gitops-host`, or a git URL; `--gitops-dir` is a checkout instead |
| `--registry` | `$ARTIFACT_REGISTRY` | where images go, `registry/path` |
| `--branch` | the CI's | the branch pushed |
| `--offline` | | plan from the services file alone: no GitOps repository, registry or credentials; every service delivers |
| `--monorepo=false`, `--service` | | the repository delivers one service, by that name: its entry, or without a services file its name alone |
| `-o`, `--output` | stdout | write the plan to this file, for `deliver --plan` |
| `--gitlab-pipeline` | | also write a GitLab child pipeline for the plan to this file |

It prints the plan as JSON, or writes it to `--output`, and, in a CI, sets outputs such as `deliver`, `environment` and `matrix` (the services that change) and writes the summary. [Outputs](outputs.md) lists every one.

## `waas deliver`

```console
waas deliver [-f waas.yaml] --plan plan.json --service NAME [--result FILE]
```

| Flag | Default | What it is |
|---|---|---|
| `--plan`, `--service` | | the plan file and the service's name in it: everything about the service comes from there, a flag given winning |
| `--gitops-repo` | | the GitOps repository, as for `plan`; or `--gitops-dir`. The plan carries the GitOps repository's `waas.yaml` |
| `--result` | | write how the delivery ended to this file, for `notify` |
| `--promote` | `true` | `false` always builds |
| `--write` | `true` | `false` pushes and signs the image only, with no GitOps repository; a service's `write: false` sets it |
| `--github-packages`, `--nuget-source` | | the restore and the image build read GitHub Packages with `$WAAS_PACKAGE_TOKEN` |

It outputs `outcome` (`unchanged`, `promoted`, `built` or `imported`) and `status`, among [others](outputs.md#waas-deliver). `waas.yaml`'s `dashboards` say where a delivery can be seen, and its summary links them: the GitOps controller's view of the app, and where deliveries are recorded, the [WaaS UI](../ui.md) or a system of your own ([Dashboards](waas-file.md#dashboards)). A record that fails never fails the delivery.

## `waas notify`

```console
waas notify --results DIR [--expect SERVICES]
```

Reads every result in `DIR` and posts one notice to `$SLACK_WEBHOOK_URL`, only when something changed or failed. Without a webhook it posts nothing.

| Flag | Default | What it is |
|---|---|---|
| `--results` | | the directory of `deliver --result` files: one notice for the whole run |
| `--status` | | the delivery jobs' own result: `failure` fails the run whatever the results say |
| `--expect` | | the services that deliver: one without a result failed, for a CI that can't say a job failed |
| `--always` | `false` | notify even when nothing changed and nothing failed |
| `--mention` | | who the notice calls: `@channel`, `@here`, or a Slack user or group id |
| `--webhook` | `$SLACK_WEBHOOK_URL` | the Slack incoming webhook |
| `--kind`, `--title` | | the notice's title; without `--results`, `--status`, `--service` and `--environment` say what it is about |
