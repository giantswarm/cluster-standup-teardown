# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `standup`: add `--cluster-type` flag to choose the cluster builder independently of the management cluster context. `--provider` is now optional and defaults to the provider of the cluster type.
- `standup`: add `--description` flag to set a custom cluster description.

## [6.2.0] - 2026-12-09

### Added

- Export and scrape Hubble flow metrics for drops and policy verdicts on test clusters, to show which workloads network policies deny.

## [6.1.5] - 2026-11-17

### Changed

- Go: Update dependencies.

### Removed

- CAPA: Remove unused Karpenter builder.

## [6.1.4] - 2026-11-02

### Changed

- Go: Update dependencies.
- Standup: Wait for HelmReleases instead of Apps.

## [6.1.3] - 2026-10-25

### Changed

- Go: Update dependencies.

## [6.1.2] - 2026-10-20

### Changed

- Go: Update dependencies.

## [6.1.1] - 2026-10-15

### Fixed

- Remove the unsupported `instanceWarmup` node pool setting from the EKS cluster values again. It was accidentally reintroduced in v6.1.0.

## [6.1.0] - 2026-10-13

### Changed

- Cluster Builder: Rework instance sizing.

## [6.0.11] - 2026-10-12

### Changed

- Increase the base number of nodes for managed clusters (AKS and EKS), to match the other providers.
- Go: Update dependencies.

## [6.0.10] - 2026-10-01

### Changed

- CAPZ: Use `minSize`/`maxSize` instead of `replicas` for node pools to enable autoscaling.
- Go: Update dependencies.

## [6.0.9] - 2026-09-30

### Fixed

- Remove the unsupported `instanceWarmup` node pool setting from the EKS cluster values. It never had an effect on EKS and fails the stricter `cluster-eks` values schema.

## [6.0.8] - 2026-09-24

### Changed

- Go: Update dependencies.
- Update the AKS default cluster values to only include a System node pool. This aligns it with the default chart values.

## [6.0.7] - 2026-09-02

### Changed

- Go: Update dependencies.

## [6.0.6] - 2026-09-02

### Changed

- Go: Update dependencies.

## [6.0.5] - 2026-08-22

### Changed

- Go: Update dependencies.

## [6.0.4] - 2026-08-21

### Changed

- Go: Update dependencies.
- Cloud Director: Configure E2E tests to pull images through MC again.

## [6.0.3] - 2026-08-03

### Changed

- Cloud Director: Configure E2E tests to pull images through a local Zot instance.

## [6.0.2] - 2026-07-26

### Added

- Add cluster creation on AKS (CAPZ managed control plane), available via the `aks` KubeContext.

### Changed

- Docker: Cross-compile binaries.
- Go: Update dependencies.

## [6.0.1] - 2026-05-08

### Changed

- Go: Update dependencies.

## [6.0.0] - 2026-05-05

### Changed

- Go: Update `clustertest` to v5.0.0.

## [5.2.0] - 2026-05-04

### Changed

- Go: Update dependencies.

## [5.1.0] - 2026-04-14

### Added

- Add cluster creation on Proxmox.

## [5.0.1] - 2026-03-26

### Changed

- Bump `clustertest` to v4.0.1 (catalog suffix parsing, releases/sdk v0.12.0 for `dependsOn` preservation).

## [5.0.0] - 2026-03-18

### Changed

- Bump `clustertest` from v3 to v4.0.0 (CAPI v1beta1 to v1beta2 migration).
- Bump `sigs.k8s.io/cluster-api` from v1.10.8 to v1.12.3.

## [4.1.2] - 2026-02-25

### Fixed

- Fix `ApplyAppOverridesFromEnv` prematurely resolving the cluster app version and catalog. The `WithAppOverride` call triggers `IsDefaultApp` → `GetRelease` → `ClusterApp.Build()`, which has a side effect of setting the catalog to `cluster-test` when the version has a SHA suffix. This persisted through later `WithAppVersions("latest")` calls (e.g. in upgrade tests), causing Helm to look for stable chart versions in the test catalog.

## [4.1.1] - 2026-02-17

### Changed

- Go: Update dependencies.
- Go: Update `clustertest` to v3.1.3.

## [4.1.0] - 2026-02-04

### Added

- Support overriding Release CR app versions and catalogs via `E2E_OVERRIDE_VERSIONS` environment variable. Previously, this env var only worked for the cluster app (e.g., `cluster-aws`). Now it also applies overrides for bundled apps in the Release CR (e.g., `karpenter`, `aws-ebs-csi-driver`). Example: `E2E_OVERRIDE_VERSIONS="cluster-aws=7.2.5,aws-ebs-csi-driver=4.1.0:default,karpenter=2.0.0:giantswarm"`.

## [4.0.0] - 2026-01-08

### Changed

- **BREAKING**: Removed `defaultAppsValuesOverrides` parameter from `ClusterBuilder.NewClusterApp()` interface.
- **BREAKING**: Updated calls to `WithAppVersions()`, `WithAppValues()`, `WithAppValuesFile()` to use new signatures without default-apps parameters.
- Removed CLI flags `--default-apps-values` and `--default-apps-version` from standup command.
- Removed all embedded `default-apps_values.yaml` files (no longer needed with unified cluster apps).
- All providers now use unified cluster apps that deploy default apps directly.
- Update `clustertest` to v3.1.0.

### Removed

- Deleted unused default-apps values files from all provider directories.

## [3.0.0] - 2026-01-08

### Changed

- Go: Update dependencies.
- Bump `clustertest` to v3.0.0.

## [2.3.4] - 2025-12-16

### Changed

- CAPV: Decrease disk size to 30 GiB. ([#336](https://github.com/giantswarm/cluster-standup-teardown/pull/336))

## [2.3.3] - 2025-12-15

### Changed

- Go: Update dependencies.

## [2.3.2] - 2025-12-01

### Removed

- CAPV/CAPVCD: remove references to container registry secret.

## [2.3.1] - 2025-11-27

### Changed

- Go: Update dependencies.

## [2.3.0] - 2025-11-25

### Changed

- Bump `clustertest` to v2.2.0.

## [2.2.2] - 2025-10-22

### Fixed

- Set the region of the CAPA private cluster to be the same as the MC where the private test runs. The MC and the WC are connected using a Transit Gateway, and both need to be on the same region.

## [2.2.1] - 2025-10-22

### Changed

- Go: Update dependencies.

## [2.2.0] - 2025-10-22

### Changed

- Use `eu-north-1` region for CAPA tests to make use of our AWS reserved instances and save money.

## [2.1.0] - 2025-10-21

### Changed

- When using `karpenter`, set disk sizes for the different node pool volumes to reduce costs.

## [2.0.3] - 2025-10-10

### Changed

- Use aliyun container registry configuration for China clusters.

## [2.0.2] - 2025-10-09

### Changed

- Go: Update dependencies.

## [2.0.1] - 2025-10-09

### Changed

- Go: Update dependencies.

## [2.0.0] - 2025-10-08

### Changed

- Use api version `v2` when querying Helm custom resources.

## [1.36.0] - 2025-09-10

### Changed

- Don't rely on workers having labels. Instead, filter by nodes not having the control plane label.

## [1.35.3] - 2025-08-28

### Changed

- Go: Update dependencies.

## [1.35.2] - 2025-08-23

### Changed

- Go: Upgrade `clustertest` to v1.39.2, downgrade Cluster API to v1.10.5.

## [1.35.1] - 2025-08-22

### Changed

- Go: Update dependencies.

## [1.35.0] - 2025-08-13

### Changed

- Increase CAPVCD nodes disk size to work with 1.31.
- Go: Update dependencies.

## [1.34.2] - 2025-08-06

### Changed

- Go: Update dependencies.

## [1.34.1] - 2025-07-30

### Changed

- Go: Update dependencies.

## [1.34.0] - 2025-07-30

### Changed

- Go: Update dependencies.

## [1.33.3] - 2025-07-09

### Changed

- Fix private cluster baseDomain

## [1.33.2] - 2025-07-09

### Changed

- Fix private cluster baseDomain

## [1.33.1] - 2025-07-09

### Changed

- Adjust CAPA private cluster tests to suit `garm` setup

## [1.33.0] - 2025-06-26

### Changed

- Decrease `instanceWarmup` to 3 minutes for CAPA worker nodes to speed up upgrade test case

## [1.32.0] - 2025-06-24

### Added

- Add new cluster builder for karpenter clusters.

## [1.31.1] - 2025-06-09

### Fixed

- Fix linting issues.
- Strip Teleport prefix from MC name in log output

## [1.31.0] - 2025-02-20

### Changed

- Updated to `clustertest` v1.33.0 which now handles the `E2E_KEEP_WC` env var in the framework.

## [1.30.0] - 2025-01-27

### Changed

- Bring back lower heartbeat timeout to allow NTH to terminate instances more quickly.

## [1.29.0] - 2025-01-21

### Changed

- Increase timeout for cluster creation to 25 minutes.

## [1.28.0] - 2025-01-21

### Changed

- Stop using spot instances for CAPA WCs

## [1.27.4] - 2024-12-11

### Changed

- CAPA: use lower heartbeat timeout to allow spot instances to terminate more quickly

## [1.27.3] - 2024-11-13

### Changed

- Update CAPV values to deploy on new Neoedge provider

## [1.27.2] - 2024-11-07

## Fixed

- Updated `clustertest` to fix release name when having provider with a hyphen.

## [1.27.1] - 2024-11-07

## Fixed

- Updated `clustertest` to fix Cloud Director.

## [1.27.0] - 2024-11-07

## Changed

- Updated `clustertest` to include latest supported Release providers

## [1.26.1] - 2024-10-31

### Changed

- Drop deprecated values from `cluster-vsphere` tests

## [1.26.0] - 2024-10-21

### Changed

- Updated `clustertest` to support `cluster-cloud-director` as a unified app

## [1.25.8] - 2024-10-15

### Fixed

- Updated `clustertest` to include latest supported Release providers

## [1.25.7] - 2024-10-11

- Update CAPVCD values for provider version v0.61.0

## [1.25.6] - 2024-10-08

### Changed

- Change number of reserved IPs for LB in vSphere pool to 1.

## [1.25.5] - 2024-10-08

### Fixed

- Update `clustertest` with Provider fix when loading existing workload cluster

## [1.25.4] - 2024-10-08

### Changed

- Update CAPVCD values with proxy vars

## [1.25.3] - 2024-09-25

### Changed

- Update CAPVCD values with `name` value

## [1.25.2] - 2024-09-24

### Changed

- Update capvcd values to not include node classes.

## [1.25.1] - 2024-09-19

### Fixed

- Update `clustertest` with GitHub latest release fix

## [1.25.0] - 2024-09-16

### Changed

- Updated Go version to v1.23.1

## [1.24.0] - 2024-09-06

### Changed

- Upgraded `clustertest` to v1.23.0 and transient deps to latest

## [1.23.1] - 2024-09-02

### Fixed

- Updated clustertest with fix for version prefix on releases

## [1.23.0] - 2024-08-30

### Changed

- Generate base labels from `clustertest`

## [1.22.0] - 2024-08-27

### Added

- Updated `clustertest` with support for unified cluster-vsphere app.

## [1.21.0] - 2024-08-21

### Added

- Support for private CAPZ cluster

## [1.20.0] - 2024-08-19

### Changed

- Updated `clustertest` to v1.19.0 to make use of Teleport kubeconfig if available

## [1.19.0] - 2024-08-15

### Fixed

- Replace `containerdVolumeSizeGB` and `kubeletVolumeSizeGB` with `libVolumeSizeGB`.

### Changed

- Updated all modules to latest (including support for Kubernetes v1.31)

## [1.18.1] - 2024-08-08

### Fixed

- Upgraded `clustertest` to include fix for correctly handling Releases version prefixes.

## [1.18.0] - 2024-08-06

### Changed

- Updated `clustertest` to latest v1.17.0

## [1.17.2] - 2024-07-26

### Fixed

- Bump clustertest with latest releases SDK to correctly get latest release

## [1.17.1] - 2024-07-23

### Fixed

- Bump releases SDK to actually handle Azure

## [1.17.0] - 2024-07-23

### Changed

- Bumped clustertest to 0.16.0 with Releases support for CAPZ

## [1.16.0] - 2024-07-22

### Added

- Added a new `--wait-for-apps-ready` flag to the standup CLI that will wait until all default apps are installed

## [1.15.0] - 2024-07-22

### Changed

- Update CAPV values with `name` value

## [1.14.0] - 2024-07-11

### Added

- Added support for specifying the Release version when using the `standup` CLI

## [1.13.0] - 2024-07-09

### Changed

- Updated `capv` cluster values following removal of nodeClasses.

## [1.12.1] - 2024-07-05

### Fixed

- Use `ShouldSkipUpgrade()` to check if upgrade is valid or not

## [1.12.0] - 2024-07-04

### Fixed

- Use `E2E_WC_KEEP` from `clustertest` and added a small note when using `E2E_WC_NAME` but not `E2E_WC_KEEP`.

## [1.11.0] - 2024-07-02

### Changed

- Updated clustertest to v1.10.0 and changed the `IsUpgrade` support in Standup to handle setting the Release version used by the cluster before upgrade.

## [1.10.0] - 2024-06-25

### Changed

- Updated all depenedncies to latest version

## [1.9.0] - 2024-06-24

### Changed

- Updated all depenedncies to latest version

## [1.8.0] - 2024-06-20

### Changed

- Added `scaleDownUnneededTime` of 15m to `cluster-autoscaler` config for CAPA clusters to help avoid scale-down occurring during our scaling tests.
- Updated `clustertest` to latest with additional logging

## [1.7.1] - 2024-06-13

### Fixed

- Upgraded `clustertest` to latest v1.1.0

## [1.7.0] - 2024-06-12

### Added

- Add CAPA China cluster builder.

## [1.6.0] - 2024-06-10

### Changed

- Update `clustertest` to v1.0.0 to support Releases with cluster Apps

## [1.5.0] - 2024-06-07

### Changed

- Update `cluster-cloud-director` values for refactored chart.

## [1.4.0] - 2024-05-20

### Added

- If relevant env vars are found populate the Cluster values with labels containing the Tekton run names

### Changed

- Added a `values.BuildBaseValues` function to handle generic cluster values that are specific to test environments and apply over all providers. The prometheus volume size label has been moved into this function.

## [1.3.0] - 2024-05-16

### Changed

- Update `cluster-vsphere` values for refactored chart.

## [1.2.0] - 2024-05-14

### Changed

- Reduce prom volume size in test clusters

### Added

- Added support for the `E2E_WC_KEEP` environment variable that prevent cluster deletion during the teardown phase
- Add support for unified cluster-aws app.

## [1.1.0] - 2024-05-12

### Changed

- Update clustertest to v0.20.0

## [1.0.3] - 2024-05-07

### Added

- Added fields to ClusterBuilder structs to allow consumers to use custom kubeconfig contexts.

## [1.0.2] - 2024-04-29

### Added

- Each ClusterBuilder now includes a function to say what KubeContext it expects / supports
- Added a function to get a ClusterBuilder based on a given KubeContext

## [1.0.1] - 2024-04-26

### Changed

- Implemented value file merging / overlaying. Values provided to the clusterbuilder will be merged ontop of the default ones included in this module.
- `clusterbuilder` updated to take in a slice of values overrides that are layered ontop of the default values
- Updated `LoadOrBuildCluster` and `standup` to work with the `clusterbuilder` refactoring.

## [1.0.0] - 2024-04-26

### Added

- ClusterBuilder for CAPA, CAPV, CAPVCD, CAPZ and EKS along with default values for each
- standup and teardown modules for use in other projects
- `standup` and `teardown` CLIs
- Dockerfile containing the two CLIs

[Unreleased]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.2.0...HEAD
[6.2.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.1.5...v6.2.0
[6.1.5]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.1.4...v6.1.5
[6.1.4]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.1.3...v6.1.4
[6.1.3]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.1.2...v6.1.3
[6.1.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.1.1...v6.1.2
[6.1.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.1.0...v6.1.1
[6.1.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.11...v6.1.0
[6.0.11]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.10...v6.0.11
[6.0.10]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.9...v6.0.10
[6.0.9]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.8...v6.0.9
[6.0.8]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.7...v6.0.8
[6.0.7]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.6...v6.0.7
[6.0.6]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.5...v6.0.6
[6.0.5]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.4...v6.0.5
[6.0.4]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.3...v6.0.4
[6.0.3]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.2...v6.0.3
[6.0.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.1...v6.0.2
[6.0.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v6.0.0...v6.0.1
[6.0.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v5.2.0...v6.0.0
[5.2.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v5.1.0...v5.2.0
[5.1.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v5.0.1...v5.1.0
[5.0.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v5.0.0...v5.0.1
[5.0.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v4.1.2...v5.0.0
[4.1.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v4.1.1...v4.1.2
[4.1.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v4.1.0...v4.1.1
[4.1.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v4.0.0...v4.1.0
[4.0.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v3.0.0...v4.0.0
[3.0.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.3.4...v3.0.0
[2.3.4]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.3.3...v2.3.4
[2.3.3]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.3.2...v2.3.3
[2.3.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.3.1...v2.3.2
[2.3.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.3.0...v2.3.1
[2.3.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.2.2...v2.3.0
[2.2.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.2.1...v2.2.2
[2.2.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.2.0...v2.2.1
[2.2.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.1.0...v2.2.0
[2.1.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.0.3...v2.1.0
[2.0.3]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.0.2...v2.0.3
[2.0.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.0.1...v2.0.2
[2.0.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v2.0.0...v2.0.1
[2.0.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.36.0...v2.0.0
[1.36.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.35.3...v1.36.0
[1.35.3]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.35.2...v1.35.3
[1.35.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.35.1...v1.35.2
[1.35.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.35.0...v1.35.1
[1.35.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.34.2...v1.35.0
[1.34.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.34.1...v1.34.2
[1.34.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.34.0...v1.34.1
[1.34.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.33.3...v1.34.0
[1.33.3]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.33.2...v1.33.3
[1.33.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.33.1...v1.33.2
[1.33.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.33.0...v1.33.1
[1.33.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.32.0...v1.33.0
[1.32.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.31.1...v1.32.0
[1.31.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.31.0...v1.31.1
[1.31.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.30.0...v1.31.0
[1.30.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.29.0...v1.30.0
[1.29.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.28.0...v1.29.0
[1.28.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.27.4...v1.28.0
[1.27.4]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.27.3...v1.27.4
[1.27.3]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.27.2...v1.27.3
[1.27.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.27.1...v1.27.2
[1.27.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.27.0...v1.27.1
[1.27.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.26.1...v1.27.0
[1.26.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.26.0...v1.26.1
[1.26.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.25.8...v1.26.0
[1.25.8]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.25.7...v1.25.8
[1.25.7]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.25.6...v1.25.7
[1.25.6]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.25.5...v1.25.6
[1.25.5]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.25.4...v1.25.5
[1.25.4]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.25.3...v1.25.4
[1.25.3]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.25.2...v1.25.3
[1.25.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.25.1...v1.25.2
[1.25.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.25.0...v1.25.1
[1.25.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.24.0...v1.25.0
[1.24.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.23.1...v1.24.0
[1.23.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.23.0...v1.23.1
[1.23.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.22.0...v1.23.0
[1.22.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.21.0...v1.22.0
[1.21.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.20.0...v1.21.0
[1.20.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.19.0...v1.20.0
[1.19.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.18.1...v1.19.0
[1.18.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.18.0...v1.18.1
[1.18.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.17.2...v1.18.0
[1.17.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.17.1...v1.17.2
[1.17.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.17.0...v1.17.1
[1.17.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.16.0...v1.17.0
[1.16.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.15.0...v1.16.0
[1.15.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.14.0...v1.15.0
[1.14.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.13.0...v1.14.0
[1.13.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.12.1...v1.13.0
[1.12.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.12.0...v1.12.1
[1.12.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.11.0...v1.12.0
[1.11.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.10.0...v1.11.0
[1.10.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.9.0...v1.10.0
[1.9.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.8.0...v1.9.0
[1.8.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.7.1...v1.8.0
[1.7.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.7.0...v1.7.1
[1.7.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.4.0...v1.5.0
[1.4.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.0.3...v1.1.0
[1.0.3]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/giantswarm/cluster-standup-teardown/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/giantswarm/cluster-standup-teardown/releases/tag/v1.0.0
