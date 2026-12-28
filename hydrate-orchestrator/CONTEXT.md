# hydrate-orchestrator

The pull-model rendering pipeline that coordinates hydration of Kubernetes
objects, Terraform workspaces, and secrets into the wet repository.

## Language

**Image matrix**:
A JSON document listing the container images to update during an image-update
hydration pass, keyed by tenant, app, env, service, and image key.
_Avoid_: image list, image config

**Dry repository**:
The repository containing the source Claims and configuration that hydration
reads from.
_Avoid_: claims repo, source repo

**Wet repository**:
The repository that receives the rendered Kubernetes objects, Terraform
Workspace CRs, and Secrets. ArgoCD watches it and hydration opens pull requests
against it.
_Avoid_: rendered repo, output repo

**Claim**:
A source document describing a resource to provision, such as a Terraform
workspace. Hydration renders each Claim into a CR in the wet repository.
Claims live in the dry repository at `<platform>/<tenant>/<env>/<claim>.yaml`.
_Avoid_: request

**Platform**:
A named configuration under `.firestartr/platforms/` that lists the tenants and
envs it covers and which resource types it allows (its allowed claims).
_Avoid_: environment, cluster

**Allowed claim**:
An entry in a Platform's `allowedClaims`. It maps one or more resource types to
the providers and backend used to render them. The `"*"` resource type is a
fallback for any type not listed explicitly.
_Avoid_: claim rule, permission

**Context**:
The providers and backend a Terraform workspace Claim renders with. It is
always inferred from the Platform. A Claim must not define it.
_Avoid_: provider config

**Tenant** / **Env**:
The two levels below a Platform in the dry repository layout. A Platform
applies to a Claim only if it lists both its tenant and its env.
