# Changelog

## [2.3.0](https://github.com/container-registry/container-registry/compare/chart-v2.2.4...chart-v2.3.0) (2027-01-01)


### Features

* **chart:** Add Harbor Security Hub Grafana Dashboards ([#1483](https://github.com/container-registry/container-registry/issues/1483)) ([fee0cf4](https://github.com/container-registry/container-registry/commit/fee0cf428a5af4710bac4274d34a61e7f32c0a2a))
* **chart:** Add Opt-In harbor-scanner-trivy Subchart Mode For The Trivy Adapter ([#1565](https://github.com/container-registry/container-registry/issues/1565)) ([b91b87f](https://github.com/container-registry/container-registry/commit/b91b87f07fef1395317a683556b6c5aa79779e96))
* **chart:** Deprecate The Upstream Image Source ([#1721](https://github.com/container-registry/container-registry/issues/1721)) ([0ca9236](https://github.com/container-registry/container-registry/commit/0ca923651fe211fab01e6f4221c9fa3a8897d8cf))
* **chart:** Drop The Registryctl Sidecar ([#1488](https://github.com/container-registry/container-registry/issues/1488)) ([344c2bc](https://github.com/container-registry/container-registry/commit/344c2bc2f24b064a1396398aebb1d34eae4afd16))
* **chart:** Merge Env Passthrough Over Chart Defaults And Add global.env ([#1545](https://github.com/container-registry/container-registry/issues/1545)) ([8c8a5ac](https://github.com/container-registry/container-registry/commit/8c8a5ac910aa3066073768bd66ef7c015e73966a))
* **chart:** Register External Scanners With A Job ([#1980](https://github.com/container-registry/container-registry/issues/1980)) ([aaedf3c](https://github.com/container-registry/container-registry/commit/aaedf3c55832dfc555ebe13db5494f5f934ea503))
* Upgrade PostgreSQL 18 Data To 19 On Start ([#1548](https://github.com/container-registry/container-registry/issues/1548)) ([43a4a67](https://github.com/container-registry/container-registry/commit/43a4a67e62d545f63910bdd1a10eaf3a74d49fb7))
* Use PostgreSQL 19 ([#1534](https://github.com/container-registry/container-registry/issues/1534)) ([d8118e1](https://github.com/container-registry/container-registry/commit/d8118e1a245c6e617d7239e37f760a1c58280ee4))


### Bug Fixes

* Answer The Tab Icon Paths Through The API ([#1658](https://github.com/container-registry/container-registry/issues/1658)) ([991b8f6](https://github.com/container-registry/container-registry/commit/991b8f63164512eae75d22a8195f33670de32086))
* **chart:** Default Ingress proxy-body-size To 0 ([#1527](https://github.com/container-registry/container-registry/issues/1527)) ([da4b1be](https://github.com/container-registry/container-registry/commit/da4b1beafbb54eb12c08b784e152fe5b527888d0)), refs [#414](https://github.com/container-registry/container-registry/issues/414)
* **chart:** Give Core One Hour For Database Migrations At Startup ([#1845](https://github.com/container-registry/container-registry/issues/1845)) ([ff4374d](https://github.com/container-registry/container-registry/commit/ff4374da49cea2832a555b36a108cb89abb47e13))
* **chart:** Keep The Registry htpasswd Line On Helm Upgrade ([#1913](https://github.com/container-registry/container-registry/issues/1913)) ([893d5cf](https://github.com/container-registry/container-registry/commit/893d5cfe29cf9b4aa3c903feb6277c541f03b2f1))
* **chart:** Keep The Trivy Claim Template Labels On Upgrade ([#1843](https://github.com/container-registry/container-registry/issues/1843)) ([fba1084](https://github.com/container-registry/container-registry/commit/fba108488a2aa75f9111f8e3d77d0315e8c20f66))
* **chart:** Keep Trivy And Persistence When Migrating 2.x Values ([#1841](https://github.com/container-registry/container-registry/issues/1841)) ([157a0a5](https://github.com/container-registry/container-registry/commit/157a0a5dd499a9dbae979e153faf502296a61a33))
* **chart:** Limit Core Startup To Five Minutes ([#1847](https://github.com/container-registry/container-registry/issues/1847)) ([927ff99](https://github.com/container-registry/container-registry/commit/927ff9936ef7b2e5f96a8ed87c7022a665288fa8))
* **chart:** Mount The Extra CA Bundle With The Valkey Subchart ([#1666](https://github.com/container-registry/container-registry/issues/1666)) ([2adba32](https://github.com/container-registry/container-registry/commit/2adba32ad794ea8a604e4f9cd77545f6fffb0886))
* **chart:** Route /pkg/ To Core ([#1493](https://github.com/container-registry/container-registry/issues/1493)) ([6afc8a9](https://github.com/container-registry/container-registry/commit/6afc8a914cff56ca65b05051ad53f5a3168b9b78))
* **chart:** Start Upstream Images With Default Values ([#1720](https://github.com/container-registry/container-registry/issues/1720)) ([eebc714](https://github.com/container-registry/container-registry/commit/eebc71461ee48b8d3de06e3b00ff37939bcaa9c9))
* **chart:** Stop --reuse-values Upgrades That Would Deploy A Second Trivy Adapter ([#1851](https://github.com/container-registry/container-registry/issues/1851)) ([aa771be](https://github.com/container-registry/container-registry/commit/aa771becfdf97ed662ae08553494dba1277292de))
* **chart:** Stop Using The Core Secret As The Encryption Key ([#1729](https://github.com/container-registry/container-registry/issues/1729)) ([5d540a4](https://github.com/container-registry/container-registry/commit/5d540a4cca5945132e796cd2a37a719077ae64cd))
* Keep Go Default CA Directories In SSL_CERT_DIR ([#1665](https://github.com/container-registry/container-registry/issues/1665)) ([e3ab2bb](https://github.com/container-registry/container-registry/commit/e3ab2bb921670eb42cb327c237aab4dc558e3169))
* Move Valkey Values To The 1.x Chart Layout ([#1652](https://github.com/container-registry/container-registry/issues/1652)) ([6c8ff88](https://github.com/container-registry/container-registry/commit/6c8ff88a8da0fbf3f4bfbdb20127ffb112b8584e))
* **network:** Remove HARBOR_ALLOW_PRIVATE_NETWORK_ACCESS ([#1537](https://github.com/container-registry/container-registry/issues/1537)) ([56b1023](https://github.com/container-registry/container-registry/commit/56b102314398064f11679b02a61f679bc164fb41))
* Permit Package Registry Types For Proxy Cache By Default ([#1930](https://github.com/container-registry/container-registry/issues/1930)) ([3953d89](https://github.com/container-registry/container-registry/commit/3953d895371fd3d2d6044323555efa6d2b7f035c))
* Render Deployment Strategy Explicitly So Recreate Works Under Helm 4 ([#834](https://github.com/container-registry/container-registry/issues/834)) ([45e9655](https://github.com/container-registry/container-registry/commit/45e9655bad699d190c93a02d9dbf1679266406cf))
* Set The Go Memory Limit From The Container Memory Limit ([#1587](https://github.com/container-registry/container-registry/issues/1587)) ([3c74aef](https://github.com/container-registry/container-registry/commit/3c74aef0baea5d1d15ae4cd6f035dd768cb83311))
* Trust Mounted CA Certificates In Scratch Images ([#1626](https://github.com/container-registry/container-registry/issues/1626)) ([f77eeae](https://github.com/container-registry/container-registry/commit/f77eeaebf8744e197370fe28f90987454037aa16))
* Trust The goharbor Chart's Internal TLS CA In The Images ([#1990](https://github.com/container-registry/container-registry/issues/1990)) ([02d948f](https://github.com/container-registry/container-registry/commit/02d948ffaeba5cde3118591cad3a4bc507a53ec9))


### Documentation

* **chart:** Add The Database Pod Wait And The 2.15 Rollback Limit ([#1839](https://github.com/container-registry/container-registry/issues/1839)) ([3db6e16](https://github.com/container-registry/container-registry/commit/3db6e160067aeb6d4cdff381f80caa8c3ab806d1))
* **chart:** Clarify The Valkey Save Command With A Password ([#1880](https://github.com/container-registry/container-registry/issues/1880)) ([5f105fd](https://github.com/container-registry/container-registry/commit/5f105fda0105b73f7cea687d13d0d2d20b1ea72e))
* **chart:** Describe The Upgrade From Chart 2.2.2 Or Older ([#1858](https://github.com/container-registry/container-registry/issues/1858)) ([1c4f9ad](https://github.com/container-registry/container-registry/commit/1c4f9ad76a41f19d27b59a3a512a71ee944bf7b2))
* **chart:** Drop The Valkey Skip From The Extra CA Notes ([#1672](https://github.com/container-registry/container-registry/issues/1672)) ([d09e4ca](https://github.com/container-registry/container-registry/commit/d09e4ca1bf68dead6930df358ed39d66c4887a0b))
* **chart:** Explain The Valkey Update Strategy With Persistence ([#1852](https://github.com/container-registry/container-registry/issues/1852)) ([607de16](https://github.com/container-registry/container-registry/commit/607de161ec05cee95de8694f65428495686297ea))
* **chart:** Say When The Registry htpasswd Line Is Generated Again ([#1937](https://github.com/container-registry/container-registry/issues/1937)) ([700c978](https://github.com/container-registry/container-registry/commit/700c978c1eef3a7c15f936b4b1aaa425ab399897))
* **chart:** Tell How To Keep The Valkey Data On An Upgrade ([#1877](https://github.com/container-registry/container-registry/issues/1877)) ([8e9522b](https://github.com/container-registry/container-registry/commit/8e9522bdc23c0e45aacd3b36bab5cb1b0d979def))
* Rename harbor-next To 8gcr ([#1549](https://github.com/container-registry/container-registry/issues/1549)) ([84a3e8e](https://github.com/container-registry/container-registry/commit/84a3e8e05d34c54373944424488b42f717218d51))


### Harbor Releases

* **chart:** keep chart package name harbor ([#1538](https://github.com/container-registry/container-registry/issues/1538)) ([6f56606](https://github.com/container-registry/container-registry/commit/6f56606f028a963c2f6a54512032cc02ab58c45c))
* **chart:** Name 8gcr A Harbor Distribution In Chart Description ([#1543](https://github.com/container-registry/container-registry/issues/1543)) ([b9f701e](https://github.com/container-registry/container-registry/commit/b9f701eaa3814fa423e783ca8f8deb1fa880f956))
* Regenerate Chart README For Trivy Adapter 1.1.4 ([#1716](https://github.com/container-registry/container-registry/issues/1716)) ([07c724e](https://github.com/container-registry/container-registry/commit/07c724eafe3af3b01a379357e339ceff6fbce467))
* release 2.17.0 ([#1490](https://github.com/container-registry/container-registry/issues/1490)) ([0c9d000](https://github.com/container-registry/container-registry/commit/0c9d000319c88a4609075e3843ef82ca3be65fab))
* Rename Repository To container-registry/8gcr ([319b27b](https://github.com/container-registry/container-registry/commit/319b27b76a1f2183935b41874e8a398e6bd95b24))
* Rename Repository To container-registry/container-registry ([#1623](https://github.com/container-registry/container-registry/issues/1623)) ([2a02604](https://github.com/container-registry/container-registry/commit/2a02604ac88b2bb2b4137efca0e0415a6c3e5acb))

## [2.1.1](https://github.com/container-registry/8gcr/compare/chart-v2.1.0...chart-v2.1.1) (2026-10-27)


### Bug Fixes

* **chart:** Bump Chart appVersion To v2.15.14 ([#1336](https://github.com/container-registry/8gcr/issues/1336)) ([2c3a3ff](https://github.com/container-registry/8gcr/commit/2c3a3ff63317b1a9f1e01d1d39b2c648c244325a))
* **chart:** Raise Exporter Probe Timeouts To 5s ([#1288](https://github.com/container-registry/8gcr/issues/1288)) ([af6e5c0](https://github.com/container-registry/8gcr/commit/af6e5c0f6905f306a5b08302c2a41ba647db7f7f))

## [2.1.0](https://github.com/container-registry/8gcr/compare/chart-v2.0.0...chart-v2.1.0) (2026-10-19)


### Features

* **chart:** Add Harbor Grafana dashboard with 8gcr pgx monitoring ([#849](https://github.com/container-registry/8gcr/issues/849)) ([572676e](https://github.com/container-registry/8gcr/commit/572676e17868d52e4663c0bb4624732253b2021a))
* **chart:** Bump appVersion To v2.15.10 ([#1184](https://github.com/container-registry/8gcr/issues/1184)) ([da299f0](https://github.com/container-registry/8gcr/commit/da299f0cc56aae0a2d9681246aad88cf7b11bbd2))
* **chart:** Bump chart appVersion to v2.15.13 ([#1272](https://github.com/container-registry/8gcr/issues/1272)) ([9cf5a5a](https://github.com/container-registry/8gcr/commit/9cf5a5aac1cbf89b25764c8392dc767b64807926))


### Bug Fixes

* Send Cache-Control no-store On API And Static JSON Responses ([#992](https://github.com/container-registry/8gcr/issues/992)) ([6f90be5](https://github.com/container-registry/8gcr/commit/6f90be58edaf93482e6f5591b77212c06ad93afa))
* Send Referrer-Policy And Permissions-Policy From Portal And Core ([#994](https://github.com/container-registry/8gcr/issues/994)) ([f8f658c](https://github.com/container-registry/8gcr/commit/f8f658ce8430293abbb18fa4b69d2dffe62f5e7d))
* Send X-Content-Type-Options nosniff From Portal And Core ([#990](https://github.com/container-registry/8gcr/issues/990)) ([08858a4](https://github.com/container-registry/8gcr/commit/08858a48865715f352d93de9655f11456c134ae3))
* Send X-Frame-Options And CSP frame-ancestors From Portal And Core ([#989](https://github.com/container-registry/8gcr/issues/989)) ([bbeb449](https://github.com/container-registry/8gcr/commit/bbeb4498766854b36c63dfc704e4d4f16f95cc38))
* **webhook:** Block Private-Network Targets And Stop Reflecting Response Bodies ([#1140](https://github.com/container-registry/8gcr/issues/1140)) ([ff8c122](https://github.com/container-registry/8gcr/commit/ff8c12202c3d2487cb587d524cb0c82559f52268))

## [2.0.0](https://github.com/container-registry/8gcr/compare/chart-v1.0.0...chart-v2.0.0) (2026-09-08)


### Features

* **chart:** Add production-ready Helm chart ([#56](https://github.com/container-registry/8gcr/issues/56)) ([2f19897](https://github.com/container-registry/8gcr/commit/2f19897b0bec27af1cc896b3621cb95ff5c27a35))


### Bug Fixes

* Use canonical Apache license URL in authoritative.go header ([#722](https://github.com/container-registry/8gcr/issues/722)) ([a088001](https://github.com/container-registry/8gcr/commit/a0880018fd51e7c96fdcfa2565a5c86c63f2f203))


### Code Refactoring

* Complete YS review and update to ys-0.2.31 ([#672](https://github.com/container-registry/8gcr/issues/672)) ([3061c18](https://github.com/container-registry/8gcr/commit/3061c1869ab921531421ba86ebb6806a5498775f))


### Chart Changes

* Rename Helm chart from harbor-next to harbor ([#813](https://github.com/container-registry/8gcr/issues/813)) ([a71877e](https://github.com/container-registry/8gcr/commit/a71877e31a5bb7d55d057f1ae510c2198474573a))

## 2.0.0 (2026-08-18)


### Features

* **chart:** Add production-ready Helm chart ([#56](https://github.com/container-registry/8gcr/issues/56)) ([2f19897](https://github.com/container-registry/8gcr/commit/2f19897b0bec27af1cc896b3621cb95ff5c27a35))
