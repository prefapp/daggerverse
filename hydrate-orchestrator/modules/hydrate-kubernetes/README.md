# hydrate-kubernetes

Renders Kubernetes objects (core objects and workloads) from a values directory into the wet repository, using Helmfile. See the [orchestrator README](../../README.md) for how it fits into the pipeline.

## Module arguments

| Argument | Required | Default | Description |
|---|---|---|---|
| `values-dir` | yes | | Directory with the Helm values. |
| `wet-repo-dir` | yes | | Wet repository directory the manifests are written to. |
| `dot-firestartr` | yes | | The `.firestartr` directory. |
| `helmfile` | no | bundled `helmfile.yaml.gotmpl` | Helmfile template to use. |
| `values-go-tmpl` | no | bundled `values.yaml.gotmpl` | Values template to use. |
| `helm-registry-login-needed` | no | `false` | Log in to a Helm registry before rendering. |
| `helm-config-dir` | no | | Helm config directory, used for the registry login. |
| `render-type` | no | `apps` | `apps` or `sys-services`. It selects the bundled `helm-apps/` or `helm-sys-services/` templates. |

## `render` arguments

| Argument | Required | Default | Description |
|---|---|---|---|
| `app` | yes | | App to render. |
| `cluster` | yes | | Target cluster. |
| `tenant` | no | | Tenant. |
| `env` | no | | Environment. |
| `new-images-matrix` | no | `{"images":[]}` | [Image matrix](../../CONTEXT.md) with the images to update. |

It returns the rendered directories.

## Configuration

An optional `.github/hydrate_k8s_config.yaml` in the values directory can override the Helmfile container `image` and add extra `commands` to run in it.
