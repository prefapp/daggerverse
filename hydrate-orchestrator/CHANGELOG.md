# Changelog

## [7.0.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.6.1...hydrate-orchestrator-v7.0.0) (2026-12-28)


### Bug Fixes

* **`hydrate-orchestrator`:** reject explicit contexts in TFWorkspace claims and allow usage of * in platform configuration ([#522](https://github.com/prefapp/daggerverse/issues/522)) ([d035f16](https://github.com/prefapp/daggerverse/commit/d035f16c165d605318324006bc8f3f05da85cd87))


### Miscellaneous Chores

* **hydrate-orchestrator:** fix release to 7.0.0 ([0866b20](https://github.com/prefapp/daggerverse/commit/0866b200dcc18177c8b036f84b4bd17d2d7f72e1))

## [6.6.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.6.0...hydrate-orchestrator-v6.6.1) (2026-12-17)


### Bug Fixes

* update gh dependency ([#525](https://github.com/prefapp/daggerverse/issues/525)) ([3f868a5](https://github.com/prefapp/daggerverse/commit/3f868a560321a309c57a774bd27b279fcc8ecdaf))

## [6.6.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.5.0...hydrate-orchestrator-v6.6.0) (2026-12-07)


### Features

* use npm schema package as schema source of truth ([#509](https://github.com/prefapp/daggerverse/issues/509)) ([5f57278](https://github.com/prefapp/daggerverse/commit/5f57278e4be3e1f52247e7140efd620bc527b84f))


### Bug Fixes

* **hydrate-orchestrator:** follow redirects and fail on HTTP errors when downloading remoteArtifacts ([#516](https://github.com/prefapp/daggerverse/issues/516)) ([c14374b](https://github.com/prefapp/daggerverse/commit/c14374b1755f739e5c9f5efe094058ccbad9f211))

## [6.5.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.4.4...hydrate-orchestrator-v6.5.0) (2026-12-03)


### Features

* **hydrate-orchestrator:** update docker image tag and reference to new registry ([#512](https://github.com/prefapp/daggerverse/issues/512)) ([866003b](https://github.com/prefapp/daggerverse/commit/866003b6f2f0010c99d3a5cb442addc64a762bf1))

## [6.4.4](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.4.3...hydrate-orchestrator-v6.4.4) (2026-10-26)


### Bug Fixes

* **`hydrate-orchestrator`:** simultaneous dispatches not working properly ([#503](https://github.com/prefapp/daggerverse/issues/503)) ([c756d23](https://github.com/prefapp/daggerverse/commit/c756d23973f59681f2efa60270944a92fa037531))

## [6.4.3](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.4.2...hydrate-orchestrator-v6.4.3) (2026-07-09)


### Bug Fixes

* allow automerge when creating deployments manually ([#481](https://github.com/prefapp/daggerverse/issues/481)) ([cc170cc](https://github.com/prefapp/daggerverse/commit/cc170cc61e66be90440b8ef3a67ca1825ff8a33c))

## [6.4.2](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.4.1...hydrate-orchestrator-v6.4.2) (2026-05-13)


### Bug Fixes

* Update TfWorkspaceDeployment structure and glob pattern handling ([#468](https://github.com/prefapp/daggerverse/issues/468)) ([dfd1232](https://github.com/prefapp/daggerverse/commit/dfd1232ceabadf5fa6840f8e31335f6c7728f83d))

## [6.4.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.4.0...hydrate-orchestrator-v6.4.1) (2026-04-24)


### Bug Fixes

* Add --include-crds flag to helmfile template commands in RenderApp and RenderSysService ([#462](https://github.com/prefapp/daggerverse/issues/462)) ([9b262fc](https://github.com/prefapp/daggerverse/commit/9b262fc7535cacb4d0d466b0827f709755b03b15))

## [6.4.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.10...hydrate-orchestrator-v6.4.0) (2026-04-17)


### Features

* Add OCI support to Helm repositories and update related logic ([#394](https://github.com/prefapp/daggerverse/issues/394)) ([056e1b6](https://github.com/prefapp/daggerverse/commit/056e1b6ba6c79e423a7523aed5be67e44d7d09ca))

## [6.3.10](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.9...hydrate-orchestrator-v6.3.10) (2026-04-15)


### Bug Fixes

* Updated all commit messages to include the ci: prefix ([#422](https://github.com/prefapp/daggerverse/issues/422)) ([d1ff06d](https://github.com/prefapp/daggerverse/commit/d1ff06d72afb51ea16b1f79fd6fc47f561ddefe2))

## [6.3.9](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.8...hydrate-orchestrator-v6.3.9) (2025-12-23)


### Bug Fixes

* Added validations for tfworkspace and secrets deployments ([#366](https://github.com/prefapp/daggerverse/issues/366)) ([3e5f5f5](https://github.com/prefapp/daggerverse/commit/3e5f5f57cbfb27fb450b2328fe509137fc456f5e))

## [6.3.8](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.7...hydrate-orchestrator-v6.3.8) (2025-09-05)


### Bug Fixes

* Missing LocalGhCliPath parameters ([#320](https://github.com/prefapp/daggerverse/issues/320)) ([ae4bf4f](https://github.com/prefapp/daggerverse/commit/ae4bf4f5fe1398ba0cccef9089fd32c240833e20))

## [6.3.7](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.6...hydrate-orchestrator-v6.3.7) (2025-08-22)


### Bug Fixes

* Handle errors better when no files are committed ([#311](https://github.com/prefapp/daggerverse/issues/311)) ([3aa0431](https://github.com/prefapp/daggerverse/commit/3aa04318ba9d5a493c533fa596b02e4dea1e7d06))
* Use local gh binary instead of downloading ([#309](https://github.com/prefapp/daggerverse/issues/309)) ([cc8d4c4](https://github.com/prefapp/daggerverse/commit/cc8d4c432a158eb47fa8c9aedc342ad56b4b4460))

## [6.3.6](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.5...hydrate-orchestrator-v6.3.6) (2025-08-12)


### Bug Fixes

* Update gh version ([#303](https://github.com/prefapp/daggerverse/issues/303)) ([f8fa1db](https://github.com/prefapp/daggerverse/commit/f8fa1db2ac185b5e5361f7788fdceb32eed4e9f6))

## [6.3.5](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.4...hydrate-orchestrator-v6.3.5) (2025-08-12)


### Bug Fixes

* Commit() call not being executed ([#296](https://github.com/prefapp/daggerverse/issues/296)) ([713daff](https://github.com/prefapp/daggerverse/commit/713daff9c0c02d105dddf69d6dae6e407ca61018))
* Refactor labels creation ([#299](https://github.com/prefapp/daggerverse/issues/299)) ([47df764](https://github.com/prefapp/daggerverse/commit/47df764bbac01aac87de2240b73efa0137853569))
* Updated GH version to 1.3.0 for hydrate-orchestrator and update-claims-features ([#283](https://github.com/prefapp/daggerverse/issues/283)) ([32fc094](https://github.com/prefapp/daggerverse/commit/32fc094252f9c8f4a41194e1d377b086ce53db0b))

## [6.3.4](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.3...hydrate-orchestrator-v6.3.4) (2025-07-09)


### Bug Fixes

* YAML indentation ([#268](https://github.com/prefapp/daggerverse/issues/268)) ([144a9cf](https://github.com/prefapp/daggerverse/commit/144a9cf23bd6e3ffec46beceeb68bd30dc5dfde7))

## [6.3.3](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.2...hydrate-orchestrator-v6.3.3) (2025-07-09)


### Bug Fixes

* Updated hydrate-orchestrator Gh container and gh-commit plugin versions ([#259](https://github.com/prefapp/daggerverse/issues/259)) ([a7dea1b](https://github.com/prefapp/daggerverse/commit/a7dea1b54dd5f53f009ead65f443b6df0fe6aa02))

## [6.3.2](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.1...hydrate-orchestrator-v6.3.2) (2025-06-30)


### Bug Fixes

* Remove unused module ([#253](https://github.com/prefapp/daggerverse/issues/253)) ([eb890a4](https://github.com/prefapp/daggerverse/commit/eb890a449a48633768181338ca3304e3e24419f3))

## [6.3.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.3.0...hydrate-orchestrator-v6.3.1) (2025-06-30)


### Bug Fixes

* filter reviewers and add error handling ([#249](https://github.com/prefapp/daggerverse/issues/249)) ([26c55ee](https://github.com/prefapp/daggerverse/commit/26c55ee1aee0981d8ddc524fa218a9f808af6d0b))

## [6.3.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.2.2...hydrate-orchestrator-v6.3.0) (2025-06-26)


### Features

* Modify render function for hydrate-orchestrator ([#244](https://github.com/prefapp/daggerverse/issues/244)) ([7e35199](https://github.com/prefapp/daggerverse/commit/7e35199d37bba66cf73f46c6215fe2ea69e244a7))

## [6.2.2](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.2.1...hydrate-orchestrator-v6.2.2) (2025-06-19)


### Bug Fixes

* improve deployment pr information ([#219](https://github.com/prefapp/daggerverse/issues/219)) ([7a1f43a](https://github.com/prefapp/daggerverse/commit/7a1f43affb7ad30a89a11efcd39f484a60255195))

## [6.2.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.2.0...hydrate-orchestrator-v6.2.1) (2025-06-13)


### Bug Fixes

* Add yaml validation after rendering ([#238](https://github.com/prefapp/daggerverse/issues/238)) ([7d733a6](https://github.com/prefapp/daggerverse/commit/7d733a6884bc9438fcd6cf214f466771d9992de7))

## [6.2.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.1.1...hydrate-orchestrator-v6.2.0) (2025-06-05)


### Features

* update firestartr version to v1.41.1 ([#221](https://github.com/prefapp/daggerverse/issues/221)) ([41fd6c9](https://github.com/prefapp/daggerverse/commit/41fd6c9cce16af3414af095bb44a1dc3343740a3))

## [6.1.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.1.0...hydrate-orchestrator-v6.1.1) (2025-06-02)


### Bug Fixes

* path separator ([#217](https://github.com/prefapp/daggerverse/issues/217)) ([16fbe95](https://github.com/prefapp/daggerverse/commit/16fbe957b1c170a80a101b12b90ca7b59e6a934e))

## [6.1.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v6.0.0...hydrate-orchestrator-v6.1.0) (2025-05-30)


### Features

* add doc to hydrate orchestrator ([#200](https://github.com/prefapp/daggerverse/issues/200)) ([63b2490](https://github.com/prefapp/daggerverse/commit/63b2490dc5e4e9021ab0eeb5dcd5dc218034e19b))
* default docker image and helmfile docker image v1 support ([#212](https://github.com/prefapp/daggerverse/issues/212)) ([a92509e](https://github.com/prefapp/daggerverse/commit/a92509e5d2bfb6c36012a84288397acb7c3fc627))
* move dependant orchestrator modules ([#197](https://github.com/prefapp/daggerverse/issues/197)) ([680873d](https://github.com/prefapp/daggerverse/commit/680873d8c902fc075efe06e36da43b42e78340b0))


### Bug Fixes

* revert original pr creation method ([#202](https://github.com/prefapp/daggerverse/issues/202)) ([6bf81e0](https://github.com/prefapp/daggerverse/commit/6bf81e0ba177181dd335ad84855984be2210ceb0))

## [6.0.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v5.0.2...hydrate-orchestrator-v6.0.0) (2025-04-29)


### ⚠ BREAKING CHANGES

* force major

### Features

* force major ([366f8fa](https://github.com/prefapp/daggerverse/commit/366f8fa19dcbe0d1122a44f015ff1ceca1355302))
* force update minor ([9f4a687](https://github.com/prefapp/daggerverse/commit/9f4a68700937305350cf4239e9192a2d4b4f8873))


### Bug Fixes

* not needed renders ([#180](https://github.com/prefapp/daggerverse/issues/180)) ([bd18268](https://github.com/prefapp/daggerverse/commit/bd182689ab744ec3d8ec0abccbf9ecf375fada51))

## [5.0.2](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v5.0.1...hydrate-orchestrator-v5.0.2) (2025-03-28)


### Bug Fixes

* force upgrade version ([69c4f44](https://github.com/prefapp/daggerverse/commit/69c4f44d98dac4c055762f755b8f672e962c41b8))

## [5.0.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v5.0.0...hydrate-orchestrator-v5.0.1) (2025-03-26)


### Bug Fixes

* kubernetes version ([#168](https://github.com/prefapp/daggerverse/issues/168)) ([31c00f6](https://github.com/prefapp/daggerverse/commit/31c00f6fb4aaf1cfc080b524b97feb308a7f5fc4))

## [5.0.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v4.0.0...hydrate-orchestrator-v5.0.0) (2025-03-19)


### ⚠ BREAKING CHANGES

* upgrade dagger v0.16.3 ([#160](https://github.com/prefapp/daggerverse/issues/160))

### Features

* upgrade dagger v0.16.3 ([#160](https://github.com/prefapp/daggerverse/issues/160)) ([9ec5dae](https://github.com/prefapp/daggerverse/commit/9ec5daeed83845320550ac5689bc7cb622d56db3))

## [4.0.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v3.0.0...hydrate-orchestrator-v4.0.0) (2025-03-18)


### ⚠ BREAKING CHANGES

* provoke major

### Features

* provoke major ([a375b88](https://github.com/prefapp/daggerverse/commit/a375b88e1c41ef59457ab8ba79e00a7f39f58e0d))
* support secrets render on module ([#155](https://github.com/prefapp/daggerverse/issues/155)) ([02543a1](https://github.com/prefapp/daggerverse/commit/02543a191ccbe2a4f61b1775f49e7d7b9c57dd4f))

## [3.0.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v2.4.1...hydrate-orchestrator-v3.0.0) (2025-03-05)


### ⚠ BREAKING CHANGES

* support infer providers ([#152](https://github.com/prefapp/daggerverse/issues/152))

### Features

* support infer providers ([#152](https://github.com/prefapp/daggerverse/issues/152)) ([cc34318](https://github.com/prefapp/daggerverse/commit/cc343181a57a2c74d2a5cab95b259a6e0d5b01f2))

## [2.4.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v2.4.0...hydrate-orchestrator-v2.4.1) (2025-03-03)


### Bug Fixes

* cr annotation `firestartr.dev/last-state-pr` does not work properly ([#149](https://github.com/prefapp/daggerverse/issues/149)) ([97bc2e2](https://github.com/prefapp/daggerverse/commit/97bc2e287e934d2df50a8486f1990231a609c63d))

## [2.4.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v2.3.0...hydrate-orchestrator-v2.4.0) (2025-03-03)


### Features

* support last state pr ([#146](https://github.com/prefapp/daggerverse/issues/146)) ([77b93ba](https://github.com/prefapp/daggerverse/commit/77b93ba05cc39b93c9db54e0a6232505b185164c))

## [2.3.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v2.2.0...hydrate-orchestrator-v2.3.0) (2025-02-26)


### Features

* add deployment info ([#144](https://github.com/prefapp/daggerverse/issues/144)) ([2c7e3a3](https://github.com/prefapp/daggerverse/commit/2c7e3a3ec4c52e8a8f5f4f23c071b66eee7576e4))
* hydrate-tfworkspaces ([#109](https://github.com/prefapp/daggerverse/issues/109)) ([ef17ee4](https://github.com/prefapp/daggerverse/commit/ef17ee4795dc8ff0d3308eb22d5f24092df1fc47))
* integrate opa validation in tfworkspaces hydrator ([#137](https://github.com/prefapp/daggerverse/issues/137)) ([85e3eca](https://github.com/prefapp/daggerverse/commit/85e3eca690cce4f37d61351d0bd0a8b5fba3f1d2))
* opa module show container log and fix summary table ([34a2681](https://github.com/prefapp/daggerverse/commit/34a2681edf4385f96148e6394d208be57276ea55))
* support summary file on image update ([#143](https://github.com/prefapp/daggerverse/issues/143)) ([5fb8231](https://github.com/prefapp/daggerverse/commit/5fb8231f8b350ccedab9a8a4f321e761f5457f3d))

## [2.2.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v2.1.1...hydrate-orchestrator-v2.2.0) (2025-02-20)


### Features

* jsonpatch for image keys ([#131](https://github.com/prefapp/daggerverse/issues/131)) ([7ade374](https://github.com/prefapp/daggerverse/commit/7ade3749b1cc6aa7a818086d2dc80918daccfb03))


### Bug Fixes

* update pending branches ([#133](https://github.com/prefapp/daggerverse/issues/133)) ([1e58dd7](https://github.com/prefapp/daggerverse/commit/1e58dd7dfe09338503da70cb19eab19ce7e050d5))

## [2.1.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v2.1.0...hydrate-orchestrator-v2.1.1) (2025-02-13)


### Bug Fixes

* check remote branch exists ([#128](https://github.com/prefapp/daggerverse/issues/128)) ([6e14059](https://github.com/prefapp/daggerverse/commit/6e14059097344667ec928ea557a7d9680f08cdac))

## [2.1.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v2.0.1...hydrate-orchestrator-v2.1.0) (2025-02-12)


### Features

* update prs automatically ([#121](https://github.com/prefapp/daggerverse/issues/121)) ([754d587](https://github.com/prefapp/daggerverse/commit/754d5875dbdf3f96949b946d3f1371edd19c4c06))

## [2.0.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v2.0.0...hydrate-orchestrator-v2.0.1) (2025-02-12)


### Bug Fixes

* split-dirs ([#124](https://github.com/prefapp/daggerverse/issues/124)) ([a397adf](https://github.com/prefapp/daggerverse/commit/a397adf63486aa1ee144856de7a1cb7387e3f3c2))

## [2.0.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v1.5.1...hydrate-orchestrator-v2.0.0) (2025-02-10)


### ⚠ BREAKING CHANGES

* Removed app parameter from hydrate-orchestrator
* Merge pull request #113 from prefapp/fix/remove-app-parameter-from-orchestrator

### Features

* Merge pull request [#113](https://github.com/prefapp/daggerverse/issues/113) from prefapp/fix/remove-app-parameter-from-orchestrator ([5cf8816](https://github.com/prefapp/daggerverse/commit/5cf8816b651c5cd7e345cb0ab29640ce7fdc041d))


### Bug Fixes

* add color to labels ([#110](https://github.com/prefapp/daggerverse/issues/110)) ([bf3b262](https://github.com/prefapp/daggerverse/commit/bf3b262c38c0ea2360ae8ee5556493b329e7deb2))
* automerge [hydrate-orchestrator] ([#114](https://github.com/prefapp/daggerverse/issues/114)) ([3f653f5](https://github.com/prefapp/daggerverse/commit/3f653f55bf21e41692f3de59e536f7d1536f3b0a))
* images matrix ([#115](https://github.com/prefapp/daggerverse/issues/115)) ([1f15ed1](https://github.com/prefapp/daggerverse/commit/1f15ed1108bfe8e84dfd2363517088af733bf109))
* Inferred app name from state repo param ([ad246a9](https://github.com/prefapp/daggerverse/commit/ad246a9b78c4a0ad24c30d82fb7ec86fd17c35f0))
* Removed app parameter from hydrate-orchestrator ([5cf8816](https://github.com/prefapp/daggerverse/commit/5cf8816b651c5cd7e345cb0ab29640ce7fdc041d))
* Removed app parameter from hydrate-orchestrator ([5965504](https://github.com/prefapp/daggerverse/commit/5965504279be7ca3edd3642962cc095d75c07e22))
* Removed useless parameter as repo is the state repo ([da738ae](https://github.com/prefapp/daggerverse/commit/da738aed5c4d43a3065ef35d5915c0f71f060044))

## [1.5.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v1.5.0...hydrate-orchestrator-v1.5.1) (2025-02-03)


### Bug Fixes

* add info about dotFirestartr parameter ([#97](https://github.com/prefapp/daggerverse/issues/97)) ([44f0f32](https://github.com/prefapp/daggerverse/commit/44f0f32da1e13a12153f7c5ef92497b99099ec19))

## [1.5.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v1.4.1...hydrate-orchestrator-v1.5.0) (2025-02-03)


### Features

* set fixed version gh cli ([#103](https://github.com/prefapp/daggerverse/issues/103)) ([ed7a364](https://github.com/prefapp/daggerverse/commit/ed7a3645d6aa7e97c57952a10aa52d787b77782d))

## [1.4.1](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v1.4.0...hydrate-orchestrator-v1.4.1) (2025-01-31)


### Bug Fixes

* add gh pr create subcommand ([22cc968](https://github.com/prefapp/daggerverse/commit/22cc9682cc007dad972f9c5e1be374bf7c0ece1a))
* Bug with cmd args handling in pr creation ([30763f0](https://github.com/prefapp/daggerverse/commit/30763f0142320cf24262446751dad04fe7843ec2))
* mount repo dir when using gh pr ([2beedcb](https://github.com/prefapp/daggerverse/commit/2beedcb6bcec353eea63592f95fcdd9721b98817))
* update hydrate dependency ([145887c](https://github.com/prefapp/daggerverse/commit/145887c63ac0e559a9a9e400eab4b08ff4f7ccf8))

## [1.4.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v1.3.0...hydrate-orchestrator-v1.4.0) (2025-01-29)


### Features

* update hydrate-kubernetes ([#99](https://github.com/prefapp/daggerverse/issues/99)) ([ce078c7](https://github.com/prefapp/daggerverse/commit/ce078c7bf250585c3c7593680fd4c41867536e6a))

## [1.3.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v1.2.0...hydrate-orchestrator-v1.3.0) (2025-01-24)


### Features

* support firestartr configs, generate  `respositories.yaml` and  `environments.yaml` in runtime ([#96](https://github.com/prefapp/daggerverse/issues/96)) ([79d9cd9](https://github.com/prefapp/daggerverse/commit/79d9cd96cb37637f23751a87aa3c06802f1ad94b))
* support multiple helm credentials with `~/.config/helm/registry/config.json` ([#90](https://github.com/prefapp/daggerverse/issues/90)) ([07733a2](https://github.com/prefapp/daggerverse/commit/07733a2db842a5e79b1c6680db691d22dcde28d2))
* support sys services ([#92](https://github.com/prefapp/daggerverse/issues/92)) ([858c21d](https://github.com/prefapp/daggerverse/commit/858c21d7114ecca78fd0a017daa5df2ed6fe3992))

## [1.2.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v1.1.0...hydrate-orchestrator-v1.2.0) (2025-01-22)


### Features

* [state-repo] Deploy under demand ([#85](https://github.com/prefapp/daggerverse/issues/85)) ([e28b555](https://github.com/prefapp/daggerverse/commit/e28b555dd4da84d0c2335b527284c18c7b480eca))
* fix version on commit ([93153dd](https://github.com/prefapp/daggerverse/commit/93153ddfe255eaa1243e6e094794fc208375a676))


### Bug Fixes

* Clean old files when commiting changes ([#76](https://github.com/prefapp/daggerverse/issues/76)) ([4ee13f2](https://github.com/prefapp/daggerverse/commit/4ee13f2d9288184a3bf1654f7eeece2b92f0eb15))
* commit message ([d71aa27](https://github.com/prefapp/daggerverse/commit/d71aa27c1c06b1d1c09e76615d307cd192295830))
* Panic when an error is found ([#84](https://github.com/prefapp/daggerverse/issues/84)) ([3f95a40](https://github.com/prefapp/daggerverse/commit/3f95a4098da505c35fc814d4ae662ab32d20bf0e))

## [1.1.0](https://github.com/prefapp/daggerverse/compare/hydrate-orchestrator-v1.0.0...hydrate-orchestrator-v1.1.0) (2024-12-20)


### Features

* Add new helmfile render [#49](https://github.com/prefapp/daggerverse/issues/49) ([168f243](https://github.com/prefapp/daggerverse/commit/168f2438435c4d8793c2b270583d14630ea7b3e9))


### Bug Fixes

* Fix render interface ([#68](https://github.com/prefapp/daggerverse/issues/68)) ([0c05cee](https://github.com/prefapp/daggerverse/commit/0c05ceecaf2a3e5ec96bbf1ac41fb3c95acfab1a))
* Ignore environments and repositories files ([#72](https://github.com/prefapp/daggerverse/issues/72)) ([6937821](https://github.com/prefapp/daggerverse/commit/6937821f13fae17de7ab28162e2e3162682328fe))
