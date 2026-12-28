# hydrate-tfworkspaces

Renders Terraform Workspace claims as Kubernetes Custom Resources (CRs) into the wet repository, using the Firestartr operator image. See the [orchestrator README](../../README.md) for how it fits into the pipeline.

## Module arguments

| Argument | Required | Description |
|---|---|---|
| `values-dir` | yes | Values directory. It holds `claims/` (platform claims) and `tfworkspaces/` (app claims). |
| `wet-repo-dir` | yes | Wet repository directory. |
| `dot-firestartr-dir` | yes | The `.firestartr` directory, which holds the platforms and validation policies. |

An optional `.github/hydrate_tfworkspaces_config.yaml` in the values directory can override the Firestartr operator `image`.

## `render` arguments

| Argument | Required | Default | Description |
|---|---|---|---|
| `claim-name` | yes | | Claim to render. |
| `app` | yes | | App the claim belongs to. |
| `new-images-matrix` | no | `{"images":[]}` | [Image matrix](../../CONTEXT.md) with the images to update. |

It validates the claims with OPA policies from `.firestartr/validations`, patches the providers and backend into the claim, and returns the rendered directories.

## Providers and backend

The providers and backend are never written in the claim. They are inferred from the platform's `allowedClaims`, and a claim that defines `providers.terraform.context` is rejected. The matching rules, including the `"*"` fallback, are in [Platform configuration](../../README.md#platform-configuration).

Because `"*"` is special in YAML, quote it in the platform file: `- "*"`.
