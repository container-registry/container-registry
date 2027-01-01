# Changelog

## [2.2.4](https://github.com/container-registry/container-registry/compare/chart-v2.2.3...chart-v2.2.4) (2027-01-01)


### Bug Fixes

* **chart:** Keep The Registry htpasswd Line On Helm Upgrade (backport [#1913](https://github.com/container-registry/container-registry/issues/1913)) ([#1927](https://github.com/container-registry/container-registry/issues/1927)) ([8cd125c](https://github.com/container-registry/container-registry/commit/8cd125cee0414691ad7453ea1db1e343036e5acc))
* Permit Package Registry Types For Proxy Cache By Default (backport [#1930](https://github.com/container-registry/container-registry/issues/1930)) ([#1932](https://github.com/container-registry/container-registry/issues/1932)) ([e892078](https://github.com/container-registry/container-registry/commit/e8920781d8b25b6c6c2b77d37f2a836d35e75036))


### Harbor Releases

* **chart:** Restore Comment Spacing In Chart.yaml ([#1896](https://github.com/container-registry/container-registry/issues/1896)) ([beed244](https://github.com/container-registry/container-registry/commit/beed244a4370df0aede1db37bb3633155297995d))
* release 2.16.3 ([#1906](https://github.com/container-registry/container-registry/issues/1906)) ([639adb5](https://github.com/container-registry/container-registry/commit/639adb56ca7fbc7088b6e9076249b003dd4dea18))
* release harbor chart 2.2.4 ([#1898](https://github.com/container-registry/container-registry/issues/1898)) ([e660e55](https://github.com/container-registry/container-registry/commit/e660e552bd83bd27966106473db7449d17829fc9))
* Reset Release Metadata After Deleted 2.16.3 Release ([3da7630](https://github.com/container-registry/container-registry/commit/3da7630e41d51b017d67d357afe3708a62a9a0c0))

## [2.2.3](https://github.com/container-registry/container-registry/compare/chart-v2.2.2...chart-v2.2.3) (2026-12-24)


### Features

* **chart:** Add Harbor Security Hub Grafana Dashboards (backport [#1483](https://github.com/container-registry/container-registry/issues/1483)) ([#1823](https://github.com/container-registry/container-registry/issues/1823)) ([e866ef1](https://github.com/container-registry/container-registry/commit/e866ef1fbe045f03855b0d6fef76b812c1a6d27a))
* **chart:** Add Opt-In harbor-scanner-trivy Subchart Mode For The Trivy Adapter (backport [#1565](https://github.com/container-registry/container-registry/issues/1565)) ([#1824](https://github.com/container-registry/container-registry/issues/1824)) ([e6d26c9](https://github.com/container-registry/container-registry/commit/e6d26c9f603420ee0e71fd254cb03822c2edb96e))


### Bug Fixes

* **chart:** Give Core One Hour For Database Migrations At Startup (backport [#1845](https://github.com/container-registry/container-registry/issues/1845)) ([#1846](https://github.com/container-registry/container-registry/issues/1846)) ([86190ee](https://github.com/container-registry/container-registry/commit/86190ee8968f9f2fe72ae8dd605c1202c2582dfa))
* **chart:** Keep The Trivy Claim Template Labels On Upgrade (backport [#1843](https://github.com/container-registry/container-registry/issues/1843)) ([#1844](https://github.com/container-registry/container-registry/issues/1844)) ([85fa897](https://github.com/container-registry/container-registry/commit/85fa897f2b2a1a019e971653ade8ae4f1da6dcff))
* **chart:** Keep Trivy And Persistence When Migrating 2.x Values (backport [#1841](https://github.com/container-registry/container-registry/issues/1841)) ([#1842](https://github.com/container-registry/container-registry/issues/1842)) ([1424e0a](https://github.com/container-registry/container-registry/commit/1424e0a01e2995ca9a5054aaa3105023728b4cca))
* **chart:** Limit Core Startup To Five Minutes (backport [#1847](https://github.com/container-registry/container-registry/issues/1847)) ([#1848](https://github.com/container-registry/container-registry/issues/1848)) ([7349ff2](https://github.com/container-registry/container-registry/commit/7349ff239d0fd310808c4fd0ace047affabd47d0))
* Move Valkey Values To The 1.x Chart Layout (backport [#1652](https://github.com/container-registry/container-registry/issues/1652)) ([#1825](https://github.com/container-registry/container-registry/issues/1825)) ([65619a3](https://github.com/container-registry/container-registry/commit/65619a354853b4369424dee4f9e6c2fa583629fc))
* **network:** Remove HARBOR_ALLOW_PRIVATE_NETWORK_ACCESS (backport [#1537](https://github.com/container-registry/container-registry/issues/1537)) ([#1822](https://github.com/container-registry/container-registry/issues/1822)) ([a6d2889](https://github.com/container-registry/container-registry/commit/a6d288915a95340418e9fd60884ae218649967e5))


### Documentation

* **chart:** Add The Database Pod Wait And The 2.15 Rollback Limit (backport [#1839](https://github.com/container-registry/container-registry/issues/1839)) ([#1840](https://github.com/container-registry/container-registry/issues/1840)) ([764de6e](https://github.com/container-registry/container-registry/commit/764de6ec7839a637340591ca9174b5e2dcd6bd39))
* **chart:** Clarify The Valkey Save Command With A Password (backport [#1880](https://github.com/container-registry/container-registry/issues/1880)) ([#1881](https://github.com/container-registry/container-registry/issues/1881)) ([a682fa7](https://github.com/container-registry/container-registry/commit/a682fa71f685068bcb30d337c84f41824e1147a5))
* **chart:** Describe The Upgrade From Chart 2.2.2 Or Older (backport [#1858](https://github.com/container-registry/container-registry/issues/1858)) ([#1859](https://github.com/container-registry/container-registry/issues/1859)) ([940947d](https://github.com/container-registry/container-registry/commit/940947d7982de02eb331d2889864ee738e63d9ea))
* **chart:** Explain The Valkey Update Strategy With Persistence (backport [#1852](https://github.com/container-registry/container-registry/issues/1852)) ([#1857](https://github.com/container-registry/container-registry/issues/1857)) ([75ee1a1](https://github.com/container-registry/container-registry/commit/75ee1a1ed86fc8b64833857e00d3cf23145b55db))
* **chart:** Tell How To Keep The Valkey Data On An Upgrade (backport [#1877](https://github.com/container-registry/container-registry/issues/1877)) ([#1878](https://github.com/container-registry/container-registry/issues/1878)) ([b79686f](https://github.com/container-registry/container-registry/commit/b79686f71026d712631c293bd372ce35f5eddda9))


### Harbor Releases

* **chart:** Restore Comment Spacing In Chart.yaml ([#1813](https://github.com/container-registry/container-registry/issues/1813)) ([da6d9ee](https://github.com/container-registry/container-registry/commit/da6d9eec50de283b004843aeab45109b260a5639))
* release 2.16.2 ([#1718](https://github.com/container-registry/container-registry/issues/1718)) ([7ad01f1](https://github.com/container-registry/container-registry/commit/7ad01f12c0132c6d30b23eb7f891c3bbe11ab3b1))

## [2.2.2](https://github.com/container-registry/container-registry/compare/chart-v2.2.1...chart-v2.2.2) (2026-12-04)


### Bug Fixes

* Answer The Tab Icon Paths Through The API (backport [#1658](https://github.com/container-registry/container-registry/issues/1658)) ([#1659](https://github.com/container-registry/container-registry/issues/1659)) ([1c88e39](https://github.com/container-registry/container-registry/commit/1c88e393fa3fdb2b294522052bf598096116a4aa))
* **chart:** Mount The Extra CA Bundle With The Valkey Subchart (backport [#1666](https://github.com/container-registry/container-registry/issues/1666)) ([#1681](https://github.com/container-registry/container-registry/issues/1681)) ([23beb31](https://github.com/container-registry/container-registry/commit/23beb316383ad6754c3959842ae7a92f8f15d087))
* **chart:** Update The Postgres Subchart To 0.22.1 (release-2.16) ([#1649](https://github.com/container-registry/container-registry/issues/1649)) ([640d9fe](https://github.com/container-registry/container-registry/commit/640d9fe8bfa08166e670fbd2a27b66eb9a4990e4))
* Keep Go Default CA Directories In SSL_CERT_DIR (backport [#1665](https://github.com/container-registry/container-registry/issues/1665)) ([#1680](https://github.com/container-registry/container-registry/issues/1680)) ([9c56edc](https://github.com/container-registry/container-registry/commit/9c56edcd65dcda902fd760003b7e0a62874318ff))
* Set The Go Memory Limit From The Container Memory Limit (backport [#1587](https://github.com/container-registry/container-registry/issues/1587)) ([#1605](https://github.com/container-registry/container-registry/issues/1605)) ([2f22c65](https://github.com/container-registry/container-registry/commit/2f22c658d7a4c302505cc824c7900b2246bf0434))
* Trust Mounted CA Certificates In Scratch Images (backport [#1626](https://github.com/container-registry/container-registry/issues/1626)) ([#1679](https://github.com/container-registry/container-registry/issues/1679)) ([e3a1a37](https://github.com/container-registry/container-registry/commit/e3a1a37908105d2ff8f9f3193820b0ed0ea89ef4))


### Documentation

* **chart:** Drop The Valkey Skip From The Extra CA Notes (backport [#1672](https://github.com/container-registry/container-registry/issues/1672)) ([#1682](https://github.com/container-registry/container-registry/issues/1682)) ([6daccf2](https://github.com/container-registry/container-registry/commit/6daccf2e93a32d08d4ade1c9c0ef1ef4b523737f))


### Harbor Releases

* release 2.16.1 ([#1497](https://github.com/container-registry/container-registry/issues/1497)) ([2e72cc1](https://github.com/container-registry/container-registry/commit/2e72cc114470692897dc64d7a285cd6c970b76a7))
* Rename Repository To container-registry/container-registry (release-2.16) ([#1624](https://github.com/container-registry/container-registry/issues/1624)) ([974fa42](https://github.com/container-registry/container-registry/commit/974fa42c59502b11add35581c7b34e493226a04b))

## [2.2.1](https://github.com/container-registry/8gcr/compare/chart-v2.2.0...chart-v2.2.1) (2026-11-21)


### Bug Fixes

* **chart:** Default Ingress proxy-body-size To 0 (backport [#1527](https://github.com/container-registry/8gcr/issues/1527)) ([#1528](https://github.com/container-registry/8gcr/issues/1528)) ([0743f1d](https://github.com/container-registry/8gcr/commit/0743f1d4600c940245ae54e550e49de12243875d))
* **chart:** Route /pkg/ To Core (backport [#1493](https://github.com/container-registry/8gcr/issues/1493)) ([#1496](https://github.com/container-registry/8gcr/issues/1496)) ([44f1e51](https://github.com/container-registry/8gcr/commit/44f1e51b060dbff2a3c41ff3205d3f45fd0fa146))
* Render Deployment Strategy Explicitly So Recreate Works Under Helm 4 (backport [#834](https://github.com/container-registry/8gcr/issues/834)) ([#1526](https://github.com/container-registry/8gcr/issues/1526)) ([619dff1](https://github.com/container-registry/8gcr/commit/619dff1fd8a93820d9cf7c5931c70748985ac410))


### Harbor Releases

* **chart:** keep chart package name harbor (release-2.16) ([#1539](https://github.com/container-registry/8gcr/issues/1539)) ([9b2084e](https://github.com/container-registry/8gcr/commit/9b2084e27fbc71a8323d5ab027f07ce6e299e2e9))
* **chart:** Name 8gcr A Harbor Distribution In Chart Description ([#1544](https://github.com/container-registry/8gcr/issues/1544)) ([155ac0f](https://github.com/container-registry/8gcr/commit/155ac0f5f3f3490288441ea9bb665f6936ff915a))
* Rename Repository To container-registry/8gcr ([ddc9fe9](https://github.com/container-registry/8gcr/commit/ddc9fe97ffcb0e8c8b40ad85d23fa5cebfbd8b70))

## [2.2.0](https://github.com/container-registry/harbor-next/compare/chart-v2.1.2...chart-v2.2.0) (2026-11-18)


### Features

* Add Default Project To System Settings ([#1405](https://github.com/container-registry/harbor-next/issues/1405)) ([a851d11](https://github.com/container-registry/harbor-next/commit/a851d113145cc85c8ee410910312f25f50fef8f1))
* Add Model Sync As Beta Feature ([#1478](https://github.com/container-registry/harbor-next/issues/1478)) ([32e1f88](https://github.com/container-registry/harbor-next/commit/32e1f88f155f18532b19339fb2c1b068727088a5))
* **chart:** Add Optional In-Cluster PostgreSQL Subchart ([#1404](https://github.com/container-registry/harbor-next/issues/1404)) ([f5d7d1d](https://github.com/container-registry/harbor-next/commit/f5d7d1d721ff5861c7f756ae264b71ab9b03fea5))
* **chart:** Add Webhook Egress Policy Levels And Allowlist ([#1185](https://github.com/container-registry/harbor-next/issues/1185)) ([ba299a8](https://github.com/container-registry/harbor-next/commit/ba299a85a625f5cdb6fa17e4ae87f564491dbc34))


### Bug Fixes

* **chart:** extraTemplateManifests silently drops every document after the first ([#687](https://github.com/container-registry/harbor-next/issues/687)) ([a20dcfc](https://github.com/container-registry/harbor-next/commit/a20dcfc56809d01b2cce4a4d890857a00ab3c23e))
* **chart:** include service port in harbor.core.url helper ([#790](https://github.com/container-registry/harbor-next/issues/790)) ([#847](https://github.com/container-registry/harbor-next/issues/847)) ([43221eb](https://github.com/container-registry/harbor-next/commit/43221eb1aa31be10a572826fd3510891dc2d8a9d))
* **chart:** Rebuild Indexes On PostgreSQL Collation Version Mismatch ([#1413](https://github.com/container-registry/harbor-next/issues/1413)) ([133d1ea](https://github.com/container-registry/harbor-next/commit/133d1eafcc65a10f9a2747ad0e403f65370caafc))
* **chart:** Stop --reuse-values Upgrades From 2.15 Charts ([#1482](https://github.com/container-registry/harbor-next/issues/1482)) ([9713de5](https://github.com/container-registry/harbor-next/commit/9713de5b8f66c58c2092c921ad5f35d589cb3666))
* Skip empty component Secrets when identity is fully externalized ([#835](https://github.com/container-registry/harbor-next/issues/835)) ([cdeadab](https://github.com/container-registry/harbor-next/commit/cdeadab735008bfda0dd792eb00fd6b25e2d2a32))


### Harbor Releases

* release 2.16.0 ([#268](https://github.com/container-registry/harbor-next/issues/268)) ([2862ead](https://github.com/container-registry/harbor-next/commit/2862ead965368458e1192268828f524262cf8122))


### Chart Changes

* Add Argo CD example with pinned-secret Application setup ([#836](https://github.com/container-registry/harbor-next/issues/836)) ([af4898b](https://github.com/container-registry/harbor-next/commit/af4898bd2640af33f0e28b00a8b1b5dc77e783b0))

## [2.1.1](https://github.com/container-registry/harbor-next/compare/chart-v2.1.0...chart-v2.1.1) (2026-10-27)


### Bug Fixes

* **chart:** Bump Chart appVersion To v2.15.14 ([#1336](https://github.com/container-registry/harbor-next/issues/1336)) ([2c3a3ff](https://github.com/container-registry/harbor-next/commit/2c3a3ff63317b1a9f1e01d1d39b2c648c244325a))
* **chart:** Raise Exporter Probe Timeouts To 5s ([#1288](https://github.com/container-registry/harbor-next/issues/1288)) ([af6e5c0](https://github.com/container-registry/harbor-next/commit/af6e5c0f6905f306a5b08302c2a41ba647db7f7f))

## [2.1.0](https://github.com/container-registry/harbor-next/compare/chart-v2.0.0...chart-v2.1.0) (2026-10-19)


### Features

* **chart:** Add Harbor Grafana dashboard with 8gcr pgx monitoring ([#849](https://github.com/container-registry/harbor-next/issues/849)) ([572676e](https://github.com/container-registry/harbor-next/commit/572676e17868d52e4663c0bb4624732253b2021a))
* **chart:** Bump appVersion To v2.15.10 ([#1184](https://github.com/container-registry/harbor-next/issues/1184)) ([da299f0](https://github.com/container-registry/harbor-next/commit/da299f0cc56aae0a2d9681246aad88cf7b11bbd2))
* **chart:** Bump chart appVersion to v2.15.13 ([#1272](https://github.com/container-registry/harbor-next/issues/1272)) ([9cf5a5a](https://github.com/container-registry/harbor-next/commit/9cf5a5aac1cbf89b25764c8392dc767b64807926))


### Bug Fixes

* Send Cache-Control no-store On API And Static JSON Responses ([#992](https://github.com/container-registry/harbor-next/issues/992)) ([6f90be5](https://github.com/container-registry/harbor-next/commit/6f90be58edaf93482e6f5591b77212c06ad93afa))
* Send Referrer-Policy And Permissions-Policy From Portal And Core ([#994](https://github.com/container-registry/harbor-next/issues/994)) ([f8f658c](https://github.com/container-registry/harbor-next/commit/f8f658ce8430293abbb18fa4b69d2dffe62f5e7d))
* Send X-Content-Type-Options nosniff From Portal And Core ([#990](https://github.com/container-registry/harbor-next/issues/990)) ([08858a4](https://github.com/container-registry/harbor-next/commit/08858a48865715f352d93de9655f11456c134ae3))
* Send X-Frame-Options And CSP frame-ancestors From Portal And Core ([#989](https://github.com/container-registry/harbor-next/issues/989)) ([bbeb449](https://github.com/container-registry/harbor-next/commit/bbeb4498766854b36c63dfc704e4d4f16f95cc38))
* **webhook:** Block Private-Network Targets And Stop Reflecting Response Bodies ([#1140](https://github.com/container-registry/harbor-next/issues/1140)) ([ff8c122](https://github.com/container-registry/harbor-next/commit/ff8c12202c3d2487cb587d524cb0c82559f52268))

## [2.0.0](https://github.com/container-registry/harbor-next/compare/chart-v1.0.0...chart-v2.0.0) (2026-09-08)


### Features

* **chart:** Add production-ready Helm chart ([#56](https://github.com/container-registry/harbor-next/issues/56)) ([2f19897](https://github.com/container-registry/harbor-next/commit/2f19897b0bec27af1cc896b3621cb95ff5c27a35))


### Bug Fixes

* Use canonical Apache license URL in authoritative.go header ([#722](https://github.com/container-registry/harbor-next/issues/722)) ([a088001](https://github.com/container-registry/harbor-next/commit/a0880018fd51e7c96fdcfa2565a5c86c63f2f203))


### Code Refactoring

* Complete YS review and update to ys-0.2.31 ([#672](https://github.com/container-registry/harbor-next/issues/672)) ([3061c18](https://github.com/container-registry/harbor-next/commit/3061c1869ab921531421ba86ebb6806a5498775f))


### Chart Changes

* Rename Helm chart from harbor-next to harbor ([#813](https://github.com/container-registry/harbor-next/issues/813)) ([a71877e](https://github.com/container-registry/harbor-next/commit/a71877e31a5bb7d55d057f1ae510c2198474573a))

## 2.0.0 (2026-08-18)


### Features

* **chart:** Add production-ready Helm chart ([#56](https://github.com/container-registry/harbor-next/issues/56)) ([2f19897](https://github.com/container-registry/harbor-next/commit/2f19897b0bec27af1cc896b3621cb95ff5c27a35))
