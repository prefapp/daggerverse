# Hydrate Orchestrator

## Overview

The **Pull Model Rendering System** streamlines the deployment of Kubernetes objects, Terraform resources, and secrets using a unified GitOps pipeline. It leverages Golang modules, Hydrate for orchestration, ArgoCD for deployment, External Secrets for secret management, and the Firestartr operator for Terraform.

![render-dagger-module-Dependencies diagram drawio](https://github.com/user-attachments/assets/3dbb698f-0ebe-4fc7-9471-1d3a98bf1dc1)

#### Core Components
1. **Hydrate Orchestrator**: Manages the workflow, coordinating three rendering modules:
   - **HydrateKubernetes**: Renders Kubernetes core objects (e.g., ConfigMaps, Services) and workloads (e.g., Deployments) into a wet repository.
   - **HydrateTerraformWorkspaces**: Renders Terraform Workspaces as Kubernetes Custom Resources (CRs) into the wet repository.
   - **HydrateSecrets**: Generates Kubernetes Secrets (e.g., database passwords) using External Secrets, linking them to Terraform Workspaces.

2. **ArgoCD**: Monitors the wet repository in GitHub, deploying Kubernetes objects to clusters and applying Terraform CRs.

3. **Firestartr Operator**: Processes Terraform CRs, resolves secrets (e.g., a PostgreSQL password), and applies Terraform to provision non-Kubernetes resources.

4. **GitHub**: Stores the wet repository with all rendered resources and manages the hydrating system opening pull requests.

#### Workflow
1. **Rendering**:
   - Kubernetes objects, Terraform CRs, and secrets are rendered by their respective modules.
   - Outputs are stored in a wet repository in GitHub.
2. **Deployment**:
   - ArgoCD deploys Kubernetes objects to clusters and applies Terraform CRs.
   - Firestartr operator handles Terraform CRs, using secrets to provision resources (e.g., a PostgreSQL database).
3. **Result**: A unified pipeline for Kubernetes and Terraform deployments with secure secret management.

#### Flow chart
![render-dagger-module-Flow chart drawio](https://github.com/user-attachments/assets/184d5660-2cf5-472f-a66b-e0190f8d2abc)

[Edit the diagrams in diagrams.net](https://app.diagrams.net/?src=about#G1KiCY57g_N5B6txxDpM-eVw5R-vl9NQCr#%7B%22pageId%22%3A%22BWRnRSUX-oT4-0keMzf5%22%7D)

## Usage

### Module arguments

The orchestrator is a Dagger module. Its module arguments are:

| Argument | Required | Default | Description |
|---|---|---|---|
| `repo` | yes | | GitHub repository, `<owner>/<repo>`. It is matched against `state_repo` in the apps config to find the app. |
| `gh-token` | yes | | GitHub token, as a Dagger secret. |
| `values-state-dir` | yes | | State values directory (e.g. `state-app-<app>#main`). |
| `wet-state-dir` | yes | | Wet state directory (e.g. `wet-state-app-<app>#<deployment-branch>`). |
| `dot-firestartr` | yes | | The `.firestartr` directory with the organization's global configuration. |
| `auth-dir` | no | `/tmp` | Auth directory. |
| `deployment-branch` | no | `deployment` | Deployment branch to hydrate. |
| `event` | no | `pr` | Event that triggered the workflow: `pr`, `manual` or `dispatch`. |
| `gh-cli-version` | no | `v2.66.1` | GitHub CLI version to download. |
| `local-gh-cli-path` | no | | GitHub CLI binary on the runner. If unset, it is downloaded. |

### Functions

The main entry points are:

- `generate-deployment`: hydrates the wet repository and opens the pull request.
- `run-dispatch`: runs an image-update pass from an [image matrix](CONTEXT.md). Use `--platform-type` to choose `kubernetes` (the default) or Terraform workspaces.
- `generate-kubernetes-deployments` and `generate-tf-workspaces-deployments`: render one kind of resource.
- `validate-changes`, `automerge-file-exists` and `merge-pull-request`: helpers for the PR lifecycle.

Run `dagger functions` in this directory to list them, or `dagger call <function> --help` for the exact flags of each one.

Each rendering module is also a standalone Dagger module in `modules/`. Their module arguments are `values-dir`, `wet-repo-dir` and `dot-firestartr-dir`, and `hydrate-kubernetes` also takes a render type. Their `render` function returns the rendered directories. Its arguments are:

| Module | `render` arguments |
|---|---|
| `hydrate-kubernetes` | `app`, `cluster`, optional `tenant`, `env`, `new-images-matrix` |
| `hydrate-tfworkspaces` | `claim-name`, `app`, optional `new-images-matrix` |
| `hydrate-secrets` | `app`, `tenant`, `env` |

`hydrate-tfworkspaces` and `hydrate-secrets` run the Firestartr operator image. You can override it by setting `image` in `.github/hydrate_tfworkspaces_config.yaml` in the values repository. `hydrate-secrets` reads the same file name.

## Platform configuration

Platforms are defined in `.firestartr/platforms/*.yml` in the `.firestartr` directory. `hydrate-tfworkspaces` reads them to decide which Terraform providers and backend each claim uses.

```yaml
type: tfworkspaces
name: example-platform
tenants: [tenant-test]
envs: [env-test]
allowedClaims:
  - resourceTypes:
      - az-vmss
    providers:
      - azure-provider-example
    backend: azure-backend-terraform
  - resourceTypes:
      - "*"
    providers:
      - fallback-provider-example
    backend: fallback-backend-terraform
```

| Field | Description |
|---|---|
| `type` | Platform type, such as `tfworkspaces`. |
| `name` | Platform name. It must match the first directory level of the claim path: `<platform>/<tenant>/<env>/<claim>.yaml`. |
| `tenants`, `envs` | The tenants and environments the platform applies to. A claim only matches if both its tenant and its env are listed. |
| `allowedClaims` | The resource types the platform allows, with the providers and backend each one uses. |

### How `allowedClaims` is resolved

For a claim of a given `resourceType`:

1. The first entry whose `resourceTypes` lists that type exactly wins.
2. If none does, the first entry listing `"*"` is used as a fallback. An explicit match always wins over `"*"`, wherever the entries appear in the list.
3. If nothing matches, the claim gets an empty context (no providers or backend). This is not an error.

`"*"` is the only wildcard. It matches any resource type, and patterns like `az-*` are not supported.

> **Always quote the wildcard.** In YAML, an unquoted `*` starts an alias, so `- *` is a syntax error. Write `- "*"` or `- '*'`.

### Claims must not define a context

The context (providers and backend) is always inferred from the platform. A TFWorkspace claim that defines `providers.terraform.context` is rejected, whatever its value (an object, `null` or empty). To change the providers or backend for a resource type, edit the platform's `allowedClaims`.

## Glossary

See [CONTEXT.md](CONTEXT.md) for the terms used in this module.
