# firestartr-config

Models the `.firestartr` configuration directory that drives Firestartr deployments and validates it against the Firestartr-owned dot-firestartr contracts.

## Schema validation

Configuration under `apps/`, `platforms/`, `docker_registries/`, and `helm_repositories/` is validated **before** decoding/using it against the corresponding contract schemas:

- `apps.schema.json`
- `platforms.schema.json`
- `docker_registries.schema.json`
- `helm_repositories.schema.json`

Runtime schemas are resolved from the `@firestartr/firestartr-claims_schemas` npm package by default, or from an explicit alternative source (Dagger directory, npm mirror or raw HTTP base).

### Source selection, versioning and pinning policy

- `schemaVersion` (default: `v3`) selects the schema release. `v3` (also `3`, `3.x`, `3.2`, `3.2.x`) resolves to the newest **stable** release of that line (prereleases such as `3.2.0-snapshot.*` are ignored), so the module follows non-breaking schema releases without a code change. Pass an exact version (e.g. `v3.2.0`) to pin deterministically, or a dist-tag such as `latest` to opt into the newest release overall. For raw HTTP and directory sources the requested value is used as-is as the path segment.
- `schemaDirectory` (optional, `*dagger.Directory`): **portable offline/pre-fetched schema source**. When provided, schemas are read via the Dagger API from `<schemaVersion>/<contract>.schema.json` inside the directory and it takes precedence over `schemaBaseURL`. This is the supported way to use schemas available on the caller's machine (pass them in as a directory), since the module runtime cannot read caller-host filesystem paths.
- `schemaBaseURL` (optional) selects the remote schema source when `schemaDirectory` is not provided:
  - empty (default), `"npm"` or `"npm:"`: resolve the npm package `@firestartr/firestartr-claims_schemas` from the default npm registry.
  - `http(s)` URL: treated as a raw schema file base and resolved as `<base>/<schemaVersion>/<contract>.schema.json`.
  - `"npm+http(s)://..."`: resolve the npm package from the given registry/mirror base.
- The module tracks the `v3` line by default. If the selected remote source cannot resolve/fetch the requested schemas, resolution fails fast with an actionable error; provide `schemaDirectory` with pre-fetched schemas to validate offline.

### Resolution, caching and failure behavior

- raw HTTP/docs source: each contract schema is fetched over HTTP(S) from `<base>/<version>/<contract>.schema.json`.
- npm source (explicit): package metadata and the version tarball are resolved over HTTP(S), tarball integrity is verified (`dist.integrity`, with `dist.shasum` fallback), and `package/dot-firestartr/*.schema.json` contracts are extracted in-memory (pure Go, no Node/npm runtime dependency).
- directory source: contract schemas are read from `schemaDirectory` via the Dagger API at `<schemaVersion>/<contract>.schema.json`.
- Each provider load compiles contract schemas once per `New` invocation and caches compiled schemas in-memory for that load; contract bytes are fetched/read once per contract per load (no per-contract recompilation/refetch).
- Fetch/read/resolve/parse/compile/verification failures and validation failures are surfaced as actionable diagnostics including the file (when applicable), contract, requested/resolved version and schema source (raw URL/base, package/registry/metadata/tarball, or schema directory and path), and cause/reason. Invalid configuration (including registries) fails loading; invalid entries are never silently dropped.
- Runtime validation uses the selected `schemaVersion`/source. The validated documents are returned as written; no Go model of the contracts exists to diverge from the schema.

## Documents, not types

The published JSON Schemas are the only definition of the contracts. The module deliberately has no Go model of them (generated or hand-written), so a new schema release needs no code change here.

- `apps`, `platforms`, `docker_registries` and `helm_repositories` are validated against the selected schema and exposed as JSON arrays (`Apps`, `Platforms`, `Registries`, `Repositories`) of the documents exactly as written, including properties the module has never heard of. `FindPlatformByName` returns one platform document as JSON.
- Consumers parse only the properties they use into small local structs and fail loudly when a property they need is empty. The schema guarantees required properties are present; the consumer-side check catches a renamed property.
- Contract validation and its diagnostics live in `schema_validation.go`; schema resolution from npm (including `v3` ranges and tarball integrity checks) lives in `internal/npmschemas`.
- Tests need network access to npm or a mirror; the schemas they use are cached in the gitignored `testdata/` directory (delete it to refresh).

## Language

**Platform**:
A named deployment target (e.g. a Kubernetes cluster) with a type, a set of
tenants and environments, and constraints on which Claim resource types and
providers are allowed.
_Avoid_: cluster, environment, target

**App**:
A Firestartr-managed application grouping services for a given tenant and
environment.
_Avoid_: workload, service, deployment

**Registry**:
A container image registry configuration used by Firestartr-managed deployments.
_Avoid_: image repository, image source

**dotFirestartr directory**:
The `.firestartr/` directory containing the platform, app, registry, and
repository YAML configurations consumed by this module.
_Avoid_: config dir, values dir

## Compatibility impact

- Constructor is schema-aware: `New(dotFirestartr, schemaVersion?, schemaBaseURL?, schemaDirectory?)` with default `schemaVersion` `v3`.
- Runtime schema source defaults to the npm package `@firestartr/firestartr-claims_schemas`. `schemaBaseURL` selects the remote source when `schemaDirectory` is not provided: empty or `"npm"` = that npm package, `http(s)` = raw schema file base (`<base>/<schemaVersion>/<contract>.schema.json`), `"npm+http(s)://..."` = npm registry/mirror. For offline/pre-fetched schemas, pass `schemaDirectory` (`*dagger.Directory`) containing `<schemaVersion>/<contract>.schema.json` (read via the Dagger API); it takes precedence over `schemaBaseURL`. Caller-host filesystem paths in `schemaBaseURL` are not a supported offline fallback (the module runtime cannot read them).
- Apps: service definitions use `services` (no longer `image_types`); valid service lists have the shape `[{repo, service_names, platforms?}]`.
- Docker registries: required `name`, `registry` (host only, no scheme/port), `image_types`, `default`, `auth_strategy` (`aws_oidc|azure_oidc|generic|ghcr|dockerhub|none`), and `base_paths` with required `services` (optional `charts`). Invalid registries now fail validation instead of being silently dropped.
- Helm repositories: require non-empty `name` and `url` beginning with `http://`, `https://`, or `oci://`.
- Platforms: `platforms/` remains canonical and both `.yaml` and `.yml` files are supported/validated.
- Breaking API change: `Apps`, `Platforms`, `Registries` and `Repositories` are now JSON strings instead of typed objects, and `FindPlatformByName` returns JSON (and errors when the platform is missing). `hydrate-orchestrator`, `hydrate-kubernetes` and `hydrate-tfworkspaces` have been migrated; any other consumer must parse the JSON itself.
