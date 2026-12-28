# hydrate-secrets

Generates Kubernetes Secrets (for example, database passwords) using External Secrets and links them to Terraform Workspaces, using the Firestartr operator image. See the [orchestrator README](../../README.md) for how it fits into the pipeline.

## Module arguments

| Argument | Required | Description |
|---|---|---|
| `values-dir` | yes | Values directory. Secrets are read from `secrets/<tenant>/<env>/`. |
| `wet-repo-dir` | yes | Wet repository directory. |
| `dot-firestartr-dir` | yes | The `.firestartr` directory. |

It reads the optional `.github/hydrate_tfworkspaces_config.yaml` in the values directory to override the Firestartr operator `image`. This is the same file `hydrate-tfworkspaces` uses.

## `render` arguments

| Argument | Required | Description |
|---|---|---|
| `app` | yes | App to render secrets for. |
| `tenant` | yes | Tenant. |
| `env` | yes | Environment. |

The claim name is `<app>-<tenant>-<env>`. If `secrets/<tenant>/<env>/` doesn't exist, `render` fails with `claim not found in tenant`. It returns the rendered directories.
