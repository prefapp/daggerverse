# Firestartr Bootstrap

## Overview

The firestartr bootstrap is a dagger workflow that can provision the initial repositories, files and org configurations to start Firestartr in a github organization.

## How to launch the bootstrap

### 1. Requirements

#### 1.1 Local machine requirements

You'll need to install on your local machine:
- [**go**](https://go.dev/doc/install) (v1.22+)
- [**docker**](https://docs.docker.com/engine/install/) (v24+)
- [**dagger**](https://docs.dagger.io/install) (v0.18.5+)
- [**kind**](https://kind.sigs.k8s.io/docs/user/quick-start#installation) (v0.24.0+).

Create a kind cluster using the following command:

```shell
kind create cluster
```

Using `docker ps`, note the port that kind is using to expose the Kubernetes API server. You will need it later when launching the bootstrap.

#### 1.2 AWS requirements

The following AWS Parameter Store parameters are required for SaaS deployments. Dedicated AWS deployments use the same parameters without the `<customer>` level, in the customer's own account (see §3.3.2):

- `/firestartr/<customer>/fs-<customer>/pem`
- `/firestartr/<customer>/fs-<customer>/app-id`
- `/firestartr/<customer>/fs-<customer>/<org>/installation-id`
- `/firestartr/<customer>/fs-<customer>-admin/pem`
- `/firestartr/<customer>/fs-<customer>-admin/app-id`
- `/firestartr/<customer>/fs-<customer>-admin/<org>/installation-id`
- `/firestartr/<customer>/fs-<customer>-checks/pem`
- `/firestartr/<customer>/fs-<customer>-checks/app-id`
- `/firestartr/<customer>/fs-<customer>-checks/<org>/installation-id`
- `/firestartr/<customer>/fs-<customer>-state/pem`
- `/firestartr/<customer>/fs-<customer>-state/app-id`
- `/firestartr/<customer>/fs-<customer>-state/<org>/installation-id`
- `/firestartr/<customer>/fs-<customer>-import/pem`
- `/firestartr/<customer>/fs-<customer>-import/app-id`
- `/firestartr/<customer>/fs-<customer>-import/<org>/installation-id`
- `/firestartr/<customer>/fs-<customer>-argocd/pem`
- `/firestartr/<customer>/fs-<customer>-argocd/app-id`
- `/firestartr/<customer>/fs-<customer>-argocd/<org>/installation-id`

### 2. Bootstrap File

There are two deployment modes, selected via `deploymentMode`:

| Field | SaaS (default) | Dedicated (Azure or AWS) |
|---|---|---|
| `deploymentMode` | `saas` (or omit) | `dedicated` |
| `env` | **required** — `"pre"` or `"pro"` | **omit** — no environment concept |
| `domain` | not used | **required** — base domain (e.g. `"azure-pre.firestartr.dev"`) |
| `deploymentPlatform` | not used | AWS only, optional — `kubernetes-sys-services/<folder>` (default `firestartr-eks`) |

The cloud provider of a dedicated deployment is `cloudProvider.name` in the credentials file: `azure` targets an AKS cluster (§3.2) and `aws` targets an EKS cluster (§3.3).

#### 2.1 SaaS Bootstrap File (AWS)

```yaml
# BootstrapFile.yaml (SaaS / AWS)
---
deploymentMode: saas  # optional — saas is the default
org: <github org name> # github org name
customer: <customer name> # customer name used for Firestartr internally
env: <environment> # required for SaaS: "pre" (firestartr-pre) or "pro" (firestartr-pro)
defaultOrgPermissions: <none | view | contribute> # default permissions for the <org>-all group, can be none, view or contribute
defaultBranch: main
defaultBranchStrategy: none
defaultDomainName: <default domain name> # ask customer for a default domain name to be used in the claims, for example "myproduct"
defaultSystemName: <default system name> # ask customer for a default system name to be used in the claims, for example "mysystem"
defaultGroup: <default group> # ask customer for the owner of the default system and domain
defaultFirestartrGroup: firestartr # default group for firestartr users and related components (claims, state-github, state-infra...)

firestartr:
  # Check latest available release at github.com/firestartr-pro/firestartr
  operator: <operator_version> # Ex. v3.0.0 (minimum)
  cli: <cli_version> # Ex. 3.0.0 (minimum)

pushFiles:
  claims:
    push: true # When the process finishes, the generated claims will be pushed to the claims repository.
    repo: "claims" # Normally, the claims repository will be called "claims", but it is possible to change the name.
  dotFirestartr:
    push: true
    repo: ".firestartr"
  crs:
    providers:
      github:
        push: true # When the process finishes, the generated crs will be pushed to the crs repository.
        repo: "state-github" # Normally, the state-github repository will be called "state-github", but it is possible to change the name.
      terraform:
        push: true # When the process finishes, the generated crs will be pushed to the crs repository.
        repo: "state-infra" # Normally, the state-infra repository will be called "state-infra", but it is possible to change the name.
      secrets:
        push: true # When the process finishes, the generated crs will be pushed to the crs repository.
        repo: "state-secrets" # Normally, the state-secrets repository will be called "state-secrets", but it is possible to change the name.

components:
  - name: "dot-firestartr" # claim name
    description: "Firestartr configuration repository, containing the base configuration for the platform in the organization"
    repoName: ".firestartr" # repository name
    defaultBranch: main
    features: # features that will be provisioned
      - name: firestartr_repo
        version: latest  # Check available versions at github.com/prefapp/features

  - name: "claims"
    description: "Firestartr configuration folders and files"
    defaultBranch: main
    features:
      - name: claims_repo
        version: latest  # You can omit this field to use the latest avaliable version
        # ref: claims_repo-v2  # Alternative to "version": pin to a git ref (cannot be combined with "version")
    secrets:
      - name: FS_IMPORT_PEM_FILE
        value: "ref:secretsclaim:firestartr-secrets:fs-import-pem"
    variables:
      - name: "FS_IMPORT_APP_ID"
        value: "ref:secretsclaim:firestartr-secrets:fs-import-appid"
    labels:
      - automerge

  - name: "catalog"
    description: "Firestartr configuration folders and files"
    defaultBranch: main
    features:
      - name: catalog_repo
        version: latest  # You can also explicitly set "latest" as the version for clarity

  - name: "state-github"
    description: "Firestartr Github wet repository"
    defaultBranch: main
    features:
      - name: state_github
        version: latest  # Check available versions at github.com/prefapp/features
    labels:
      - plan

  - name: "state-infra"
    description: "Firestartr Terraform workspaces wet repository"
    defaultBranch: main
    features:
      - name: state_infra
        version: latest  # Check available versions at github.com/prefapp/features
    labels:
      - plan

  - name: "state-secrets"
    description: "Firestartr Secrets wet repository"
    defaultBranch: main
    features:
      - name: state_secrets
        version: latest  # Check available versions at github.com/prefapp/features
```

#### 2.2 Dedicated Bootstrap File (Azure or AWS)

For dedicated (non-SaaS) deployments, replace `env` with `deploymentMode: dedicated` and `domain`:

```yaml
# BootstrapFile.yaml (dedicated / Azure or AWS)
---
deploymentMode: dedicated
domain: "azure-pre.firestartr.dev"  # fully-qualified base domain; no env suffix needed
# deploymentPlatform: eks-managed   # AWS only, optional; defaults to firestartr-eks
org: <github org name>
customer: <customer name>
# NOTE: 'env' is absent — dedicated deployments have no environment concept
defaultOrgPermissions: <none | view | contribute>
defaultBranch: main
defaultBranchStrategy: none
defaultDomainName: <default domain name>
defaultSystemName: <default system name>
defaultGroup: <default group>
defaultFirestartrGroup: firestartr

firestartr:
  operator: <operator_version>
  cli: <cli_version>

pushFiles:
  claims:
    push: true
    repo: "claims"
  dotFirestartr:
    push: true
    repo: ".firestartr"
  crs:
    providers:
      github:
        push: true
        repo: "state-github"

components:
  # state-sys-services and state-argocd are auto-injected; no need to declare them here
  - name: "dot-firestartr"
    ...
```

All the parameters must be filled. When copy pasting this file, `<placeholders>` must be replaced, but any other values can be treated as defaults and changed if needed:

- `org`: name of the GitHub organization where Firestartr will be installed.
- `deploymentMode`: deployment topology. `saas` (default, can be omitted) targets the shared `firestartr-<env>` org on AWS. `dedicated` targets the customer's own GitHub org and Kubernetes cluster: AKS when `cloudProvider.name` is `azure`, EKS when it is `aws`.
- `deploymentPlatform`: **Dedicated AWS only, optional.** Folder under `state-sys-services/kubernetes-sys-services/` for the sys-services, and the external-dns TXT owner ID. Defaults to `firestartr-eks`; set it (for example to `eks-managed`) for a cluster that already uses another folder. At most 34 characters: ArgoCD names each ApplicationSet `<deploymentPlatform>-<sys-service>` and uses the name as a label value, limited to 63 characters.
- `env`: **SaaS only.** Environment where the deployment and ArgoCD application will be created. Can be either `pre` or `pro`, resulting in commits to the `firestartr-<env>` organization. **Omit for dedicated deployments.**
- `domain`: **Dedicated only.** Fully-qualified base domain for the deployment (e.g. `azure-pre.firestartr.dev`). The webhook URL will be `https://<customer>.events.<domain>`. **Omit for SaaS deployments.**
- `customer`: name used for the org internally, to compose the parameter store paths (e.g. `/firestartr/<customer>/fs-<customer>-admin/app-id` in SaaS, `/firestartr/fs-<customer>-admin/app-id` in dedicated AWS). Must be set even if it matches the org name.
- `defaultBranch`: default branch name to set in the `defaults` config file, `claims_defaults.yaml`. Usually `main` or `master`.
- `defaultSystemName`: the name of the system that will be created by the bootstrapping process and set in the `claims_defaults.yaml` configuration file. Though any name can be used, it's recommended the bootstrap operator asks the client which system name they want to use as default.
- `defaultDomainName`: the name of the domain that will be created by the bootstrapping process and set in the `claims_defaults.yaml` configuration file. Though any name can be used, it's recommended the bootstrap operator asks the client which domain name they want to use as default.
- `defaultOrgPermissions`: default permissions for the organization members. Can be: `none`, `view` or `contribute`.
- `defaultBranchStrategy`: default branch strategy for the organization repositories. These are defined in the `branch_strategies.yaml` and `expander_branch_strategies.yaml` files. Currently, the bootstrap creates only a definition for `gitflow`, though more can be added after bootstrapping if needed. Allowed values: `none`, `gitflow` or `custom`.
- `defaultFirestartrGroup`: name of the group that will be used by Firestartr by default. It can be an already existing group, which will be imported and used in the bootstrapping process, or a new group that will be created by it.
- `defaultGroup`: slug of the group that will be used by Firestartr by default. It can be an already existing group, which will be imported and used as the owner of the system and domain created by the bootstrap process. In dedicated deployments the team must already exist in the org: `cmd-validate-bootstrap` checks it with the operator PAT.
- `firestartr.operator`: Firestartr version to be used by the operator. Must be the name of an image tag, without the flavor (i.e., `v1.53.0` instead of `v1.53.0_full-aws` or `v1.53.0_slim`). Set it to `latest` to use the newest release tag published in `ghcr.io/firestartr-pro/firestartr`. You can check the latest available image version [here](https://github.com/firestartr-pro/firestartr/pkgs/container/firestartr).
- `firestartr.cli`: Firestartr CLI version to be used in the importation process. You can check the latest available CLI version [here](https://github.com/firestartr-pro/firestartr/blob/main/.release-please-manifest.json#L2). This same version is also set as the `FIRESTARTR_CLI_VERSION` organization Actions variable, through the `OrgSettingsClaim` (`github-org-settings`) created by the bootstrap, and pushed to the parameter store (`/firestartr/<customer-name>/firestartr-cli-version`). In organizations with a paid plan the variable is created during the bootstrap by applying the claim's `FirestartrGithubOrganizationVariableSection` CR, and to change the version later you edit the `actions_variables` entry of that claim. In organizations with a free plan that CR is not applied during the bootstrap, so the organization variable is created when the operator first reconciles the pushed claim. However, on free plans each component also gets a `FIRESTARTR_CLI_VERSION` repository variable whose value is read from the parameter store, and in GitHub Actions a repository variable takes precedence over an organization variable with the same name. Therefore, **on free plans the version is changed in the parameter store (`/firestartr/<customer-name>/firestartr-cli-version`), not in the claim**: editing the claim has no effect on the repositories.
- `pushFiles`: whether or not to push the files create to their respective repositories once the bootstrap process finishes. Each section has two parameters: `push`, which if `true` will push those files to `repo`, whose value should be the name of the repository where those files will be pushed to.
- `components`: list of repositories to create during the bootstrap process. The values of each component will be explained in section 2.3. For a default bootstrap installation, it's recommended to leave them as is and update only the `<feature-version>` placeholders. This section should only be updated on special cases (e.g., the client already has a `claims` repository created). **For dedicated deployments, `state-sys-services` and `state-argocd` are auto-injected and do not need to be listed here.**

**Minimum versions:** because of this, both `firestartr.operator` and `firestartr.cli` must be `3.0.0` or later. Validation fails with an error otherwise.

**Organization settings:** the `OrgSettingsClaim` also configures the organization's settings. To avoid the Terraform module defaults (e.g. `default_repository_permission: read`, `members_can_create_repositories: true`) relaxing policies the organization already enforces, the bootstrap reads the organization's current settings from the GitHub API (`/orgs/<org>`) and writes into the claim every supported setting that **differs from the module default**. A setting equal to the default is left out on purpose, because omitting it makes the module apply that same value; an organization that is entirely at the defaults gets a claim with only `billing_email` and `actions_variables`. `billing_email` is always written, since the claim requires it, and so are the profile fields (`company`, `blog`, `email`, `twitter_username`, `location`, `description`) when they have a value, since the module has no default for them. `members_can_create_internal_repositories` has no declared default either, but the Terraform provider sends `false` when it is omitted, so it is treated as defaulting to `false` and written only when it is `true`.

The defaults are a copy of `modules/github-org-settings/variables.tf` of `prefapp/tfm` at the commit pinned by the Firestartr CLI (`c30c5dfd`, shared by the CLI versions 2.11.0, 3.0.0 and 3.3.2). **Review the table (`org_settings.go`) whenever the module ref changes**: if a default changes, an omitted setting silently takes the new one.

The settings are only returned to organization owners. If GitHub doesn't return `billing_email` or one of the policy settings (`default_repository_permission`, `members_can_create_repositories`, `members_can_create_public_repositories`, `members_can_create_private_repositories`, `members_can_create_pages`, `members_can_fork_private_repositories`, `web_commit_signoff_required`), the bootstrap fails with an error naming them during the GitHub Apps machinery step, because a missing setting can't be told apart from a default-valued one. For the other settings that have a module default (`members_can_create_internal_repositories`, `has_*_projects`, `members_can_create_public_pages`, `members_can_create_private_pages` and the `*_enabled_for_new_repositories` flags) it only prints a warning, and the module default applies. Limitation: the organization display name can't be set through the claim.

#### 2.3 Components

Each component represents a repository that will be created in the organization. All fields are mandatory. The parameters are:

- `name`: name of the repository claim.
- `description`: description of the repository.
- `repoName`: name of the repository. If not specified, it will be the same as `name`.
- `defaultBranch`: default branch name for the repository (usually `main` or `master`).
- `additionalBranches`: (optional) list of extra branches to create in the repository, in addition to `defaultBranch`. Each entry must have a `name` and, optionally, `orphan` (boolean, defaults to `false`). Set `orphan: true` to create the branch with no shared history with `defaultBranch` (e.g. a `deployment` branch holding only rendered manifests). This applies to any component, in any deployment mode. **Dedicated deployments auto-inject an orphan `deployment` branch on `state-sys-services`; you only need to set this manually for other components or custom cases.**
- `features`: list of features that will be installed in the repository. Each feature must have a `name` and, optionally, either a `version` or a `ref`. If `version` is omitted or equals `latest`, the latest avaliable version for the feature will be used. Use `ref` instead of `version` to pin the feature to a git ref (branch, tag or SHA) of the features repository (e.g. `ref: claims_repo-v2`); the generated claim will then contain `ref:` instead of `version:` and the latest-version resolution is skipped for that feature. `version` and `ref` are mutually exclusive: setting both is a validation error. The complete list of available features can be found in the [here](https://github.com/prefapp/features/blob/0e4e2ddac1b9afa83dc207a23d4abe8123e19ade/.release-please-manifest.json) (when setting a feature name from that list, omit the `packages/` prefix, i.e. `name: tech_docs` instead of `name: packages/tech_docs`).
- `secrets`: (optional) list of secrets that will be created in the repository. Each secret must have a `name` and a `value`. `name` will be the name of the secret in the repository, and `value` should be a reference to a secret in the [`SecretsClaim`](https://github.com/prefapp/daggerverse/blob/main/firestartr-bootstrap/templates/initial_claims.tmpl#L60-L77) (the link provided goes to the `main` branch version of the template file. Please select the appropriate version if needed). The format for referencing a secret from that file is: `ref:secretsclaim:firestartr-secrets:<secretName>`
- `variables`: (optional) list of variables that will be created in the repository. Each variable must have a `name` and a `value`. `name` will be the name of the variable in the repository, and `value` should be a reference to a secret in the [`SecretsClaim`](https://github.com/prefapp/daggerverse/blob/main/firestartr-bootstrap/templates/initial_claims.tmpl#L60-L77) (the link provided goes to the `main` branch version of the template file. Please select the appropriate version if needed). The format for referencing a secret from that file is: `ref:secretsclaim:firestartr-secrets:<secretName>`
- `labels`: (optional) list of labels that will be created in the repository. Existing labels are accepted on reruns using `gh label create --force`. In this case, used to create the `plan` label needed for the workflows of the `state_infra` feature to work.


### 3. Credentials File

#### 3.1 AWS terraform backend provider configuration

```yaml
# Credentialsfile.yaml
---
cloudProvider:
  name: aws
  config:
    bucket: tfstate-<customer_name>
    region: "eu-west-1"
    # You need to generate a temporary access key and secret key for the AWS credentials, using for example AWS CLI or AWS Console, and provide them in the fields below
    # from the AWS CLI, you can generate the temporary credentials
    # with the command `aws sts get-session-token --duration-seconds 3600`, which will give you credentials valid for 1 hour
    access_key: "<your-access-key>"
    secret_key: "<your-secret-key>"
    token: "<your-session-token>"
  source: hashicorp/aws
  type: aws
  version: ~> 4.0
github:
  prefappBotPat: "<your-prefapp-bot-pat>"  # Prefapp Bot's PAT for the customer, to access prefapp/features repository and use the features within the claims
  operatorPat: "<your-operator-pat>"  # GitOps operator's PAT for the customer, used to push to the git repositories with the generated claims and CRs
```

All the parameters must be filled. When copy pasting this file, `<placeholders>` must be replaced

The rest of the parameters of the `cloudProvider` section are the AWS S3 bucket credentials that will be used as the terraform backend for the `state-infra` repository.

- `github.prefappBotPat`: Personal Access Token for the Prefapp Bot user, used to download the features from the features repository.
- `github.operatorPat`: Personal Access Token for the Operator user, used to commit the deployment and ArgoCD application PRs to the `firestartr-<env>` organization.

#### 3.2 Azure dedicated deployment configuration

For dedicated (non-SaaS) deployments on Azure, set `deploymentMode: dedicated` in your `Bootstrapfile.yaml` and use the following `Credentialsfile.yaml` format:

```yaml
# Credentialsfile.yaml
---
cloudProvider:
  name: azure
  config:
    tenant_id: "<azure-tenant-id>"
    subscription_id: "<azure-subscription-id>"
    # Runtime identity: firestartr-mi User-Assigned Managed Identity.
    # Used in the deployed AKS cluster via Workload Identity (no client secret).
    client_id: "<firestartr-mi-client-id>"
    # Bootstrap identity: dedicated App Registration (Service Principal).
    # Used only during bootstrap in the local kind cluster by ESO and Terraform.
    # Delete the entire App Registration after bootstrap completes.
    bootstrap_client_id: "<bootstrap-sp-application-id>"
    bootstrap_client_secret: "<bootstrap-sp-client-secret>"
    storage_account_name: "tfstate<customer>"   # Azure Storage Account name for Terraform state
    container_name: "tfstate"
    resource_group_name: "rg-firestartr"        # Also used for DNS zone resource group
    key_vault_name: "firestartr-kv"             # Azure Key Vault name (no slashes in secret names)
    aks_cluster_name: "<aks-cluster-name>"      # Name of the target AKS cluster
    location: "<azure-region>"                  # Azure region, e.g. "westeurope" — must match resource group
    # aks_oidc_issuer_url: "<aks-oidc-issuer-url>"  # Optional — see field reference below
  source: hashicorp/azurerm
  type: azurerm
  version: "~> 3.0"
github:
  prefappBotPat: "<prefapp-bot-pat>"
  operatorPat: "<operator-pat>"
```

##### 3.2.1 Azure `cloudProvider.config` field reference

This subsection documents every field specific to Azure BYOC (dedicated) deployments in `cloudProvider.config`. Fields not listed here (`source`, `type`, `version`) follow the same convention as the AWS provider (§3.1).

- `tenant_id`: Entra ID (Azure AD) tenant ID that owns the subscription and the bootstrap App Registration.
- `subscription_id`: Azure subscription ID where the AKS cluster, storage account, and Key Vault live.
- `client_id`: Client ID of the `firestartr-mi` User-Assigned Managed Identity. Used by the **deployed** AKS state via Workload Identity — never needs a client secret.
- `bootstrap_client_id` / `bootstrap_client_secret`: Application (client) ID and secret of the **bootstrap** App Registration (Service Principal). Used only in the local kind cluster during bootstrap by ESO and Terraform. **Delete the entire App Registration after bootstrap completes**, not just the secret.
- `storage_account_name`: Azure Storage Account name used as the Terraform state backend for the dedicated `state-infra` repository.
- `container_name`: Blob container name inside `storage_account_name` where the Terraform state is stored.
- `resource_group_name`: Resource group containing the storage account; also used as the DNS zone resource group.
- `key_vault_name`: Azure Key Vault name (no slashes allowed in secret names) that ESO reads bootstrap/operator secrets from.
- `aks_cluster_name`: Name of the target AKS cluster. Used in `az aks get-credentials` during the sys-services bootstrap install (`cmd-apply-sys-services`).
- `location`: Azure region (e.g. `"westeurope"`) used when provisioning dedicated Managed Identities via TFWorkspace. Must match `resource_group_name`'s region.
- `aks_oidc_issuer_url`: *(optional)* OIDC issuer URL of the target AKS cluster, used to federate the external-dns Managed Identity's credential. If omitted, it is auto-fetched from the ARM API at bootstrap time (requires the bootstrap SP to have `Azure Kubernetes Service RBAC Cluster Admin` on the AKS cluster — see pre-flight requirements below). Set this explicitly only to override the auto-detected value or if the bootstrap SP cannot read the AKS resource directly.

And your `Bootstrapfile.yaml` must include `deploymentMode` and `domain`:

```yaml
# Bootstrapfile.yaml (dedicated Azure example)
---
deploymentMode: dedicated
domain: "azure-pre.firestartr.dev"   # Fully-qualified base domain; encodes env if needed
org: "<your-github-org>"
customer: "<customer-name>"
# (no 'env' field for dedicated deployments)
...
```

**Pre-flight requirements for dedicated Azure deployments:**

1. A `firestartr-mi` User-Assigned Managed Identity with OIDC federation configured on the AKS cluster.
2. A bootstrap App Registration (Service Principal) in Entra ID with:
   - `Key Vault Administrator` on the Azure Key Vault
   - `Storage Blob Data Contributor` on the Terraform state storage account
   - `Azure Kubernetes Service RBAC Cluster Admin` on the AKS cluster (needed for `az aks get-credentials --admin` during `cmd-apply-sys-services`, and also covers reading the cluster resource to auto-fetch `aks_oidc_issuer_url` — see §3.2.1)
   - `User Access Administrator` and `Contributor` at the resource group or subscription scope (needed because the bootstrap provisions a dedicated Managed Identity, a federated credential, and an RBAC role assignment for external-dns via Terraform)
   - A client secret (populate `bootstrap_client_id` and `bootstrap_client_secret` in the credentials file)
   - **Delete the entire App Registration after bootstrap completes.**

   > **Why the bootstrap SP needs actual Key Vault *data* access, not just management access:** this same Service Principal's credentials are copied into the kind cluster as the `azure-creds` Kubernetes Secret and used directly by External Secrets Operator's `SecretStore` to read real secret *values* from Key Vault (not just list secret names). A role that only grants control-plane/management access without data-plane secret read/write (e.g. a plain `Reader`) will pass ARM checks but fail when ESO tries to actually fetch the secrets. `Key Vault Administrator` covers both.
   >
   > The roles above are broader than strictly necessary (e.g. `Contributor` and `User Access Administrator` are granted at subscription scope in the current reference environment, not scoped down to the specific resource group or resources). Tightening this to least privilege is tracked as follow-up work, not a prerequisite for bootstrapping today.
3. Azure Key Vault populated with all required secrets using the `[a-zA-Z0-9-]` naming convention:
   - `fs-pem`, `fs-app-id`, `fs-<org>-installation-id`
   - `fs-admin-pem`, `fs-admin-app-id`, `fs-admin-<org>-installation-id`
   - `fs-argocd-pem`, `fs-argocd-app-id`, `fs-argocd-<org>-installation-id`
   - `fs-state-pem`, `fs-state-app-id`, `fs-state-<org>-installation-id`
   - `fs-checks-pem`, `fs-checks-app-id`, `fs-checks-<org>-installation-id`
   - `fs-import-pem`, `fs-import-app-id`, `fs-import-<org>-installation-id`
   - `github-webhook-secret`, `prefapp-bot-pat`, `firestartr-cli-version`
4. Delegated DNS zone matching `domain` in the Azure resource group.

**What the dedicated bootstrap does differently from SaaS:**

| Concern | SaaS (AWS) | Dedicated (Azure) |
|---|---|---|
| Repo targeting | `firestartr-<env>/<repo>` | `<bootstrap.Org>/<repo>` |
| Cluster services | ESO only (pre-provisioned) | Installs ESO + nginx + cert-manager + external-dns + ArgoCD |
| Webhook URL | `<customer>.events[.<env>].firestartr.dev` | `<customer>.events.<domain>` |
| Repos whose pushes refresh ArgoCD (`argoEvents.webhooks`) | `state-infra`, `state-github`, `state-secrets` | the same plus `state-sys-services` and `state-argocd` |
| Secret refs | AWS Parameter Store paths | Azure Key Vault dash-delimited names |
| Deployment values | `values.tmpl` (AWS/ALB/IAM) | `azure_values.tmpl` (Azure/nginx/MI) |

> **Important:** The `bootstrap_client_id` and `bootstrap_client_secret` belong to a dedicated App Registration created solely for this bootstrap run. The deployed state uses `firestartr-mi` via Workload Identity and never needs a client secret. **Delete the entire App Registration after bootstrap completes** — not just the secret.

#### 3.3 AWS dedicated deployment configuration

For dedicated deployments on an existing EKS cluster, set `deploymentMode: dedicated` and `domain` in your `Bootstrapfile.yaml` (§2.2), and use this `Credentialsfile.yaml`:

```yaml
# Credentialsfile.yaml
---
cloudProvider:
  name: aws
  config:
    region: "eu-west-1"
    bucket: "<tfstate-bucket>"                  # Terraform state bucket (required, never auto-calculated)
    # Bootstrap-only credentials: short-lived STS credentials of a principal with an EKS
    # access entry (cluster admin). Used by the kind cluster, the validations and
    # cmd-apply-sys-services. They are never written to Git or to the EKS cluster.
    access_key: "<access-key-id>"
    secret_key: "<secret-access-key>"
    token: "<session-token>"
    eks_cluster_name: "<eks-cluster-name>"
    # eks_oidc_issuer_url: "https://oidc.eks.<region>.amazonaws.com/id/<id>"  # Optional
    controller_role_arn: "arn:aws:iam::<account>:role/<controller-role>"
    external_secrets_role_arn: "arn:aws:iam::<account>:role/<external-secrets-role>"
    argocd_config_secrets_role_arn: "arn:aws:iam::<account>:role/<argocd-role>"
    external_dns_role_arn: "arn:aws:iam::<account>:role/<external-dns-role>"
    alb_controller_role_arn: "arn:aws:iam::<account>:role/<alb-controller-role>"
    certificate_arn: "arn:aws:acm:<region>:<account>:certificate/<id>"
    # route53_zone_id: "<hosted-zone-id>"        # Optional, recommended
    # vpc_id: "<vpc-id>"                          # Optional
  source: hashicorp/aws
  type: aws
  version: "~> 5.0"
github:
  prefappBotPat: "<prefapp-bot-pat>"
  operatorPat: "<operator-pat>"
```

##### 3.3.1 AWS `cloudProvider.config` field reference

- `region`: region of the EKS cluster, the SSM parameters, the ACM certificate and the state bucket.
- `bucket`: S3 bucket for the Terraform state of `state-infra`. Unlike SaaS, it is not derived from the customer name.
- `access_key` / `secret_key` / `token`: **bootstrap-only** static credentials (see "Bootstrap credential cleanup" below).
- `eks_cluster_name`: target EKS cluster. Used for `aws eks update-kubeconfig` in `cmd-apply-sys-services` and by the AWS Load Balancer Controller.
- `eks_oidc_issuer_url`: *(optional)* the cluster OIDC issuer. It is discovered with `eks:DescribeCluster`; when set, validation fails if it does not match the cluster.
- `controller_role_arn`, `external_secrets_role_arn`, `argocd_config_secrets_role_arn`, `external_dns_role_arn`, `alb_controller_role_arn`: pre-created IRSA roles (see the trust subjects below). The bootstrap does not create IAM roles.
- `certificate_arn`: ACM certificate used by the ALB of the webhook ingress. It must be `ISSUED`, be in `region`, and cover `<customer>.events.<domain>` (for example with `*.events.<domain>`).
- `route53_zone_id`: *(optional)* public hosted zone that external-dns may write to (`--zone-id-filter`). When omitted, external-dns writes to any public zone that its role allows and that matches `domain`.
- `vpc_id`: *(optional)* VPC for the AWS Load Balancer Controller. When omitted the controller reads it from the instance metadata, which needs an IMDS hop limit of 2 on the nodes.

##### 3.3.2 Pre-flight requirements for dedicated AWS deployments

1. An EKS cluster with IRSA enabled (an IAM OIDC provider for its issuer), public subnets tagged `kubernetes.io/role/elb=1` for the internet-facing ALB, and nodes that can pull public images.
2. An EKS access entry with `AmazonEKSClusterAdminPolicy` for the principal of the bootstrap credentials (for example the SSO administrator role).
3. The S3 state bucket.
4. A public Route 53 hosted zone that contains `domain`, delegated from its parent zone.
5. An ACM certificate in the cluster region covering `<customer>.events.<domain>`.
6. The 18 SSM parameters of §1.2 in the customer's account and region, **without the `<customer>` level**: the account belongs to a single customer, and the GitHub App name `fs-<customer>[-<app>]` already identifies each app. For example:

   - `/firestartr/fs-<customer>/pem`, `/firestartr/fs-<customer>/app-id`, `/firestartr/fs-<customer>/<org>/app-installation-id`
   - `/firestartr/fs-<customer>-admin/...`, `-argocd/...`, `-state/...`, `-checks/...` and `-import/...` with the same three parameters

   The bootstrap pushes `/firestartr/prefapp-bot-pat`, `/firestartr/firestartr-cli-version` and `/firestartr/github-webhook/secret` itself.
7. These IRSA roles. Each one must allow `sts:AssumeRoleWithWebIdentity` from the cluster OIDC provider for these subjects, with a `<issuer>:sub` condition (`StringEquals`, or a `StringLike` pattern such as `system:serviceaccount:firestartr:*`). If it sets `<issuer>:aud`, it must allow `sts.amazonaws.com`. `cmd-validate-bootstrap` checks every trust policy and rejects one with no `sub` condition, which would let any pod of the cluster assume the role.

   | Credentials field | Service account subjects | Permissions |
   |---|---|---|
   | `controller_role_arn` | `system:serviceaccount:firestartr:firestartr-firestartr-controller`, `system:serviceaccount:firestartr:firestartr-firestartr-tf-planner` | What the Terraform workspaces manage, plus the state bucket |
   | `external_secrets_role_arn` | `system:serviceaccount:firestartr:firestartr-firestartr-external-secrets` | `ssm:GetParameter*` on `/firestartr/*`, `ssm:DescribeParameters` |
   | `argocd_config_secrets_role_arn` | `system:serviceaccount:argocd:argocd-server`, `system:serviceaccount:argocd:argocd-application-controller`, `system:serviceaccount:argocd:argocd-applicationset-controller`, `system:serviceaccount:argocd:argocd-configuration-secrets` | `ssm:GetParameter*` on `/firestartr/*` (and `/sys-services/*` if used), `ssm:DescribeParameters` |
   | `external_dns_role_arn` | `system:serviceaccount:external-dns:external-dns` | `route53:ChangeResourceRecordSets` on the hosted zone; `route53:ListHostedZones`, `route53:ListResourceRecordSets`, `route53:ListTagsForResources` |
   | `alb_controller_role_arn` | `system:serviceaccount:kube-system:alb-ingress-controller` | The [AWS Load Balancer Controller policy](https://github.com/kubernetes-sigs/aws-load-balancer-controller/blob/main/docs/install/iam_policy.json) (the `prefapp/tfm` `aws-eks` module creates this role with `create_alb_ingress_iam = true`) |

   The subjects come from the release names and namespaces the bootstrap installs (release `firestartr` of the `firestartr` chart in namespace `firestartr`, ArgoCD in `argocd`, external-dns in `external-dns`, the ALB controller in `kube-system`). Do not rename them.

**Bootstrap credential cleanup:** the static `access_key`/`secret_key`/`token` are only used by the bootstrap. They go into the `aws-creds` Secret of the **local kind cluster** (deleted with the kind cluster), into the Terraform provider config of the kind cluster, and into the container that runs `cmd-apply-sys-services`. The state pushed to Git and the workloads in EKS only use the IRSA roles. After the bootstrap:

- delete the kind cluster (the last step of `step_by_step.sh`);
- let the STS session expire or revoke it (`aws sso logout`, or revoke the role sessions in IAM); if you used an IAM user access key instead, delete the key;
- delete the local `Credentialsfile.yaml` or remove the credentials from it.

**What dedicated AWS does differently from SaaS:**

| Concern | SaaS (AWS) | Dedicated (AWS) |
|---|---|---|
| Repo targeting | `firestartr-<env>/<repo>` | `<bootstrap.Org>/<repo>` |
| Cluster services | pre-provisioned | ESO, AWS Load Balancer Controller, external-dns (Route 53), Firestartr, ArgoCD, argo-events, argo-workflows |
| Ingress | ALB | ALB with `certificate_arn` (no nginx or cert-manager) |
| Webhook URL | `<customer>.events[.<env>].firestartr.dev` | `<customer>.events.<domain>` |
| Repos whose pushes refresh ArgoCD (`argoEvents.webhooks`) | `state-infra`, `state-github`, `state-secrets` | the same plus `state-sys-services` and `state-argocd` |
| IAM roles | `Firestartr-<customer>`, `FirestartrExternalSecretsStore-<customer>` (derived) | pre-created IRSA roles from the credentials file |
| Deployment values | `app-firestartr`, `values.tmpl` | `state-sys-services`, `kubernetes-sys-services/<deploymentPlatform>/`, `aws_values.tmpl` |
| Final SecretStore | `<customer>-aws-parameter-store` | `firestartr-firestartr-secret-store` (created by the Firestartr chart) |

`cmd-apply-sys-services` takes no `--external-dns-client-id` on AWS. `step_by_step.sh` only asks for it when `cloudProvider.name` is `azure`.

### 4. How to launch the bootstrap

`<your-kind-port>`: Replace with the port that kind is using to expose the Kubernetes API server (noted in step 1.1).

Main command:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
       --credentials-secret="file:./Credentialsfile.yaml" \
       call cmd-run-bootstrap \
       --kubeconfig="${HOME}/.kube" \
       --kind-svc=tcp://localhost:<your-kind-port>
```

This will launch the whole bootstrapping process. It will:

- Validate your configuration files
- Populate your kind cluster with the needed resources
- Import the org's existing groups and users
- Create the repositories specified in `Bootstrapfile.yaml`
- Upload the claims and crs files created to their respective repositories
- Create a deployment PR in `firestartr-<env>/app-firestartr`
- Create an application PR in `firestartr-<env>/state-argocd`

Also, the following AWS Parameter Store are going to be generated and/or uploaded (pushed):

- `/firestartr/<customer>/prefapp-bot-pat`: Personal Access Token for the Prefapp Bot user
- `/firestartr/<customer>/firestartr-cli-version`: Version of the Firestartr CLI to set as the default in the organization
- `/firestartr/<customer>/github-webhook/secret`: Secret for the GitHub Webhook

In dedicated AWS deployments these paths have no `<customer>` level (for example `/firestartr/prefapp-bot-pat`).


Rollback command:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
       --credentials-secret="file:./Credentialsfile.yaml" \
       call cmd-rollback \
       --kubeconfig="${HOME}/.kube" \
       --kind-svc=tcp://localhost:<your-kind-port>
```

This will rollback the changes done by the bootstrap process. It will:

- Delete the repositories created, along with their features and secrets
- Delete the groups created by the bootstrap process (not any that where imported)
- Delete the GitHub org's webhook created by the bootstrap process

⚠️  WARNING: This process will only delete the resources mentioned above. Any other resources created by the process, such as the deployment and ArgoCD applications PRs, the files created by merging them, or the Terraform state stored in the S3 bucket will not be deleted. Please make sure to manually delete those resources if needed.

Note that the rollback process may fail to delete a resource if it is in an error state. In that case, you will need to manually delete the resource. The process will output all changes done and failed deletions when it's finished.

All of these commands can be run separately, as described in step 6.

## 5. Step by step script

It is provided a ```step_by_step.sh``` script to help with the bootstrap process.

This script executes the provisioning pipeline in sequential stages, ensuring that prerequisite tasks are completed before moving to deployment steps.
At critical junctures, the pipeline will pause and require explicit user input to determine the next action, especially if a previous step failed.

🛑 User Intervention Required
When the script encounters a non-fatal error during a setup stage (e.g., resources already exist or a validation warning),
it will halt and prompt you to decide how to proceed.

```sh
# copy the script
cp step_by_step.sh my-steps.sh

# edit the file and fill the needed data at the top
vim my-steps.sh

# run the script
bash my-steps.sh

```

### 5.1 Step by step script flags

- `-k` or `--kind-cluster-name`: the name of the kind cluster to use. If not provided, the script will prompt the user to create a new kind cluster, with an automatically generated cluster name.
- `-d` or `--delete-cluster-on-failure`: if set, the kind cluster will be deleted if any step fails.
- `--auto-execute-script`: if set, the script will not prompt the user for input and will automatically proceed to the next step. This option is not recommended unless the script is being executed in a testing environment.
- `-w` or `--wait-time`: time in seconds to wait between steps when `--auto-execute-script` is set. Default is 5 seconds.
- `-e` or `--extract-claim`: the name of a claim to extract from the cache volume after rendering. The claim YAML and any associated custom resources are exported to `./boot/extracted/<claim-name>`. Requires a valid `VOLUME_ID` set in the script header.
- `-h` or `--help`: display a help message showing all the previous commands.

## 6. Individual commands

You can run the individual commands that compose the bootstrap process separately. This is useful for debugging or if you want to run only a part of the process. They are:

Create persistent volume:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
       --credentials-secret="file:./Credentialsfile.yaml" \
       call cmd-create-persistent-volume \
       --volume-name "firestartr-init"
```

This will create a persistent volume in dagger that will be used to cache resources between commands. Note the volume ID returned, as it will be needed in the commands that need it (it will be marked as `<your-volume-id>`, and will be the SHA outputed by this command).


Validate bootstrap configuration:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
       --credentials-secret="file:./Credentialsfile.yaml" \
       call cmd-validate-bootstrap
```

This will validate the bootstrap configuration files.


Initialize secrets machinery:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
       --credentials-secret="file:./Credentialsfile.yaml" \
       call cmd-init-secrets-machinery \
       --kubeconfig="${HOME}/.kube" \
       --kind-svc=tcp://localhost:<your-kind-port>
```
This will initialize the secrets machinery in the kind cluster, installing Helm and creating the secrets necesary for the bootstrap process. The following AWS Parameter Store parameters will also be generated and/or uploaded (pushed):
- `/firestartr/<customer>/prefapp-bot-pat`: Personal Access Token for the Prefapp Bot user
- `/firestartr/<customer>/firestartr-cli-version`: Version of the Firestartr CLI to set as the default in the organization
- `/firestartr/<customer>/github-webhook/secret`: Secret for the GitHub Webhook

In dedicated AWS deployments these paths have no `<customer>` level (for example `/firestartr/prefapp-bot-pat`).

Initialize GitHub Apps machinery:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
      --credentials-secret="file:./Credentialsfile.yaml" \
      call cmd-init-github-apps-machinery \
      --kubeconfig="${HOME}/.kube" \
      --kind-svc=tcp://localhost:<your-kind-port>
```

This will initialize the GitHub Apps machinery in the kind cluster, populating the variables needed for the bootstrap process to work, as well as check the org's plan and if the `<org>-all` group already exists.

Import and create resources:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
       --credentials-secret="file:./Credentialsfile.yaml" \
       call cmd-import-resources \
       --kubeconfig="${HOME}/.kube" \
       --kind-svc=tcp://localhost:<your-kind-port> \
       --cache-volume=<your-volume-id>
```

Import existing org resources (groups, users) and create the ones needed by Firestartr (groups, repositories and webhooks). These are saved to `--cache-volume` for later use.

Push created resources:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
      --credentials-secret="file:./Credentialsfile.yaml" \
      call cmd-push-resources \
      --kubeconfig="${HOME}/.kube" \
      --kind-svc=tcp://localhost:<your-kind-port> \
      --cache-volume=<your-volume-id>
```

Push the created claims and crs files stored in `--cache-volume` to their respective repositories.

For dedicated/BYOC deployments, configure the sys-service Helm repositories first:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
  --credentials-secret="file:./Credentialsfile.yaml" \
  call cmd-push-helm-repositories
```

This opens a separate PR in `<org>/.firestartr`, adding only missing HTTP sources
under `helm_repositories/`. Existing entries are preserved. The current BYOC charts
use no OCI sources, so `docker_registries/` is unchanged. If all sources are already
configured, no PR is created. Merge this PR before publishing the deployment.
The step-by-step script pauses for this merge, including in automatic mode.

Create deployment PR:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
       --credentials-secret="file:./Credentialsfile.yaml" \
       call cmd-push-deployment
```

- **SaaS:** Creates a deployment PR in `firestartr-<env>/app-firestartr`.
- **Dedicated:** Creates a deployment PR in `<org>/state-sys-services` with all sys-service release descriptors and values.

Dedicated deployment publishing checks the `.firestartr` default branch and stops
if any required Helm sources are still missing, including when invoked directly.

Apply sys-services with values (**dedicated only**):

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
       --credentials-secret="file:./Credentialsfile.yaml" \
       call cmd-apply-sys-services \
       --docker-socket=/var/run/docker.sock \
       --kind-svc=tcp://localhost:<your-kind-port> \
       --kind-cluster-name=<your-kind-cluster-name>
```

This step is **only needed for dedicated deployments**. It renders the provider-specific Helm values and applies them directly to the cluster, ensuring all cluster services are correctly configured from the start.

- **Azure:** applies ESO, the Firestartr controller, nginx, cert-manager, external-dns, ArgoCD, argo-events and argo-workflows to the AKS cluster named by `aks_cluster_name`. Pass the external-dns Managed Identity client ID with `--external-dns-client-id=<client-id>`.
- **AWS:** gets a kubeconfig with `aws eks update-kubeconfig` for `eks_cluster_name`, using the bootstrap credentials, and applies ESO, the AWS Load Balancer Controller, external-dns, the Firestartr controller, ArgoCD, argo-events and argo-workflows with their IRSA roles. It waits for the ESO and ALB webhooks to be ready before applying the resources they validate. No `--external-dns-client-id` is needed.
- **Both:** finally applies the root ArgoCD Applications, `apps` and `sys-services`, the same manifests that `cmd-push-argo` puts at the root of `state-argocd`. They create every other Application and ApplicationSet. Until the `state-argocd` PR is merged they report that their path does not exist; ArgoCD syncs them as soon as it is, with no manual `kubectl apply`.

> Merge the `state-sys-services` PR **before** running this step so the desired state is recorded in git first.

Create ArgoCD application PR:

```shell
dagger --bootstrap-file="./Bootstrapfile.yaml" \
       --credentials-secret="file:./Credentialsfile.yaml" \
       call cmd-push-argo
```

- **SaaS:** Creates an application PR in `firestartr-<env>/state-argocd`.
- **Dedicated:** Creates an application PR in `<org>/state-argocd` and patches `<org>/state-sys-services` with the ArgoCD secrets entry.

The dedicated `state-argocd` PR includes the three Firestartr state applications,
root `Application.apps.yaml` and `Application.sys-services.yaml` manifests, and an
ApplicationSet/AppProject pair under `sys-services/` for each bootstrapped service:
External Secrets, Firestartr, nginx, cert-manager, external-dns, ArgoCD, ArgoCD configuration secrets,
Argo Events, and Argo Workflows. These ApplicationSets watch the `deployment` branch
of `<org>/state-sys-services` under `kubernetes-sys-services/firestartr-aks/`.
Each project allows the matching repository, destination namespace, and required
cluster resources. All ArgoCD control manifests are placed in the `argocd` namespace.

## 7. Troubleshooting

The `kubectl apply` commands have a timeout of 10 hours. This is done to allow time for debugging and fixing the issue. If you see any `kubectl apply` command executing for two minutes or more without finishing, this probably indicates that an error happened. Without stopping Dagger, note the CR that's being applied and enter the cluster via `k9s`. Then:

- Check the CR actually has an error status. Maybe the process is taking a while to finish.
- If the CR has an error status, the actual error message won't appear in it (instead a generic error message will be shown). To see the actual error message, go to the `tfresults` CRD and select the record whose name matches the one in the error status of the CR you're debugging.
- You can also check the logs of the pod running the controller. It will be in the namespace `default` and its name will be similar to `firestartr-init-firestartr-init-<random-string>`.

## 8. Updating an already existing repository

In some cases, we might want to use this module to update an already bootstrapped repository: when we want to update a claims repository with the `claims_repo` feature from `1.X.Y` to `2.X.Y`, as version `2.X.Y` requires creating the `state-repo` repository and adding it to the ArgoCD ecosystem. In those cases, this module can be used to simplify that process, though it also can be done manually. The steps to do it are:

- Add the following to the Bootstrapfile.yaml configuration file:

```
createWebhook: false

pushFiles:
  providers:
    ....
    secrets:
      push: true  # Set all other <provider>.push values to false
      repo: "state-secrets"

components:
  - name: "state-secrets"
    description: "Firestartr secrets wet repository"
    defaultBranch: main
    features:
      - name: state_secrets
```

- Execute the Bootstrap process:
1. The first five steps will create the new repository and push the ExternalSecrets.firestartr-secrets.yaml file to it.
2. Skip the Push organization state secrets step, as this creates the secrets in the GitHub org and that was already done by the first Bootstrap process.
3. The two ArgoCD steps should create new PRs in app-firestartr and state-argocd. state-sys-services will be skipped as no changes are necessary and a warning will be shown on screen, but this is normal and can be safely ignored.
- Give fs-<org>-argocd and fs-<org>-state access to the newly created state-secrets
- The ExternalSecrets.firestartr-secrets.yaml file stored in state-infra must be manually deleted. Since a new one already exists in state-secrets and these files have no tfStateKey nothing should happen

[More info](https://github.com/firestartr-pro/firestartr/issues/1999#issuecomment-4519670990)

## 9. Flow chart
![BootstrapDiagram drawio](https://github.com/user-attachments/assets/1c824119-b147-47bb-b8f8-8cc17db29c6a)
