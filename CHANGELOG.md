# Changelog

All notable changes to this project will be documented in this file.

This changelog mirrors [GitHub Releases](https://github.com/container-registry/8gcr/releases).

---

## [2.18.0](https://github.com/container-registry/container-registry/compare/v2.17.0...v2.18.0) (2027-01-01)


### Features

* Add AMQP notification handler ([#486](https://github.com/container-registry/container-registry/issues/486)) ([41b343f](https://github.com/container-registry/container-registry/commit/41b343f9cf79804c23bf61eb34956a6b018b3097))
* Add configurable default project for project-less pushes ([#774](https://github.com/container-registry/container-registry/issues/774)) ([adaf4ac](https://github.com/container-registry/container-registry/commit/adaf4acf810cb953ccfb4f72ba8a559c137b56f2))
* Add Default Project To System Settings ([#1405](https://github.com/container-registry/container-registry/issues/1405)) ([a851d11](https://github.com/container-registry/container-registry/commit/a851d113145cc85c8ee410910312f25f50fef8f1))
* Add Discord notification handler ([#487](https://github.com/container-registry/container-registry/issues/487)) ([c9f8768](https://github.com/container-registry/container-registry/commit/c9f876889d87cb603dc54ae663c1c944e90e7f9b))
* Add Dockerfile display to artifact additions ([#485](https://github.com/container-registry/container-registry/issues/485)) ([5d68a98](https://github.com/container-registry/container-registry/commit/5d68a98df77edc34983b2870f3dd55f89a0ca99a))
* Add Features Settings Page For Optional Features ([#1406](https://github.com/container-registry/container-registry/issues/1406)) ([1c2225d](https://github.com/container-registry/container-registry/commit/1c2225d4aa8c174f0726daa5ca401731e9ea547b))
* Add Global Storage Quota ([#845](https://github.com/container-registry/container-registry/issues/845)) ([29ae5e0](https://github.com/container-registry/container-registry/commit/29ae5e053370036c526b7c1d80b71c7bd9797173))
* Add Matrix notification handler ([#489](https://github.com/container-registry/container-registry/issues/489)) ([a13a824](https://github.com/container-registry/container-registry/commit/a13a824a1f3317c9571eb1bb33074fbc3cb70b3c))
* Add Microsoft Teams notification handler ([#490](https://github.com/container-registry/container-registry/issues/490)) ([5017188](https://github.com/container-registry/container-registry/commit/5017188cd6585a2ef30ee921da52915087a3c911))
* Add Model Sync As Beta Feature ([#1478](https://github.com/container-registry/container-registry/issues/1478)) ([32e1f88](https://github.com/container-registry/container-registry/commit/32e1f88f155f18532b19339fb2c1b068727088a5))
* add OIDC auth rewrite with onboard flow consolidation ([#494](https://github.com/container-registry/container-registry/issues/494)) ([63148de](https://github.com/container-registry/container-registry/commit/63148deb7622c9fc0cdb7a99d156ee1e88821ec1))
* Add Telegram notification handler ([#491](https://github.com/container-registry/container-registry/issues/491)) ([16d5b39](https://github.com/container-registry/container-registry/commit/16d5b395cd1440dbad66382a37109a0c0aa48465))
* Allow Editing And Deleting Built-In Roles Except Project Admin ([#1563](https://github.com/container-registry/container-registry/issues/1563)) ([152552d](https://github.com/container-registry/container-registry/commit/152552d662c90938db018b64f77f111b330384f5))
* Apply Distribution Patches When Building the Registry ([#1086](https://github.com/container-registry/container-registry/issues/1086)) ([284d0cc](https://github.com/container-registry/container-registry/commit/284d0ccfb47a86c54d726c245079cc2e1398c1e6))
* **artifact:** Recognize standard SPDX and CycloneDX OCI SBOM types ([#534](https://github.com/container-registry/container-registry/issues/534)) ([e30e0ec](https://github.com/container-registry/container-registry/commit/e30e0ec8a35e24f4bc1ac49228e03d23c4d5dce8))
* **audit:** audit-log events for custom roles via CommonEvent ([ba07ca8](https://github.com/container-registry/container-registry/commit/ba07ca85615795f71f379f53b7d3fdf7f88dcf65))
* Build A Repository Overview From OCI Annotations ([#1794](https://github.com/container-registry/container-registry/issues/1794)) ([5c3b24b](https://github.com/container-registry/container-registry/commit/5c3b24b87f5cdb2435861d23009cfbd695b1475b))
* **chart:** Add Harbor Security Hub Grafana Dashboards ([#1483](https://github.com/container-registry/container-registry/issues/1483)) ([fee0cf4](https://github.com/container-registry/container-registry/commit/fee0cf428a5af4710bac4274d34a61e7f32c0a2a))
* **chart:** Add Opt-In harbor-scanner-trivy Subchart Mode For The Trivy Adapter ([#1565](https://github.com/container-registry/container-registry/issues/1565)) ([b91b87f](https://github.com/container-registry/container-registry/commit/b91b87f07fef1395317a683556b6c5aa79779e96))
* **chart:** Add Webhook Egress Policy Levels And Allowlist ([#1185](https://github.com/container-registry/container-registry/issues/1185)) ([ba299a8](https://github.com/container-registry/container-registry/commit/ba299a85a625f5cdb6fa17e4ae87f564491dbc34))
* **db:** Add The Claim Rule Match Schema To harbor_next.sql ([#1690](https://github.com/container-registry/container-registry/issues/1690)) ([08aec43](https://github.com/container-registry/container-registry/commit/08aec439dce4b986808a20dbc1df0f1c2426052e))
* **db:** Add The Linked Project Schema To harbor_next.sql ([#1692](https://github.com/container-registry/container-registry/issues/1692)) ([4249299](https://github.com/container-registry/container-registry/commit/4249299a6635176f0868197485534401c7879481))
* **db:** Add The Trusted Issuer Audience Column ([#1236](https://github.com/container-registry/container-registry/issues/1236)) ([49190ae](https://github.com/container-registry/container-registry/commit/49190ae97a408f42291bd0e68056be705ed3e80a))
* **db:** Drop The Project Group Schema And Rename The Package Repositories Switch ([#1691](https://github.com/container-registry/container-registry/issues/1691)) ([c52c109](https://github.com/container-registry/container-registry/commit/c52c109daa7ad86f4143bae696ba3e19023c3669))
* Export The Vulnerability List As CSV ([#1786](https://github.com/container-registry/container-registry/issues/1786)) ([a338ed6](https://github.com/container-registry/container-registry/commit/a338ed6b565c71eeefc7e15102442f536432869b))
* Group Commercial Features Under Their Own Heading ([#1547](https://github.com/container-registry/container-registry/issues/1547)) ([7265ebe](https://github.com/container-registry/container-registry/commit/7265ebef2b9471392dd228fbfa5b746eb9db0fe1))
* Hide Write Actions From Anonymous Visitors ([#1796](https://github.com/container-registry/container-registry/issues/1796)) ([45cd15c](https://github.com/container-registry/container-registry/commit/45cd15c8888c853763b134314860137eb0e7a287))
* Keep OpenPGP Signing Keys On A Registry Endpoint ([#1778](https://github.com/container-registry/container-registry/issues/1778)) ([d57f376](https://github.com/container-registry/container-registry/commit/d57f3764c32eec2485271b256b98510722ba472f))
* Link The Docs And Explain Not Scanned Artifacts ([#1790](https://github.com/container-registry/container-registry/issues/1790)) ([76a42c1](https://github.com/container-registry/container-registry/commit/76a42c1263a66c96151c7446d3e6af2e02ad8af7))
* Name The Index A Platform Manifest Was Pulled Through ([#1763](https://github.com/container-registry/container-registry/issues/1763)) ([a41efd8](https://github.com/container-registry/container-registry/commit/a41efd89f0e2b28ebd1953bfac2345846032447d))
* Offer More Pull Commands For An Artifact ([#1789](https://github.com/container-registry/container-registry/issues/1789)) ([fa02f11](https://github.com/container-registry/container-registry/commit/fa02f116a58e36a45afb554eab7d970457915131))
* Open The Header Search With Ctrl+K ([#1797](https://github.com/container-registry/container-registry/issues/1797)) ([f92baeb](https://github.com/container-registry/container-registry/commit/f92baeb5fa71652da3163921b7bfb6b6b3e06a5a))
* **portal:** Add A Feedback Link To The Sidebar ([#1899](https://github.com/container-registry/container-registry/issues/1899)) ([d2242e7](https://github.com/container-registry/container-registry/commit/d2242e76acc65a536c76adec0aff72bb2122e680))
* **portal:** Add Bookmarks For Projects, Repositories, Tags And Filters ([#1428](https://github.com/container-registry/container-registry/issues/1428)) ([316265f](https://github.com/container-registry/container-registry/commit/316265f2e87f5afdda9e99a73b8cfe36c294634a))
* **portal:** Add What's New And Documentation Links To The Sidebar ([#1900](https://github.com/container-registry/container-registry/issues/1900)) ([4bdd09d](https://github.com/container-registry/container-registry/commit/4bdd09d8e03f89f08a0e94d2b1ba493eba17e1ee))
* **proxy:** Serve Checked Tags And Remembered Misses Without Asking Upstream ([#1601](https://github.com/container-registry/container-registry/issues/1601)) ([93986c7](https://github.com/container-registry/container-registry/commit/93986c71e531c1aec173433afc12f5283f351d2b))
* Regex selector kind as an alternative to doublestar (phase 1: retention + immutability) ([#752](https://github.com/container-registry/container-registry/issues/752)) ([1eaecd0](https://github.com/container-registry/container-registry/commit/1eaecd013fb6c6d9f78d7da61558efed0975545e))
* **registry:** Proxy Classic Helm Chart Repositories As OCI Charts ([#1982](https://github.com/container-registry/container-registry/issues/1982)) ([98265dc](https://github.com/container-registry/container-registry/commit/98265dc661f0af56560d393db06ae41c38d7fb4a))
* Replace Registryctl With A Distribution Patch ([#1410](https://github.com/container-registry/container-registry/issues/1410)) ([281c470](https://github.com/container-registry/container-registry/commit/281c470fd69fc166033cb1538fa910ac7eda6a89))
* Report Registry Volume Usage via registryctl ([#848](https://github.com/container-registry/container-registry/issues/848)) ([c2d708d](https://github.com/container-registry/container-registry/commit/c2d708df7aa6112017ad8b8a9c36408c017eb102))
* Require A New Admin Password While The Default Is Set ([#1901](https://github.com/container-registry/container-registry/issues/1901)) ([0d5fbbc](https://github.com/container-registry/container-registry/commit/0d5fbbcf7a36bf7c1a5fcbdf4477a59561b4adde))
* **robot:** support user-provided secrets when creating robot accounts ([#492](https://github.com/container-registry/container-registry/issues/492)) ([e50e715](https://github.com/container-registry/container-registry/commit/e50e715c6d5b877dc104ae0dea02e1e5f54d244e))
* Show One CVSS Score And The Vector In Words ([#1792](https://github.com/container-registry/container-registry/issues/1792)) ([8a7ad70](https://github.com/container-registry/container-registry/commit/8a7ad70f089dfa9ade4448e74b854555b8f3c9ed))
* Show Package Type And Details In The SBOM List ([#1998](https://github.com/container-registry/container-registry/issues/1998)) ([09eb9f4](https://github.com/container-registry/container-registry/commit/09eb9f4e4f590bfd8e882e380ea3cd7a09a8a52c))
* Show Severity Counts In The Artifact List ([#1784](https://github.com/container-registry/container-registry/issues/1784)) ([1626af3](https://github.com/container-registry/container-registry/commit/1626af3fb1ed532d890430563f6462075610f4c6))
* Show The Image Config As Separate Fields ([#1788](https://github.com/container-registry/container-registry/issues/1788)) ([32edce3](https://github.com/container-registry/container-registry/commit/32edce30a7378eafc7ff782f165a39c13dfb87ed))
* Show The Latest Tag On Repository Cards ([#1798](https://github.com/container-registry/container-registry/issues/1798)) ([c752f3f](https://github.com/container-registry/container-registry/commit/c752f3fbb52845f3f02b84d43c7378320b719903))
* Show The Platforms Of An Image Index In The Artifact List ([#1791](https://github.com/container-registry/container-registry/issues/1791)) ([95ac48c](https://github.com/container-registry/container-registry/commit/95ac48c6fc5e8fb5911fd33d130d60e1954d370c))
* Summarize The Scan Above The Vulnerability List ([#1785](https://github.com/container-registry/container-registry/issues/1785)) ([e83dd1b](https://github.com/container-registry/container-registry/commit/e83dd1bd5f4bb99bbe6f9dddfccb9f6596c96239))
* Upgrade PostgreSQL 18 Data To 19 On Start ([#1548](https://github.com/container-registry/container-registry/issues/1548)) ([43a4a67](https://github.com/container-registry/container-registry/commit/43a4a67e62d545f63910bdd1a10eaf3a74d49fb7))
* Use PostgreSQL 19 ([#1534](https://github.com/container-registry/container-registry/issues/1534)) ([d8118e1](https://github.com/container-registry/container-registry/commit/d8118e1a245c6e617d7239e37f760a1c58280ee4))


### Bug Fixes

* **accessory:** Recognise Buildx Provenance As An Attestation ([#1892](https://github.com/container-registry/container-registry/issues/1892)) ([06e2459](https://github.com/container-registry/container-registry/commit/06e245968e7d3e2b3db0a95eedd6479c6415f240))
* Answer The Tab Icon Paths Through The API ([#1658](https://github.com/container-registry/container-registry/issues/1658)) ([991b8f6](https://github.com/container-registry/container-registry/commit/991b8f63164512eae75d22a8195f33670de32086))
* **api:** Bound Audited And Manifest Request Bodies ([#1138](https://github.com/container-registry/container-registry/issues/1138)) ([5a418ee](https://github.com/container-registry/container-registry/commit/5a418ee38266578c3a301720cd8ea1b48244e8e8))
* **api:** Let Any Authenticated User Read The Permissions Catalog ([#1349](https://github.com/container-registry/container-registry/issues/1349)) ([a0991b2](https://github.com/container-registry/container-registry/commit/a0991b2674d52754e12b76da3c9cfec4ef8572e4))
* **api:** Omit Role Timestamps That Were Never Set ([#1273](https://github.com/container-registry/container-registry/issues/1273)) ([4417c8c](https://github.com/container-registry/container-registry/commit/4417c8ccfff65aae70da6aa77459aac42fd46b66))
* **api:** Require schemes to be exactly https in the Spectral ruleset ([#1161](https://github.com/container-registry/container-registry/issues/1161)) ([9e09099](https://github.com/container-registry/container-registry/commit/9e090990b4cfb033b3177ba2d7a56973ee870fab))
* **artifact:** Copy Missing Attestations When The Image Already Exists ([#1891](https://github.com/container-registry/container-registry/issues/1891)) ([a18ac96](https://github.com/container-registry/container-registry/commit/a18ac96e414b514360899bf6c4b213e60fee4da6))
* **artifact:** Hold The Repository Until A Push Commits ([#1964](https://github.com/container-registry/container-registry/issues/1964)) ([b3871d9](https://github.com/container-registry/container-registry/commit/b3871d9559cbcce7a4a907d705bc44b2a5817aa7))
* **artifact:** Link All Layers When Copying An Image ([#1963](https://github.com/container-registry/container-registry/issues/1963)) ([cf915c6](https://github.com/container-registry/container-registry/commit/cf915c618c4af046767ac0d15ddb253fa27e24d9))
* **artifact:** page the artifact iterator by ID instead of OFFSET ([#1711](https://github.com/container-registry/container-registry/issues/1711)) ([9d62ae1](https://github.com/container-registry/container-registry/commit/9d62ae1c8bd245b64f044264c3ad4671a0e4f20b))
* **artifact:** Store Artifact JSON Columns Without HTML Escaping ([#1970](https://github.com/container-registry/container-registry/issues/1970)) ([9414ec8](https://github.com/container-registry/container-registry/commit/9414ec86b39c17a0d6acd9aeb88f265e52d58bf7))
* Audit A Multi-Arch Pull Once And Keep Its Tag ([#1553](https://github.com/container-registry/container-registry/issues/1553)) ([4fdcd92](https://github.com/container-registry/container-registry/commit/4fdcd92bdf1330e088fa1fa582b66ea6cb94020d))
* Audit Each Scan As One Row ([#1556](https://github.com/container-registry/container-registry/issues/1556)) ([03d2cef](https://github.com/container-registry/container-registry/commit/03d2cefdf281cf31db1b7174449ec8368633a8c7))
* Audit Every Platform Manifest Pull After Its Index ([#1762](https://github.com/container-registry/container-registry/issues/1762)) ([37a2d5a](https://github.com/container-registry/container-registry/commit/37a2d5a27ff4f33fea232a72a111d343c79983ce))
* Audit Feature Toggles ([#1480](https://github.com/container-registry/container-registry/issues/1480)) ([7647151](https://github.com/container-registry/container-registry/commit/7647151b6b6ef92d1aa4085832453526e48074d0))
* **auth:** Keep Basic Auth For LDAP And UAA Users ([#1275](https://github.com/container-registry/container-registry/issues/1275)) ([df4d16e](https://github.com/container-registry/container-registry/commit/df4d16ebe6c439f84b16484bb22dc1f9a8577769))
* **authproxy:** Clear Leaked Local Sysadmin Flag In The http_auth /v2 Context ([#1128](https://github.com/container-registry/container-registry/issues/1128)) ([a5d103a](https://github.com/container-registry/container-registry/commit/a5d103a00bc1ece8f3699e78899012ac98f989ad))
* **auth:** return Basic challenge for requests already carrying Basic auth ([#497](https://github.com/container-registry/container-registry/issues/497)) ([2a5c997](https://github.com/container-registry/container-registry/commit/2a5c997d469faee328eaa2b57365124c1c3b1509))
* **blob:** Bound The Touch Skip To A Short Staleness Window ([#1569](https://github.com/container-registry/container-registry/issues/1569)) ([008ff69](https://github.com/container-registry/container-registry/commit/008ff698505e7c904bbb925822514e39a9b8d08f))
* **blob:** Keep A Shared Layer When Another Image Is Deleted During A Push ([#1955](https://github.com/container-registry/container-registry/issues/1955)) ([616a56f](https://github.com/container-registry/container-registry/commit/616a56f2d6b7f43d4c34e0fd476dca203be2b110))
* Bump Distribution To v3.1.4 ([#1733](https://github.com/container-registry/container-registry/issues/1733)) ([8a897d0](https://github.com/container-registry/container-registry/commit/8a897d0abc6f1a91e14b412fbee534b29afce82b))
* Bump Distribution To v3.1.5 ([#1808](https://github.com/container-registry/container-registry/issues/1808)) ([3e6e22d](https://github.com/container-registry/container-registry/commit/3e6e22d1fc05d650d85e83707a120862989f5afb))
* Bump Go to 1.27.3 to distrust compromised eMudhra CAs ([#1305](https://github.com/container-registry/container-registry/issues/1305)) ([79e92ac](https://github.com/container-registry/container-registry/commit/79e92ac3393cd50081e2720cdc9b659c7375b90b))
* Carry Audit Description Facts As Typed Fields ([#1740](https://github.com/container-registry/container-registry/issues/1740)) ([d12c1fd](https://github.com/container-registry/container-registry/commit/d12c1fdc120081063b8d9ade17c218a0ff9d7031))
* Carry Configuration Change Audit Facts ([#1744](https://github.com/container-registry/container-registry/issues/1744)) ([b38145d](https://github.com/container-registry/container-registry/commit/b38145daa643d1ae5c286e6484cea09f5e5e255d))
* Carry Member And Feature Audit Facts ([#1743](https://github.com/container-registry/container-registry/issues/1743)) ([7a21a14](https://github.com/container-registry/container-registry/commit/7a21a1421eafee6a8292e59402d23997a95b48dc))
* Carry Project, Repository, Tag, Robot And Scan Audit Facts ([#1741](https://github.com/container-registry/container-registry/issues/1741)) ([77d6a03](https://github.com/container-registry/container-registry/commit/77d6a0327db9799a4f10b6092cddce77305adfbd))
* Carry User, Role And Project Update Audit Facts ([#1742](https://github.com/container-registry/container-registry/issues/1742)) ([8d47a92](https://github.com/container-registry/container-registry/commit/8d47a9224477b61a3460b77f91b8d861787a335e))
* Check Built-In Role Grants By Human Members For Escalation ([#1393](https://github.com/container-registry/container-registry/issues/1393)) ([fff5ab4](https://github.com/container-registry/container-registry/commit/fff5ab404ac0796febbc73cf27c7639d3b7e86bc))
* Compile Audit Resolver Patterns Once ([#1558](https://github.com/container-registry/container-registry/issues/1558)) ([2678b2e](https://github.com/container-registry/container-registry/commit/2678b2e7afddd8e29f1346d4bcf03a8221356e41))
* **compose:** Keep Temporary Files Of Large Uploads On Disk ([#1918](https://github.com/container-registry/container-registry/issues/1918)) ([5e24425](https://github.com/container-registry/container-registry/commit/5e24425954c58efad0847325aa516edafcda171f))
* **compose:** Keep The Trivy Cache Off The 2 GB tmpfs ([#1835](https://github.com/container-registry/container-registry/issues/1835)) ([d8a947f](https://github.com/container-registry/container-registry/commit/d8a947f618a1bbea633de0f58c3fd1e07f7e2a4a))
* **compose:** Keep The Trivy Cache Off The 2 GB tmpfs ([#1977](https://github.com/container-registry/container-registry/issues/1977)) ([957e0e4](https://github.com/container-registry/container-registry/commit/957e0e467bce06973b4a06f6d39573d5a30e8b24))
* **compose:** Leave No Unused Volume Behind After The Spool Init Container ([#1938](https://github.com/container-registry/container-registry/issues/1938)) ([e505dd7](https://github.com/container-registry/container-registry/commit/e505dd70bdfb0d433e26220707b812bcce9926c2))
* **compose:** Log A Leftover HARBOR_ALLOW_PRIVATE_NETWORK_ACCESS ([#1870](https://github.com/container-registry/container-registry/issues/1870)) ([59f12a5](https://github.com/container-registry/container-registry/commit/59f12a5bbd389727eb2d8f780f2fe335187f0c25))
* **compose:** Provide The Core Secret Key In The Compose Deployment ([#1235](https://github.com/container-registry/container-registry/issues/1235)) ([d8b1f47](https://github.com/container-registry/container-registry/commit/d8b1f473258f0e56d2d8b9e98b54dec80fd54f9f))
* **compose:** Restart The Portal When Core Is Recreated ([#1868](https://github.com/container-registry/container-registry/issues/1868)) ([bcbe010](https://github.com/container-registry/container-registry/commit/bcbe0101031ab40383d3f99914ae2b60c3192cc4))
* **compose:** Route /pkg/ To Core In The Portal Proxy ([#1706](https://github.com/container-registry/container-registry/issues/1706)) ([fed9957](https://github.com/container-registry/container-registry/commit/fed9957a545538af7561488f9677aa826e93a266))
* **config:** Pass A Switch Set By Variable On Core To Jobservice ([#1956](https://github.com/container-registry/container-registry/issues/1956)) ([a36c98d](https://github.com/container-registry/container-registry/commit/a36c98dc0b103c130e3985665b83c0eaa64e84eb))
* **config:** Refuse To Save A Secret That Cannot Be Encrypted ([#1359](https://github.com/container-registry/container-registry/issues/1359)) ([6e9ba89](https://github.com/container-registry/container-registry/commit/6e9ba89eca52c3112f441ec765cefa5cd874dc0b))
* Constrain Pagination Link Next URL To The Request Origin ([#1134](https://github.com/container-registry/container-registry/issues/1134)) ([cceca05](https://github.com/container-registry/container-registry/commit/cceca05fc2eb889b8c5c37ad038813558a0d30fd))
* **db:** Align Migration 0190 With Upstream v2.16.0 ([#1416](https://github.com/container-registry/container-registry/issues/1416)) ([ba305fc](https://github.com/container-registry/container-registry/commit/ba305fc28be1c9c48d82a85132324cff15555fce))
* **db:** Drop Empty Legacy Package Tables After A 2.16 Rollback ([#1661](https://github.com/container-registry/container-registry/issues/1661)) ([e7743d1](https://github.com/container-registry/container-registry/commit/e7743d10722f7e6b70a7c16fac99f634d524afd1))
* **db:** Fill The Trusted Issuer Audience From Its Legacy aud Claim ([#1248](https://github.com/container-registry/container-registry/issues/1248)) ([26cc0aa](https://github.com/container-registry/container-registry/commit/26cc0aaade519f5c1e107dd6f889b2faa4df0845))
* **db:** Only consider eligible siblings in trusted issuer audience backfill ([#1444](https://github.com/container-registry/container-registry/issues/1444)) ([0a70ee4](https://github.com/container-registry/container-registry/commit/0a70ee4c49a82fa7f0fd7291775b8ad36017cbc0))
* **db:** Reset The Retired Commercial Schema Version 182 On Main ([#1250](https://github.com/container-registry/container-registry/issues/1250)) ([a9540e9](https://github.com/container-registry/container-registry/commit/a9540e921e4005ac05babcd034c3ed55dbf485c3))
* Default The Action And Template Of Immutable Tag Rules ([#1446](https://github.com/container-registry/container-registry/issues/1446)) ([25545b6](https://github.com/container-registry/container-registry/commit/25545b6be51d6dac21ea1f0e4d35cb782606333e))
* Delete SBOM And Signature Accessories With Their Image In Garbage Collection ([#1904](https://github.com/container-registry/container-registry/issues/1904)) ([783ce28](https://github.com/container-registry/container-registry/commit/783ce280ae85674d0f42ba7221198a5556e3e90c))
* Describe Each Audit Log Entry In One Sentence ([#1550](https://github.com/container-registry/container-registry/issues/1550)) ([1869b7b](https://github.com/container-registry/container-registry/commit/1869b7bca33ec8a70b0decbcf0c53630386d583d))
* Filter Audit Log Extensions By The Field Names The API Returns ([#1799](https://github.com/container-registry/container-registry/issues/1799)) ([add7919](https://github.com/container-registry/container-registry/commit/add79194a0db3cd5c7f7c7a7c4a1159d9494266e))
* Filter Preheat Scan Index By Tag ([#1023](https://github.com/container-registry/container-registry/issues/1023)) ([7607d1c](https://github.com/container-registry/container-registry/commit/7607d1cff4a1dec644313c8087f8ea1c54d9f573))
* **gc:** Keep The Time Window In Timezones East Of UTC ([#1860](https://github.com/container-registry/container-registry/issues/1860)) ([bb5c502](https://github.com/container-registry/container-registry/commit/bb5c502b8a352d451c39b92ccabc8fead28f40d4))
* **gc:** Remove The Tag File Deletion Option ([#1732](https://github.com/container-registry/container-registry/issues/1732)) ([29592c6](https://github.com/container-registry/container-registry/commit/29592c64783854e760c259a220b39f5f8a11bc2e))
* Give Every Concurrent Pull The Tag Its HEAD Resolved ([#1765](https://github.com/container-registry/container-registry/issues/1765)) ([bfe8085](https://github.com/container-registry/container-registry/commit/bfe80859af439055e13cd6225557b9cb4d59a343))
* Harden Migrator DSN Parsing And Bound Authoritative Schema Locking ([#1559](https://github.com/container-registry/container-registry/issues/1559)) ([76724d4](https://github.com/container-registry/container-registry/commit/76724d4f847e47aafe30971499124b71350aa3bd)), refs [#743](https://github.com/container-registry/container-registry/issues/743) [#745](https://github.com/container-registry/container-registry/issues/745)
* **immutable:** Evaluate All Repository And Tag Selectors ([#1139](https://github.com/container-registry/container-registry/issues/1139)) ([d076eb5](https://github.com/container-registry/container-registry/commit/d076eb52e1eceab2808c631d4c033fedb9f28b74))
* **jobservice:** handle nil config manager instead of segfault ([#499](https://github.com/container-registry/container-registry/issues/499)) ([7feb03f](https://github.com/container-registry/container-registry/commit/7feb03faf531861af86b6303baef16882fde647f))
* Keep A Plus Sign In The q Query Parameter ([#1800](https://github.com/container-registry/container-registry/issues/1800)) ([dcccdbe](https://github.com/container-registry/container-registry/commit/dcccdbeaadd616d3a947e4099891fe3c7cf0ca08))
* Keep Artifact List Scan Tooltips Inside The Viewport ([#1782](https://github.com/container-registry/container-registry/issues/1782)) ([3670861](https://github.com/container-registry/container-registry/commit/367086135a4ab86101d0d03df3dfaa4abb2e4c65))
* Keep DELETE Idempotent For Missing Members And Retention Policies ([#1445](https://github.com/container-registry/container-registry/issues/1445)) ([ff2629b](https://github.com/container-registry/container-registry/commit/ff2629b3611a357cd682fef266241ecc7ca99685))
* Keep Go Default CA Directories In SSL_CERT_DIR ([#1665](https://github.com/container-registry/container-registry/issues/1665)) ([e3ab2bb](https://github.com/container-registry/container-registry/commit/e3ab2bb921670eb42cb327c237aab4dc558e3169))
* Let Registry Tokens Read The Catalog When The Principal Holds catalog:read ([#1384](https://github.com/container-registry/container-registry/issues/1384)) ([b38ad78](https://github.com/container-registry/container-registry/commit/b38ad7806b9219969c9db21bddefd347ac00420c))
* Let Robot Accounts Export And Read CVE Reports ([#1385](https://github.com/container-registry/container-registry/issues/1385)) ([362e8bd](https://github.com/container-registry/container-registry/commit/362e8bd592dc3247c65d1d1c7be8edc7125b2c15))
* Let Tag Events Be Switched Off And Purged In The Audit Log ([#1557](https://github.com/container-registry/container-registry/issues/1557)) ([95a3d65](https://github.com/container-registry/container-registry/commit/95a3d650f7981b99d2deb96024e163ab16616d4d))
* Locked users authenticate as nil instead of returning an error ([#481](https://github.com/container-registry/container-registry/issues/481)) ([6f55e0c](https://github.com/container-registry/container-registry/commit/6f55e0cb28e803b73135184cacb05be3bcce03ff))
* Main CI Lint Portal And Retention Test ([#1295](https://github.com/container-registry/container-registry/issues/1295)) ([c80b8be](https://github.com/container-registry/container-registry/commit/c80b8bedf43d284bde1db0db5451b3b5e6e32e72))
* Map RESTRICT foreign key violations on PostgreSQL 18+ ([#1594](https://github.com/container-registry/container-registry/issues/1594)) ([0ee079a](https://github.com/container-registry/container-registry/commit/0ee079a92a76a726b6d2fdd37c2b39239103f55a))
* Mark Webhook Executions As Error When The Job Cannot Be Submitted ([#1458](https://github.com/container-registry/container-registry/issues/1458)) ([d2aa8db](https://github.com/container-registry/container-registry/commit/d2aa8db986655560d03d47cd0c856f01b3a89fc8))
* Mask The Deleted User Where They Are The Audit Log Target ([#1771](https://github.com/container-registry/container-registry/issues/1771)) ([4b207f3](https://github.com/container-registry/container-registry/commit/4b207f337603de5be14ea1fb6aea6f21d549d463))
* Match The Role Audit Resolver To ResolveIDToNameFunc ([#1422](https://github.com/container-registry/container-registry/issues/1422)) ([3257277](https://github.com/container-registry/container-registry/commit/3257277ef84da54f9d5b1df5778585d6bc09ba2f))
* **member:** Allow System Robots With All-Project Member Access To Grant Project-Admin ([#1210](https://github.com/container-registry/container-registry/issues/1210)) ([7a4e0b2](https://github.com/container-registry/container-registry/commit/7a4e0b24da3550905ddf8b260b4930e84250734b))
* **member:** Require Project-Admin Authority To Grant The Project-Admin Role ([#1137](https://github.com/container-registry/container-registry/issues/1137)) ([9725b11](https://github.com/container-registry/container-registry/commit/9725b11aad7ba704a2f9eda2133e7f9900bac234))
* Name The SBOM In The Audit Row Of An SBOM Generation ([#1914](https://github.com/container-registry/container-registry/issues/1914)) ([19a0b92](https://github.com/container-registry/container-registry/commit/19a0b92466c0be81388df672546f4562dea259d8))
* **network:** Remove HARBOR_ALLOW_PRIVATE_NETWORK_ACCESS ([#1537](https://github.com/container-registry/container-registry/issues/1537)) ([56b1023](https://github.com/container-registry/container-registry/commit/56b102314398064f11679b02a61f679bc164fb41))
* **oidc:** Follow The OAuth And OIDC Refresh Rules For CLI Secrets ([#1562](https://github.com/container-registry/container-registry/issues/1562)) ([6ca672d](https://github.com/container-registry/container-registry/commit/6ca672dfb7150c3f09583578480b7060b4da8f0c))
* **oidc:** Keep The Cached Discovery Document When The IdP Is Unavailable ([#1775](https://github.com/container-registry/container-registry/issues/1775)) ([8dacc7b](https://github.com/container-registry/container-registry/commit/8dacc7b3eca174056fa806a5a2f54f857d0deabd))
* **oidc:** Read The Logout Endpoint From The Discovered Provider ([#1995](https://github.com/container-registry/container-registry/issues/1995)) ([c438b6b](https://github.com/container-registry/container-registry/commit/c438b6bf8b370c0f60d425a0281cc917e1bd3a61))
* **oidc:** Stop Refreshing CLI Secret Tokens The IdP Already Rejected ([#1730](https://github.com/container-registry/container-registry/issues/1730)) ([e3634d8](https://github.com/container-registry/container-registry/commit/e3634d8a2e26c20b634fef606124b58fbb6b218e))
* Permit Package Registry Types For Proxy Cache By Default ([#1930](https://github.com/container-registry/container-registry/issues/1930)) ([3953d89](https://github.com/container-registry/container-registry/commit/3953d895371fd3d2d6044323555efa6d2b7f035c))
* **policy:** Stop User-Agent From Bypassing Content-Trust And Vulnerability Policies ([#1130](https://github.com/container-registry/container-registry/issues/1130)) ([9407ac7](https://github.com/container-registry/container-registry/commit/9407ac704101233e9b3bc57ca21be721516b1ed7))
* **portal:** Check Job Service Queue Health Only For System Admins ([#1447](https://github.com/container-registry/container-registry/issues/1447)) ([d0acc8e](https://github.com/container-registry/container-registry/commit/d0acc8eb246c3667b15326168e49db8f6c7337d9))
* **portal:** Deselect A Scanned Artifact Without SBOM Or Accessories ([#1944](https://github.com/container-registry/container-registry/issues/1944)) ([5652a9c](https://github.com/container-registry/container-registry/commit/5652a9c255264e6e40818df394b33c20eb62f7a3))
* **portal:** Gate Tag Retention Actions By Permission ([#1455](https://github.com/container-registry/container-registry/issues/1455)) ([e0e7789](https://github.com/container-registry/container-registry/commit/e0e77899cadfe77b7fe7951a36362326acedc74d))
* **portal:** Guide First Push From The Empty Repository List ([#1492](https://github.com/container-registry/container-registry/issues/1492)) ([2b8f98e](https://github.com/container-registry/container-registry/commit/2b8f98ea10b7981520ca0502374cadc01687542d))
* **portal:** Hide Proxy-Only Registries From The Replication Rule Form ([#1802](https://github.com/container-registry/container-registry/issues/1802)) ([5dfd43b](https://github.com/container-registry/container-registry/commit/5dfd43b5f1caef29faeef44005de2d9caef91d5f))
* **portal:** Hide The Copy Box When There Is Nothing To Copy ([#1920](https://github.com/container-registry/container-registry/issues/1920)) ([7c052a0](https://github.com/container-registry/container-registry/commit/7c052a034408c8a75a1a53d3ef66da4b799112c8))
* **portal:** Keep The Push Commands In View ([#1941](https://github.com/container-registry/container-registry/issues/1941)) ([0ffcbaa](https://github.com/container-registry/container-registry/commit/0ffcbaa4184b915ecaf07da409ce36e716db50df))
* **portal:** List Project Roles From Most To Fewest Rights ([#1942](https://github.com/container-registry/container-registry/issues/1942)) ([55ba5fa](https://github.com/container-registry/container-registry/commit/55ba5fa5b638bf040aee1973f27d5459243c4d30))
* **portal:** Show Failed And Stopped Scans In The Empty Vulnerabilities Tab ([#1915](https://github.com/container-registry/container-registry/issues/1915)) ([b7e55b5](https://github.com/container-registry/container-registry/commit/b7e55b536dd859ee5273b19b8c6139b6c8183481))
* **portal:** Show Proxy Cache Settings Only To System Admins ([#1501](https://github.com/container-registry/container-registry/issues/1501)) ([6b06dc9](https://github.com/container-registry/container-registry/commit/6b06dc92235df3e556e76aa5fc33f7380bdc76f5))
* **portal:** Show Push Commands In A Dialog With Format Tabs ([#1491](https://github.com/container-registry/container-registry/issues/1491)) ([fc07c36](https://github.com/container-registry/container-registry/commit/fc07c36b4192f8ad6af44df1d6295742916a2ab9))
* **portal:** Stop Listing Registries For Project Admins On Project Configuration ([#1489](https://github.com/container-registry/container-registry/issues/1489)) ([a7b5ebc](https://github.com/container-registry/container-registry/commit/a7b5ebcc405382666af47caebc505f1782592e20))
* **portal:** Wrap The Format Buttons On An Empty Project Page ([#1940](https://github.com/container-registry/container-registry/issues/1940)) ([50c1639](https://github.com/container-registry/container-registry/commit/50c1639745eba6628f3200dab550abf9bca3820e))
* **proxy:** Answer 503 When The Upstream Fails On An Uncached Blob ([#1958](https://github.com/container-registry/container-registry/issues/1958)) ([3705053](https://github.com/container-registry/container-registry/commit/3705053d8c0a259acaa5e613188fcca0f55c46cd))
* **proxy:** Answer 503 When The Upstream Fails On An Uncached Manifest ([#1959](https://github.com/container-registry/container-registry/issues/1959)) ([fab9912](https://github.com/container-registry/container-registry/commit/fab99121751ed0ffd8639da23d3d0c396fc8d7a6))
* **proxy:** Answer 503 When The Upstream Refuses The Login On Layers ([#1973](https://github.com/container-registry/container-registry/issues/1973)) ([f12c5ad](https://github.com/container-registry/container-registry/commit/f12c5ad59cd99434dc89f8ccc3fbdd35e062953d))
* **proxy:** Answer 503 When The Upstream Refuses The Login On Referrers ([#1972](https://github.com/container-registry/container-registry/issues/1972)) ([8b1f42a](https://github.com/container-registry/container-registry/commit/8b1f42aab060a419ea2f2f61e02143b26800d8c2))
* **proxy:** Ask The Upstream On HEAD For An Uncached Blob ([#1969](https://github.com/container-registry/container-registry/issues/1969)) ([e1470f1](https://github.com/container-registry/container-registry/commit/e1470f122f016f6fb20675cdb686c8ddaf6eb63a))
* **proxy:** Ask Upstream Again After A Cached Index Is Deleted ([#1875](https://github.com/container-registry/container-registry/issues/1875)) ([6e5794a](https://github.com/container-registry/container-registry/commit/6e5794a060afc949fe473589d8663cd7396b1d64))
* **proxy:** Keep A Tag On The Upstream Digest When An Older Fill Finishes Last ([#1673](https://github.com/container-registry/container-registry/issues/1673)) ([5cf4664](https://github.com/container-registry/container-registry/commit/5cf4664628810c5f901fad76e1121f5c7b5a5890))
* **proxy:** Keep The Newer Answer When Two Tag Checks Overlap ([#1849](https://github.com/container-registry/container-registry/issues/1849)) ([24349df](https://github.com/container-registry/container-registry/commit/24349df81025932a86287e56b3f0e4cb5608d2b2))
* **proxy:** Let A Push To A Proxy Project Reach Its Refusal ([#1983](https://github.com/container-registry/container-registry/issues/1983)) ([4a3dc14](https://github.com/container-registry/container-registry/commit/4a3dc1413cfc1a625febe4de3355059b15599389))
* **proxy:** List Referrers When The Upstream Has No Referrers API ([#1954](https://github.com/container-registry/container-registry/issues/1954)) ([7bb70d9](https://github.com/container-registry/container-registry/commit/7bb70d9d5dd7c6987035adddb10466477c593fb6))
* **proxy:** Pass On 429 And Answer 503 When The Upstream Fails On Referrers ([#1971](https://github.com/container-registry/container-registry/issues/1971)) ([ebc7089](https://github.com/container-registry/container-registry/commit/ebc70892b2d355fe2576337c8c48a58e60423b53))
* **proxy:** Pass On Retry-After When The Upstream Limits Requests ([#1947](https://github.com/container-registry/container-registry/issues/1947)) ([6c40bd4](https://github.com/container-registry/container-registry/commit/6c40bd4c67a7ff3383d67113092a65a520519a52))
* **proxy:** Pass Range To The Upstream For Uncached Blobs ([#1949](https://github.com/container-registry/container-registry/issues/1949)) ([d67b297](https://github.com/container-registry/container-registry/commit/d67b297a6b23d86edf0ff83a313c66e76e1746e4))
* **proxy:** Report The Manifest Size Of Local Referrers ([#1946](https://github.com/container-registry/container-registry/issues/1946)) ([bf622f7](https://github.com/container-registry/container-registry/commit/bf622f799fc0bf79863963402209ed3c87713615))
* **proxy:** Send Blobs When The Upstream Gives No Content-Length ([#1961](https://github.com/container-registry/container-registry/issues/1961)) ([c724aef](https://github.com/container-registry/container-registry/commit/c724aefdb0d9a168055023c9400e8f5f873097a5))
* **proxy:** Share One Client Per Upstream Registry ([#1966](https://github.com/container-registry/container-registry/issues/1966)) ([fe1330b](https://github.com/container-registry/container-registry/commit/fe1330bd8845fc26d6ac5a65273b94b111e2614b))
* **proxy:** Tag A Cached Index When It Is Pulled By Tag ([#1653](https://github.com/container-registry/container-registry/issues/1653)) ([673a306](https://github.com/container-registry/container-registry/commit/673a306a10d86568f63c6d7484396508400c7b73))
* **quota:** Let The Database Enforce The Detached Rollback Deadline ([#1570](https://github.com/container-registry/container-registry/issues/1570)) ([dff4557](https://github.com/container-registry/container-registry/commit/dff4557e351d49e32395ced3df7fbee899a73e3b))
* **quota:** Refresh usage before enforcing a changed hard limit ([#1123](https://github.com/container-registry/container-registry/issues/1123)) ([a7b9a10](https://github.com/container-registry/container-registry/commit/a7b9a105f9336eb66d9d60259021079423a43c1f))
* Raise Postgres max_connections In The Compose Deployment ([#1561](https://github.com/container-registry/container-registry/issues/1561)) ([a2f14be](https://github.com/container-registry/container-registry/commit/a2f14bea2beef153919f4b9950ed99dcf63cf7dd)), refs [#1461](https://github.com/container-registry/container-registry/issues/1461)
* **rbac:** Keep A Project Robot's Permissions When Another Project Is Checked First ([#1974](https://github.com/container-registry/container-registry/issues/1974)) ([04db05a](https://github.com/container-registry/container-registry/commit/04db05a60b6057b71898f8084fdd2c11b0d5c17f))
* **rbac:** Stop Cover-All Robot Scope From Reaching Sub-Resources ([#1127](https://github.com/container-registry/container-registry/issues/1127)) ([ca78ded](https://github.com/container-registry/container-registry/commit/ca78dedc4631776eb079f199a155d445f73d94f3))
* Read The Cgroup V1 Memory Limit From The Process's Own Cgroup ([#1674](https://github.com/container-registry/container-registry/issues/1674)) ([a640086](https://github.com/container-registry/container-registry/commit/a640086095436452c8e9c4ccbd47962a8a9e6152))
* Refuse Replication Policies On Proxy-Only Registry Types ([#1801](https://github.com/container-registry/container-registry/issues/1801)) ([8fdc1d6](https://github.com/container-registry/container-registry/commit/8fdc1d63db93c90d1b8039e79ce44c5b8c0d8176))
* Registry proxy forwards shared credentials instead of the caller's own ([#483](https://github.com/container-registry/container-registry/issues/483)) ([c4ed218](https://github.com/container-registry/container-registry/commit/c4ed218963684c6007072381b36db0b2191325c0))
* **registry:** Refuse Signing Keys That Name A Private Key Block ([#1921](https://github.com/container-registry/container-registry/issues/1921)) ([49180e4](https://github.com/container-registry/container-registry/commit/49180e4cd763a30f46a78f4baf8b9e1e20e3c77f))
* **registry:** Reject Dot Segments In /v2/ Distribution Paths ([#1136](https://github.com/container-registry/container-registry/issues/1136)) ([a3a90ae](https://github.com/container-registry/container-registry/commit/a3a90ae7227c15ddea3dfd445f4599b2c90fc780))
* **registry:** Resolve Data Race In The Registry Authorizer ([#1957](https://github.com/container-registry/container-registry/issues/1957)) ([4bfeaa9](https://github.com/container-registry/container-registry/commit/4bfeaa9b0ff874b6ada7c141481badc45e567ed1))
* **registry:** Retry Once When A Cached Upstream Token Is Refused ([#1965](https://github.com/container-registry/container-registry/issues/1965)) ([7495956](https://github.com/container-registry/container-registry/commit/74959568367a21bc330615aabc86a169b8e55c5c))
* **registry:** Reuse Upstream Tokens Without Expiry Fields ([#1953](https://github.com/container-registry/container-registry/issues/1953)) ([d0e285a](https://github.com/container-registry/container-registry/commit/d0e285a71e68171813060883fe60d888c138c98d))
* **registry:** Stop Cutting Slow Blob Pulls After 30 Minutes ([#1960](https://github.com/container-registry/container-registry/issues/1960)) ([02a6db4](https://github.com/container-registry/container-registry/commit/02a6db430de267846d2b7703e834f9c5e41cba92))
* **registry:** Validate Chunk-Upload Location Against The Registry Origin ([#1133](https://github.com/container-registry/container-registry/issues/1133)) ([f27ae4d](https://github.com/container-registry/container-registry/commit/f27ae4d00b9fa038bb549ce90dee54458ee7a9f9))
* Reject A Negative Audit Log Retention ([#1779](https://github.com/container-registry/container-registry/issues/1779)) ([97caca5](https://github.com/container-registry/container-registry/commit/97caca5d552eb6d4ddf63292ec0632b1df3a959e))
* Reject Feature Toggles On The Configurations API ([#1481](https://github.com/container-registry/container-registry/issues/1481)) ([3d28233](https://github.com/container-registry/container-registry/commit/3d282337625ee05bca5d0282f393e339e068fa6d))
* **repository:** Lock The Repository Before Listing Its Artifacts On Delete ([#1943](https://github.com/container-registry/container-registry/issues/1943)) ([2b5f822](https://github.com/container-registry/container-registry/commit/2b5f822a0a8d7db4b830efd2054dc48601c5b52f))
* Require A Name For Webhook Policies ([#1453](https://github.com/container-registry/container-registry/issues/1453)) ([034b27c](https://github.com/container-registry/container-registry/commit/034b27cdd7cc2197553427b0ccd8b3c371561fa0))
* Require Sysadmin Identity For Grants ([#1135](https://github.com/container-registry/container-registry/issues/1135)) ([3de6a70](https://github.com/container-registry/container-registry/commit/3de6a70553a458379bf30b00c8e4d75b5afbc6ba))
* Resolve Graceful Shutdown Cherry-Pick Conflicts ([4b24277](https://github.com/container-registry/container-registry/commit/4b2427720e7430cf61d8bc5433a7e6dcb36fdef0))
* Restore Main Go Lint, Portal Build And Module Tidy ([#2003](https://github.com/container-registry/container-registry/issues/2003)) ([37e33a5](https://github.com/container-registry/container-registry/commit/37e33a59fa8bdbec08fdcb8ff5aebd1eaa4dc37a))
* **retention:** Require Durable Deletion Authority ([#1164](https://github.com/container-registry/container-registry/issues/1164)) ([c570dcf](https://github.com/container-registry/container-registry/commit/c570dcfd79e37683c0671f08c427b069716571d4))
* **retention:** Return 400 When The Policy Has No Scope Or Trigger ([#1890](https://github.com/container-registry/container-registry/issues/1890)) ([3d7b580](https://github.com/container-registry/container-registry/commit/3d7b580ce32e197d575d9f4540ce81d916e91559))
* Return 400 For An Unknown Registry Type ([#1443](https://github.com/container-registry/container-registry/issues/1443)) ([ec8a286](https://github.com/container-registry/container-registry/commit/ec8a28664e8a7c34e7126250166914f92d5f06e9))
* Return 400 When Creating A Proxy Cache Project With A Missing Registry ([#1442](https://github.com/container-registry/container-registry/issues/1442)) ([6bb1c7c](https://github.com/container-registry/container-registry/commit/6bb1c7cfcd9e485c11c1d7256b05e2cccc1e7898))
* Return 404 For A Missing Retention Policy ([#1438](https://github.com/container-registry/container-registry/issues/1438)) ([fe40463](https://github.com/container-registry/container-registry/commit/fe40463f27a52142d5c776c03ca161e9e2522f95))
* Return 404 When Updating Or Deleting A Missing Project Member ([#1437](https://github.com/container-registry/container-registry/issues/1437)) ([ffdc404](https://github.com/container-registry/container-registry/commit/ffdc404e4697e78b2da053f4541526ed2e3c1624))
* Return 409 When Renaming A Role To An Existing Name ([#1440](https://github.com/container-registry/container-registry/issues/1440)) ([ca0fa3d](https://github.com/container-registry/container-registry/commit/ca0fa3d81895c10d15a4216551f71b3a375de4c8))
* Return 503 Instead Of 401 When The Registry Auth Check Cannot Reach The Database ([#1459](https://github.com/container-registry/container-registry/issues/1459)) ([5b69dd9](https://github.com/container-registry/container-registry/commit/5b69dd93e526c0a4caaf843716a01bbb95dc0319))
* Return No Scan Report When Nothing Is Scannable ([#1746](https://github.com/container-registry/container-registry/issues/1746)) ([9300041](https://github.com/container-registry/container-registry/commit/930004145d96df85c8855da72dff27895150a7b0))
* Return The Creation Time When Creating A Role ([#1441](https://github.com/container-registry/container-registry/issues/1441)) ([aca67e0](https://github.com/container-registry/container-registry/commit/aca67e01994b2aef2f8ad3ca6cc2063f180f1754))
* **robot:** Handle Robot Accounts That Have No Permissions ([#1984](https://github.com/container-registry/container-registry/issues/1984)) ([7cc00fc](https://github.com/container-registry/container-registry/commit/7cc00fc095061ceeccad918a84113fc24b249a02))
* **role:** Require Artifact Delete For Custom Roles That Write Tag Retention ([#1269](https://github.com/container-registry/container-registry/issues/1269)) ([0b336a3](https://github.com/container-registry/container-registry/commit/0b336a3099e3b544ae67c4f5bae24413ab3c226e))
* Run One Proxy-Cache Manifest Fill Per Manifest ([#1468](https://github.com/container-registry/container-registry/issues/1468)) ([42c8881](https://github.com/container-registry/container-registry/commit/42c88819a4a703d066276168cc24cc400ab4ca7d))
* **scan:** Delete Vulnerability Records No Report Links To ([#1611](https://github.com/container-registry/container-registry/issues/1611)) ([3d70697](https://github.com/container-registry/container-registry/commit/3d70697dcdae9f1de4c2c10ab86fd5cf0c4de1e5))
* **scan:** Honor Refresh-After Values Above 127 Seconds ([#1738](https://github.com/container-registry/container-registry/issues/1738)) ([8a7fb87](https://github.com/container-registry/container-registry/commit/8a7fb87808b015e8433fbc57b4badc45df437290))
* **scan:** Look Up And Write Vulnerability Records In Batches ([#1610](https://github.com/container-registry/container-registry/issues/1610)) ([ad97cc7](https://github.com/container-registry/container-registry/commit/ad97cc756178e59b692be0ce813d61a24f8aee5c))
* **scanner:** Stop Filtering Scanner Registrations By access_cred ([#1129](https://github.com/container-registry/container-registry/issues/1129)) ([f13c521](https://github.com/container-registry/container-registry/commit/f13c52127e77c6fe70be862f5d1462d0edced053))
* **scan:** Parse The Vulnerability Report Once During Conversion ([#1568](https://github.com/container-registry/container-registry/issues/1568)) ([6057024](https://github.com/container-registry/container-registry/commit/605702444883507ffb4f12464863912f65240564))
* **scan:** Submit SBOM Jobs After The Transaction Commits ([#1951](https://github.com/container-registry/container-registry/issues/1951)) ([9d4a13f](https://github.com/container-registry/container-registry/commit/9d4a13fbd8a32d34384f220fd8e33f484c3e2885))
* **scan:** Submit Vulnerability Scan Jobs After The Transaction Commits ([#1945](https://github.com/container-registry/container-registry/issues/1945)) ([523277f](https://github.com/container-registry/container-registry/commit/523277f4d8b64c6e60766fdc544079b343a84f32))
* **scan:** Use The Manifest Size For The SBOM Subject ([#1950](https://github.com/container-registry/container-registry/issues/1950)) ([4b3d033](https://github.com/container-registry/container-registry/commit/4b3d03311ce8d4482f8235c17dbed93519a2596b))
* **scan:** Verify TLS And Bound Body On Scanner Bearer Token Request ([#1131](https://github.com/container-registry/container-registry/issues/1131)) ([305fbc5](https://github.com/container-registry/container-registry/commit/305fbc5c93e71f41402f67591c544aa1ec3ae68c))
* **security:** Fail Closed When Auth Mode Lookup Fails ([#1132](https://github.com/container-registry/container-registry/issues/1132)) ([e2998e4](https://github.com/container-registry/container-registry/commit/e2998e402e995e8151be655b9f7b664975eee330))
* Send Cache-Control no-store On API And Static JSON Responses ([#992](https://github.com/container-registry/container-registry/issues/992)) ([6f90be5](https://github.com/container-registry/container-registry/commit/6f90be58edaf93482e6f5591b77212c06ad93afa))
* Send Referrer-Policy And Permissions-Policy From Portal And Core ([#994](https://github.com/container-registry/container-registry/issues/994)) ([f8f658c](https://github.com/container-registry/container-registry/commit/f8f658ce8430293abbb18fa4b69d2dffe62f5e7d))
* Send X-Content-Type-Options nosniff From Portal And Core ([#990](https://github.com/container-registry/container-registry/issues/990)) ([08858a4](https://github.com/container-registry/container-registry/commit/08858a48865715f352d93de9655f11456c134ae3))
* Send X-Frame-Options And CSP frame-ancestors From Portal And Core ([#989](https://github.com/container-registry/container-registry/issues/989)) ([bbeb449](https://github.com/container-registry/container-registry/commit/bbeb4498766854b36c63dfc704e4d4f16f95cc38))
* Serve Cached Referrers When The Proxy Upstream Is Unhealthy ([#1456](https://github.com/container-registry/container-registry/issues/1456)) ([e3959a2](https://github.com/container-registry/container-registry/commit/e3959a2058b626bef14e65bcff7812d614685bdf))
* Set The Go Memory Limit From The Container Memory Limit ([#1587](https://github.com/container-registry/container-registry/issues/1587)) ([3c74aef](https://github.com/container-registry/container-registry/commit/3c74aef0baea5d1d15ae4cd6f035dd768cb83311))
* Show Old And New Values In Configuration Audit Entries ([#1551](https://github.com/container-registry/container-registry/issues/1551)) ([3cad5ac](https://github.com/container-registry/container-registry/commit/3cad5ac9cf06bd926b32ffb67541febec629eb25))
* Skip A Locked Repository Row When Bumping Its update_time ([#1466](https://github.com/container-registry/container-registry/issues/1466)) ([a066acc](https://github.com/container-registry/container-registry/commit/a066acc3aec6a6f5ed142812f3c0235464a31d05))
* Stabilize Security Hub Vulnerability Paging And Skip Redundant Counts ([#1535](https://github.com/container-registry/container-registry/issues/1535)) ([cdda590](https://github.com/container-registry/container-registry/commit/cdda59065e69e724b88440200ac194f60cbb0a0c))
* Stop Artifact Digest Overlapping The OS/ARCH Column ([#1783](https://github.com/container-registry/container-registry/issues/1783)) ([3034009](https://github.com/container-registry/container-registry/commit/303400957dfcb89ab2818a7a018e13ce6f02ebfc))
* Store The Audit Client Address Without Its Port ([#1552](https://github.com/container-registry/container-registry/issues/1552)) ([d036a71](https://github.com/container-registry/container-registry/commit/d036a713bb8426c18dd26d55459e5f6b6f9d1eb0))
* Sweep Scan Executions Of Deleted Artifacts ([#1467](https://github.com/container-registry/container-registry/issues/1467)) ([4411a56](https://github.com/container-registry/container-registry/commit/4411a5669eb64f036f9d5a4d3d9a769ec17c3dcb))
* **systemartifact:** Keep Exports For 24 Hours In Timezones East Of UTC ([#1866](https://github.com/container-registry/container-registry/issues/1866)) ([adf2281](https://github.com/container-registry/container-registry/commit/adf2281698470b353c95256c63cb0fa763c02f98))
* **token:** use RFC 7638 JWK thumbprint for key IDs, not libtrust's format ([#502](https://github.com/container-registry/container-registry/issues/502)) ([5a13e60](https://github.com/container-registry/container-registry/commit/5a13e60b71ba644aeadcc203d8474360104b1b5a))
* Trust Mounted CA Certificates In Scratch Images ([#1626](https://github.com/container-registry/container-registry/issues/1626)) ([f77eeae](https://github.com/container-registry/container-registry/commit/f77eeaebf8744e197370fe28f90987454037aa16))
* Trust The goharbor Chart's Internal TLS CA In The Images ([#1990](https://github.com/container-registry/container-registry/issues/1990)) ([02d948f](https://github.com/container-registry/container-registry/commit/02d948ffaeba5cde3118591cad3a4bc507a53ec9))
* Update Distribution To v3.1.3 And Refresh Registry Patches ([#1712](https://github.com/container-registry/container-registry/issues/1712)) ([3c23621](https://github.com/container-registry/container-registry/commit/3c23621f33d93a1a23d004e1f962d25361582423))
* **user:** Handle Unauthenticated Requests In matchUserID ([#1912](https://github.com/container-registry/container-registry/issues/1912)) ([45d6ace](https://github.com/container-registry/container-registry/commit/45d6acea88727ce10894780a319615c302cada8a))
* Validate Labels On Create ([#1452](https://github.com/container-registry/container-registry/issues/1452)) ([d1fe23e](https://github.com/container-registry/container-registry/commit/d1fe23e38b47e47f6ef289130fa5aca6324d3741))
* Validate The New Audit Log Forward Endpoint, Not The Old One ([#1451](https://github.com/container-registry/container-registry/issues/1451)) ([1ba6fb3](https://github.com/container-registry/container-registry/commit/1ba6fb35b47a474d46a9832396b2ba23910046c5))
* **webhook:** Block Private-Network Targets And Stop Reflecting Response Bodies ([#1140](https://github.com/container-registry/container-registry/issues/1140)) ([ff8c122](https://github.com/container-registry/container-registry/commit/ff8c12202c3d2487cb587d524cb0c82559f52268))


### Performance Improvements

* Fetch CVE allowlist lazily in vulnerable middleware ([#714](https://github.com/container-registry/container-registry/issues/714)) ([37b4846](https://github.com/container-registry/container-registry/commit/37b48462db3b41ff8cd95acfa8f05d7a9238a24b))


### Upstream

* Add ECDSA Certificate Support For Internal TLS ([#406](https://github.com/container-registry/container-registry/issues/406)) ([7a73112](https://github.com/container-registry/container-registry/commit/7a73112ba8b3b33a99d60361a58e012841cdd2e0))
* Align manual preheat execution with update permissions (goharbor/harbor[#24141](https://github.com/container-registry/container-registry/issues/24141)) ([b12d054](https://github.com/container-registry/container-registry/commit/b12d05447c12d3958d99578f237232a70e519a7b))
* Archive ADDOPTERS and point to the community page only (goharbor/harbor[#24221](https://github.com/container-registry/container-registry/issues/24221)) ([#1332](https://github.com/container-registry/container-registry/issues/1332)) ([1717638](https://github.com/container-registry/container-registry/commit/17176385042db955be6483510c3a8d258c8ce9eb))
* chore: bump Trivy (goharbor/harbor[#24179](https://github.com/container-registry/container-registry/issues/24179)) ([a96d04c](https://github.com/container-registry/container-registry/commit/a96d04c339ec2dd25de7946ab3f33baaa44efe49))
* Custom project roles — frontend UI (goharbor/harbor[#23970](https://github.com/container-registry/container-registry/issues/23970)) ([#1221](https://github.com/container-registry/container-registry/issues/1221)) ([fa058ee](https://github.com/container-registry/container-registry/commit/fa058ee96b437275f7db15bbd8c60ddced3f1c59))
* docs: fix typos (goharbor/harbor[#24438](https://github.com/container-registry/container-registry/issues/24438)) ([#1518](https://github.com/container-registry/container-registry/issues/1518)) ([b90e921](https://github.com/container-registry/container-registry/commit/b90e9217d189d0c1edc4a9b716a797c22fe1e04c))
* enhance: refresh user state for active sessions (goharbor/harbor[#24315](https://github.com/container-registry/container-registry/issues/24315)) ([#1874](https://github.com/container-registry/container-registry/issues/1874)) ([63187e1](https://github.com/container-registry/container-registry/commit/63187e15cfa28481b3bf3025d0175fea539310d6))
* feat: custom project roles (hybrid — built-ins in code, custom in DB) (goharbor/harbor[#23804](https://github.com/container-registry/container-registry/issues/23804)) ([#1039](https://github.com/container-registry/container-registry/issues/1039)) ([c3b93f1](https://github.com/container-registry/container-registry/commit/c3b93f190be3daea7b10b5674c08a813d04dfe58))
* feat: Expose retention setting during proxy-cache project creation (goharbor/harbor[#23863](https://github.com/container-registry/container-registry/issues/23863)) ([ddb91a3](https://github.com/container-registry/container-registry/commit/ddb91a3c9524a7e61eca62048b56b464c6931cf7))
* feat(audit): audit-log events for custom roles (goharbor/harbor[#24018](https://github.com/container-registry/container-registry/issues/24018)) ([ba07ca8](https://github.com/container-registry/container-registry/commit/ba07ca85615795f71f379f53b7d3fdf7f88dcf65))
* feat(backend): implement proxy cache repository filter API (goharbor/harbor[#23527](https://github.com/container-registry/container-registry/issues/23527)) ([9db5b07](https://github.com/container-registry/container-registry/commit/9db5b075e0fb1893b7e31f7b280d6e0ed082027d))
* feat(replication): separate event-triggered replication into dedicate… (goharbor/harbor[#24138](https://github.com/container-registry/container-registry/issues/24138)) ([#1253](https://github.com/container-registry/container-registry/issues/1253)) ([564e608](https://github.com/container-registry/container-registry/commit/564e608894a928fa000f9c3525ca00b592062263))
* feat(task): aggregate execution error messages and surface task failure details (goharbor/harbor[#24028](https://github.com/container-registry/container-registry/issues/24028)) ([#1255](https://github.com/container-registry/container-registry/issues/1255)) ([4f79dd6](https://github.com/container-registry/container-registry/commit/4f79dd6bdb8fd55e1168242ad57b75be6fa5ee7a))
* feat(webhook): add webhook egress policy levels and allowlist (goharbor/harbor[#24079](https://github.com/container-registry/container-registry/issues/24079)) ([#1198](https://github.com/container-registry/container-registry/issues/1198)) ([665c037](https://github.com/container-registry/container-registry/commit/665c037cf4088fa5551821bf07bf29256667d052))
* Fit Permission Matrices In The Role And Robot Wizards (goharbor/harbor[#24275](https://github.com/container-registry/container-registry/issues/24275)) ([1ba7fc3](https://github.com/container-registry/container-registry/commit/1ba7fc3d4968066028054032820aad2f76b778a8))
* Fix CPU saturation in artifact deletion by indexing sbom_digest (goharbor/harbor[#23773](https://github.com/container-registry/container-registry/issues/23773)) ([#764](https://github.com/container-registry/container-registry/issues/764)) ([16f5c35](https://github.com/container-registry/container-registry/commit/16f5c35f82cc7acc61b0e9104bf9c447ef02381b))
* Fix webhook egress allow all (goharbor/harbor[#24126](https://github.com/container-registry/container-registry/issues/24126)) ([#1256](https://github.com/container-registry/container-registry/issues/1256)) ([4fa81ad](https://github.com/container-registry/container-registry/commit/4fa81adaa12e19e9932c0efb8c62a5221713d018))
* fix: correct grammar and typos in user-facing error messages (goharbor/harbor[#23818](https://github.com/container-registry/container-registry/issues/23818)) ([61298ef](https://github.com/container-registry/container-registry/commit/61298efc4c2d09883c446cfbe90f2388ece7d3cd))
* fix: correct grammar, formatting, and non-actionable error messages (goharbor/harbor[#23974](https://github.com/container-registry/container-registry/issues/23974)) ([#975](https://github.com/container-registry/container-registry/issues/975)) ([cbbb0e2](https://github.com/container-registry/container-registry/commit/cbbb0e2e487a7acee3c4afbf15dd1412ea07d9bb))
* fix: Harden proxy cache repository filter validation (goharbor/harbor[#23762](https://github.com/container-registry/container-registry/issues/23762)) ([c762dee](https://github.com/container-registry/container-registry/commit/c762dee6ca4183059dfae337f6c2da251df50d80))
* fix: ignore http.ErrServerClosed on graceful shutdown (goharbor/harbor[#23296](https://github.com/container-registry/container-registry/issues/23296)) ([7a52da8](https://github.com/container-registry/container-registry/commit/7a52da80a29542fae71aa000cf8c4e02d43ca16d))
* fix: implement signature inheritance for OCI index children (goharbor/harbor[#23540](https://github.com/container-registry/container-registry/issues/23540)) ([7e9d8b0](https://github.com/container-registry/container-registry/commit/7e9d8b034032ad7de92c777ae166267394d7a2ae))
* fix: make endpoint handling and validation case-insensitive (goharbor/harbor[#23889](https://github.com/container-registry/container-registry/issues/23889)) ([f3260d0](https://github.com/container-registry/container-registry/commit/f3260d062b0461d8df328060aeef6ee259cfdc97))
* fix: make endpoint validation host case-insensitive (goharbor/harbor[#23889](https://github.com/container-registry/container-registry/issues/23889)) ([#866](https://github.com/container-registry/container-registry/issues/866)) ([b1a75da](https://github.com/container-registry/container-registry/commit/b1a75dac5fdbb4837b955af4abf31466e1ecd7bc))
* fix: make hostname and endpoint comparisons case-insensitive(2) (goharbor/harbor[#23842](https://github.com/container-registry/container-registry/issues/23842)) ([#1431](https://github.com/container-registry/container-registry/issues/1431)) ([4912411](https://github.com/container-registry/container-registry/commit/4912411389619f7f0988e386bc335ed6539ed990))
* fix: restore robot member role assignment compatibility (goharbor/harbor[#24300](https://github.com/container-registry/container-registry/issues/24300)) ([#1396](https://github.com/container-registry/container-registry/issues/1396)) ([9d2eef8](https://github.com/container-registry/container-registry/commit/9d2eef8830b6baff55f6a9ebceca269326c4c41a))
* fix: set MaxIdleConnsPerHost on internal HTTP transports (goharbor/harbor[#23591](https://github.com/container-registry/container-registry/issues/23591)) ([#533](https://github.com/container-registry/container-registry/issues/533)) ([5eb7075](https://github.com/container-registry/container-registry/commit/5eb7075e30b19d00465fadc4f0c3ae60f6057c96))
* fix: use errors.Is for sentinel error comparisons (goharbor/harbor[#24149](https://github.com/container-registry/container-registry/issues/24149)) ([aca23c0](https://github.com/container-registry/container-registry/commit/aca23c06e9ea134bc6c572f3f704392f6591979e))
* fix(api): return 404 when listing artifacts of a non-existing repository (goharbor/harbor[#17618](https://github.com/container-registry/container-registry/issues/17618)) ([#857](https://github.com/container-registry/container-registry/issues/857)) ([8747227](https://github.com/container-registry/container-registry/commit/87472279fa58de007b960f19817e1ba21577b446))
* fix(audit): record the decoded principal of login events (goharbor/harbor[#24448](https://github.com/container-registry/container-registry/issues/24448)) ([#1752](https://github.com/container-registry/container-registry/issues/1752)) ([68ab790](https://github.com/container-registry/container-registry/commit/68ab790555ebc5e04a797b2f953c4e374717fd4b))
* fix(cache): avoid double prefix when removing expired entries (goharbor/harbor[#23913](https://github.com/container-registry/container-registry/issues/23913)) ([1770b75](https://github.com/container-registry/container-registry/commit/1770b7517f7f95b3aee211ed41ff54b611d94ad7))
* fix(contenttrust): allow legacy signer pull by default to avoid regre… (goharbor/harbor[#24085](https://github.com/container-registry/container-registry/issues/24085)) ([#1199](https://github.com/container-registry/container-registry/issues/1199)) ([e6c2324](https://github.com/container-registry/container-registry/commit/e6c2324a3ccea5bc26359f1d607ffc842c3456a1))
* fix(gc): do not count blobs missing from storage as freed space (goharbor/harbor[#23972](https://github.com/container-registry/container-registry/issues/23972)) ([0da9771](https://github.com/container-registry/container-registry/commit/0da9771f15e7a3c13e1858dfec43f3772b610bd6))
* fix(i18n): correct wrong Korean labels (goharbor/harbor[#24483](https://github.com/container-registry/container-registry/issues/24483)) ([#1597](https://github.com/container-registry/container-registry/issues/1597)) ([deb790a](https://github.com/container-registry/container-registry/commit/deb790a7ca83a41a69eb798135f8dc01aa1bd498))
* fix(i18n): fix broken placeholders in Korean translation (goharbor/harbor[#24482](https://github.com/container-registry/container-registry/issues/24482)) ([#1596](https://github.com/container-registry/container-registry/issues/1596)) ([af28587](https://github.com/container-registry/container-registry/commit/af28587e45ed3590109baead42a99487d8e258f2))
* fix(i18n): translate Korean strings still shown in English (goharbor/harbor[#24488](https://github.com/container-registry/container-registry/issues/24488)) ([#1615](https://github.com/container-registry/container-registry/issues/1615)) ([c26ca49](https://github.com/container-registry/container-registry/commit/c26ca49d709a61e3689c340e994ed74400e24e92))
* fix(i18n): translate remaining French UI strings (goharbor/harbor[#24088](https://github.com/container-registry/container-registry/issues/24088)) ([e1b29a4](https://github.com/container-registry/container-registry/commit/e1b29a4545ba265ea50580a488e55699438f1968))
* fix(jobservice): prevent CPU spin from unreachable cron expressions (goharbor/harbor[#23925](https://github.com/container-registry/container-registry/issues/23925)) ([#1251](https://github.com/container-registry/container-registry/issues/1251)) ([452d990](https://github.com/container-registry/container-registry/commit/452d99045c633a77436de0618a035c77b4fd2425))
* fix(portal): Add Missing Operate And Configuration i18n (goharbor/harbor[#24104](https://github.com/container-registry/container-registry/issues/24104)) ([#1274](https://github.com/container-registry/container-registry/issues/1274)) ([941ac83](https://github.com/container-registry/container-registry/commit/941ac83c8694706c0bbd0c42ead833fb1fe271f2))
* fix(portal): Keep the swagger-ui loading page intact when webpack minifies HTML (goharbor/harbor[#23859](https://github.com/container-registry/container-registry/issues/23859)) ([9fe319c](https://github.com/container-registry/container-registry/commit/9fe319c73193ffef67b31a36e37505971146f2a3))
* fix(portal): preserve role list sorting after refresh (goharbor/harbor[#24485](https://github.com/container-registry/container-registry/issues/24485)) ([#1737](https://github.com/container-registry/container-registry/issues/1737)) ([7a49d69](https://github.com/container-registry/container-registry/commit/7a49d690b2a25093bdec343dd88e7d9bb5ae541b))
* fix(portal): prevent resource names from wrapping in permissions panel (goharbor/harbor[#24284](https://github.com/container-registry/container-registry/issues/24284)) ([b56cda1](https://github.com/container-registry/container-registry/commit/b56cda1121b05cb470b847f548b71122f69d6799))
* fix(portal): Project Tab Access Permissions Match the User Permissions (goharbor/harbor[#22708](https://github.com/container-registry/container-registry/issues/22708)) ([#1427](https://github.com/container-registry/container-registry/issues/1427)) ([6f1bf70](https://github.com/container-registry/container-registry/commit/6f1bf70b85b8fe0247591e8efd726186c658c585))
* fix(portal): update label and tooltip of serve stale content option (goharbor/harbor[#23978](https://github.com/container-registry/container-registry/issues/23978)) ([2e137c0](https://github.com/container-registry/container-registry/commit/2e137c00d7fdfb4487f688ee5a5958a9c14f6cd0))
* fix(project): reject registry_id changes in UpdateProject (goharbor/harbor[#24162](https://github.com/container-registry/container-registry/issues/24162)) ([290641b](https://github.com/container-registry/container-registry/commit/290641b70ca0536d2a89afe8957d137a8511a789))
* fix(registry): validate upload Location against the request origin, n… (goharbor/harbor[#24113](https://github.com/container-registry/container-registry/issues/24113)) ([#1202](https://github.com/container-registry/container-registry/issues/1202)) ([9a01de6](https://github.com/container-registry/container-registry/commit/9a01de6e6cebf20a5d3ae572c055b1feb6638bc4))
* fix(registryctl): reject empty secrets to prevent authentication bypass (goharbor/harbor[#23946](https://github.com/container-registry/container-registry/issues/23946)) ([e5b9a15](https://github.com/container-registry/container-registry/commit/e5b9a152db5ba79611a0b8b35f726df263a34748))
* fix(replication): ignore 401 when listing labels of a Harbor registry (goharbor/harbor[#24357](https://github.com/container-registry/container-registry/issues/24357)) ([#1471](https://github.com/container-registry/container-registry/issues/1471)) ([28b3ef5](https://github.com/container-registry/container-registry/commit/28b3ef57e25daefdfa8354495cf2b713a61484b1))
* fix(replication): make the image resource filter take effect again (goharbor/harbor[#24176](https://github.com/container-registry/container-registry/issues/24176)) ([#1279](https://github.com/container-registry/container-registry/issues/1279)) ([55ac7ae](https://github.com/container-registry/container-registry/commit/55ac7aecde47a07c517e453f4718b069c6a2c7f3))
* fix(replication): preserve artifact type for multi-tier accessories (goharbor/harbor[#24200](https://github.com/container-registry/container-registry/issues/24200)) ([0e83f24](https://github.com/container-registry/container-registry/commit/0e83f245f86d965fb70f3d2aad04e99b3088397e))
* fix(repoproxy): query robot account to validate proxy session and fix ut (goharbor/harbor[#23776](https://github.com/container-registry/container-registry/issues/23776)) ([#707](https://github.com/container-registry/container-registry/issues/707)) ([2eba4c5](https://github.com/container-registry/container-registry/commit/2eba4c5f319324afcb8feeeec4da6c6edfb22322))
* fix(retention): drop retention_id metadata on project delete (goharbor/harbor[#23942](https://github.com/container-registry/container-registry/issues/23942)) ([e623db8](https://github.com/container-registry/container-registry/commit/e623db89cb1bd478f278900ffc745730dd289580))
* fix(scan): scope scan stop lookup to caller artifact (goharbor/harbor[#23948](https://github.com/container-registry/container-registry/issues/23948)) ([02ae1c9](https://github.com/container-registry/container-registry/commit/02ae1c9bcc6f2ad018e1d9b9b784359155205959))
* fix(scanner): redact scanner URL in candidate list for non-admin users (goharbor/harbor[#23947](https://github.com/container-registry/container-registry/issues/23947)) ([1e8f197](https://github.com/container-registry/container-registry/commit/1e8f197a046a15713027d61dc021afa11aa0c2a5))
* fix(systeminfo): make HTTPS URL scheme check case-insensitive for CA download (goharbor/harbor[#23888](https://github.com/container-registry/container-registry/issues/23888)) ([aeb4d12](https://github.com/container-registry/container-registry/commit/aeb4d12b3eea73ab7e30b9bd3d16b68b4c216c8b))
* fix(ui): keep multi-value filters when editing a P2P preheat policy (goharbor/harbor[#24056](https://github.com/container-registry/container-registry/issues/24056)) ([6a4f56e](https://github.com/container-registry/container-registry/commit/6a4f56e6d2b22dbc92a91f5909bde1c10326c816))
* Group built-in and custom roles in the New Member dialog (goharbor/harbor[#24484](https://github.com/container-registry/container-registry/issues/24484)) ([#1753](https://github.com/container-registry/container-registry/issues/1753)) ([58db06a](https://github.com/container-registry/container-registry/commit/58db06a08bbdfeffc63d9905ed8750e2460e1491))
* Improve global label listing behavior (goharbor/harbor[#24140](https://github.com/container-registry/container-registry/issues/24140)) ([7119214](https://github.com/container-registry/container-registry/commit/71192143a545c42eaa9115e9b625fab4fbfb6c95))
* Improve job status hook handling (goharbor/harbor[#24137](https://github.com/container-registry/container-registry/issues/24137)) ([#1245](https://github.com/container-registry/container-registry/issues/1245)) ([f315863](https://github.com/container-registry/container-registry/commit/f31586322ebeb0a3638be14502a5c03363ad7b89))
* Improve project metadata cache consistency (goharbor/harbor[#24139](https://github.com/container-registry/container-registry/issues/24139)) ([#1280](https://github.com/container-registry/container-registry/issues/1280)) ([a164357](https://github.com/container-registry/container-registry/commit/a164357ef2da2fcf3ee7b41fceacc43f978490d5))
* Keep credentials and secrets out of debug logs (goharbor/harbor[#23835](https://github.com/container-registry/container-registry/issues/23835)) ([#806](https://github.com/container-registry/container-registry/issues/806)) ([77f0220](https://github.com/container-registry/container-registry/commit/77f0220f8cb2cb7ef1406543e42830b0e1d4ce7e))
* make hostname and endpoint comparisons case-insensitive (goharbor/harbor[#23827](https://github.com/container-registry/container-registry/issues/23827), [#23842](https://github.com/container-registry/container-registry/issues/23842)) ([#1308](https://github.com/container-registry/container-registry/issues/1308)) ([418876f](https://github.com/container-registry/container-registry/commit/418876f2ad726f4710b66a43a3783fea7807bff1))
* portal: align robot account immutability label (goharbor/harbor[#24171](https://github.com/container-registry/container-registry/issues/24171)) ([#1277](https://github.com/container-registry/container-registry/issues/1277)) ([61a84f2](https://github.com/container-registry/container-registry/commit/61a84f234a1341da1a8904165d503e6930c0805a))
* Redact The Upload Location In Rejection Errors (goharbor/harbor[#24068](https://github.com/container-registry/container-registry/issues/24068)) ([#1426](https://github.com/container-registry/container-registry/issues/1426)) ([29985f0](https://github.com/container-registry/container-registry/commit/29985f0e29f14be71c8f5ae50ba0308a8fb7841d))
* refactor: Resolve every project role's permissions from the database (goharbor/harbor[#24029](https://github.com/container-registry/container-registry/issues/24029)) ([#1287](https://github.com/container-registry/container-registry/issues/1287)) ([c30c0b3](https://github.com/container-registry/container-registry/commit/c30c0b3134904eb34528da4e1000c675493c13be))
* refactor: sanitize connection details in logs and enhance error message formatting (goharbor/harbor[#23878](https://github.com/container-registry/container-registry/issues/23878)) ([6da7d9b](https://github.com/container-registry/container-registry/commit/6da7d9bb32ddf51aa2971889bfd89e9fbd1daa1d))
* refactor(p2p): improve HTTP client request logging and credential string formatting (goharbor/harbor[#23873](https://github.com/container-registry/container-registry/issues/23873)) ([8e47ad0](https://github.com/container-registry/container-registry/commit/8e47ad0714ddd13ae754351c980c9d29865da968))
* Refine utils function IsLocalPath (goharbor/harbor[#23756](https://github.com/container-registry/container-registry/issues/23756)) ([95e331a](https://github.com/container-registry/container-registry/commit/95e331ab0c09de84623edb60e7872be9302cf885))
* Remove broken documentation link from scanner alert (goharbor/harbor[#24574](https://github.com/container-registry/container-registry/issues/24574)) ([#1770](https://github.com/container-registry/container-registry/issues/1770)) ([8ab4752](https://github.com/container-registry/container-registry/commit/8ab47525e4555e705c685b3472dad9650c28d929))
* test: eliminate arbitrary sleep delays in artifact DAO and gtask pool tests (goharbor/harbor[#23778](https://github.com/container-registry/container-registry/issues/23778)) ([#729](https://github.com/container-registry/container-registry/issues/729)) ([5916927](https://github.com/container-registry/container-registry/commit/5916927be5788c4f9e428505bda0c4df15daed8c))


### Reverts

* Drop The Project-Admin Grant Guard ([#1137](https://github.com/container-registry/container-registry/issues/1137)) ([#1228](https://github.com/container-registry/container-registry/issues/1228)) ([e69e2c9](https://github.com/container-registry/container-registry/commit/e69e2c90342000c926ceb07acc5c7ef7aed27e4d))
* Drop The System Robot Project-Admin Grant Exemption ([#1212](https://github.com/container-registry/container-registry/issues/1212)) ([5ab2fb3](https://github.com/container-registry/container-registry/commit/5ab2fb3834b8163f52315b6459fa8d43539076a7))
* Durable Deletion Authority And Limit Developers To Reading Policies (Revert [#1164](https://github.com/container-registry/container-registry/issues/1164)) ([#1267](https://github.com/container-registry/container-registry/issues/1267)) ([f8625dd](https://github.com/container-registry/container-registry/commit/f8625ddf819c2b30074a73c7f6428e417eb14b21))
* fix(compose): Keep The Trivy Cache Off The 2 GB tmpfs ([#1879](https://github.com/container-registry/container-registry/issues/1879)) ([cc88b46](https://github.com/container-registry/container-registry/commit/cc88b46a4adb1a77d853a261c998dc52b41afbc7))


### Code Refactoring

* **middleware:** Move Accessory Creation Out Of The Handlers ([#1948](https://github.com/container-registry/container-registry/issues/1948)) ([8b74fd7](https://github.com/container-registry/container-registry/commit/8b74fd7eabdac880ede88e0f83ffb206335a863d))
* Rename Multi-format Artifacts To Package Repositories In Schema And Patch Series ([#1654](https://github.com/container-registry/container-registry/issues/1654)) ([af5be91](https://github.com/container-registry/container-registry/commit/af5be9167e9ad6b673c7d942eb262a45d188a0c4))
* Replace gorilla/mux in the unit test server helper ([#887](https://github.com/container-registry/container-registry/issues/887)) ([58de53c](https://github.com/container-registry/container-registry/commit/58de53cbab3f8cff1207cb1f8688775612c08c29))


### Documentation

* Add Release Statistics Instructions For .0 Releases ([#1734](https://github.com/container-registry/container-registry/issues/1734)) ([f5387ea](https://github.com/container-registry/container-registry/commit/f5387ea764ab7f1db0cc70e0ab4495b12eefc2db))
* Ask Contributors To Discuss Before Opening PRs ([#1634](https://github.com/container-registry/container-registry/issues/1634)) ([d34bbe1](https://github.com/container-registry/container-registry/commit/d34bbe181d8af9c17a4447a11b7e6bba848a7cb7))
* Clarify Preview Images And Security Reports In CONTRIBUTING ([#1635](https://github.com/container-registry/container-registry/issues/1635)) ([77e1ed6](https://github.com/container-registry/container-registry/commit/77e1ed6b7ec15edf678b0b1a170b51289fd9b0a5))
* **compose:** Describe The Move From Upstream Harbor ([#1837](https://github.com/container-registry/container-registry/issues/1837)) ([83ee5e3](https://github.com/container-registry/container-registry/commit/83ee5e31604296a1ba610d931b0b0d459cdc5a3a))
* **compose:** Describe The Recovery From A Dirty Database Version ([#1872](https://github.com/container-registry/container-registry/issues/1872)) ([34d78d3](https://github.com/container-registry/container-registry/commit/34d78d3a4fe311c7cf56b16e9661499fdef28d2e))
* **compose:** Fix The Quick Start Certificate And Config Steps ([#1719](https://github.com/container-registry/container-registry/issues/1719)) ([01ea059](https://github.com/container-registry/container-registry/commit/01ea059e12e1a4e79c9dcc92969cfd504bf21f67))
* **compose:** Mount The Private CA On The Trivy Adapter ([#1667](https://github.com/container-registry/container-registry/issues/1667)) ([bced520](https://github.com/container-registry/container-registry/commit/bced5201b25258487fcde31dbbd89bdee71693f7))
* Correct The Security Hub Dashboard Request Count ([#1853](https://github.com/container-registry/container-registry/issues/1853)) ([f91457b](https://github.com/container-registry/container-registry/commit/f91457b1a831b4af6072dee3a7763125dee4597c))
* Fix Spelling In The Adopters Archive ([#1710](https://github.com/container-registry/container-registry/issues/1710)) ([9cd8bd3](https://github.com/container-registry/container-registry/commit/9cd8bd3b872a46ae42df157c357fc70b25064509))
* Position 8gcr As A Harbor Distribution ([#1633](https://github.com/container-registry/container-registry/issues/1633)) ([2847c35](https://github.com/container-registry/container-registry/commit/2847c354203c95ec731eb369f4c1953f0e1faeae))
* Rename harbor-next To 8gcr ([#1549](https://github.com/container-registry/container-registry/issues/1549)) ([84a3e8e](https://github.com/container-registry/container-registry/commit/84a3e8e05d34c54373944424488b42f717218d51))

## [2.17.0](https://github.com/container-registry/container-registry/compare/v2.16.0...v2.17.0) (2027-01-01)


### Features

* Allow Editing And Deleting Built-In Roles Except Project Admin ([#1563](https://github.com/container-registry/container-registry/issues/1563)) ([152552d](https://github.com/container-registry/container-registry/commit/152552d662c90938db018b64f77f111b330384f5))
* **chart:** Add Harbor Security Hub Grafana Dashboards ([#1483](https://github.com/container-registry/container-registry/issues/1483)) ([fee0cf4](https://github.com/container-registry/container-registry/commit/fee0cf428a5af4710bac4274d34a61e7f32c0a2a))
* **chart:** Add Opt-In harbor-scanner-trivy Subchart Mode For The Trivy Adapter ([#1565](https://github.com/container-registry/container-registry/issues/1565)) ([b91b87f](https://github.com/container-registry/container-registry/commit/b91b87f07fef1395317a683556b6c5aa79779e96))
* **db:** Add The Claim Rule Match Schema To harbor_next.sql ([#1690](https://github.com/container-registry/container-registry/issues/1690)) ([08aec43](https://github.com/container-registry/container-registry/commit/08aec439dce4b986808a20dbc1df0f1c2426052e))
* **db:** Add The Linked Project Schema To harbor_next.sql ([#1692](https://github.com/container-registry/container-registry/issues/1692)) ([4249299](https://github.com/container-registry/container-registry/commit/4249299a6635176f0868197485534401c7879481))
* **db:** Drop The Project Group Schema And Rename The Package Repositories Switch ([#1691](https://github.com/container-registry/container-registry/issues/1691)) ([c52c109](https://github.com/container-registry/container-registry/commit/c52c109daa7ad86f4143bae696ba3e19023c3669))
* Group Commercial Features Under Their Own Heading ([#1547](https://github.com/container-registry/container-registry/issues/1547)) ([7265ebe](https://github.com/container-registry/container-registry/commit/7265ebef2b9471392dd228fbfa5b746eb9db0fe1))
* Keep OpenPGP Signing Keys On A Registry Endpoint ([#1778](https://github.com/container-registry/container-registry/issues/1778)) ([d57f376](https://github.com/container-registry/container-registry/commit/d57f3764c32eec2485271b256b98510722ba472f))
* Name The Index A Platform Manifest Was Pulled Through ([#1763](https://github.com/container-registry/container-registry/issues/1763)) ([a41efd8](https://github.com/container-registry/container-registry/commit/a41efd89f0e2b28ebd1953bfac2345846032447d))
* **portal:** Add A Feedback Link To The Sidebar ([#1899](https://github.com/container-registry/container-registry/issues/1899)) ([d2242e7](https://github.com/container-registry/container-registry/commit/d2242e76acc65a536c76adec0aff72bb2122e680))
* **portal:** Add What's New And Documentation Links To The Sidebar ([#1900](https://github.com/container-registry/container-registry/issues/1900)) ([4bdd09d](https://github.com/container-registry/container-registry/commit/4bdd09d8e03f89f08a0e94d2b1ba493eba17e1ee))
* **proxy:** Serve Checked Tags And Remembered Misses Without Asking Upstream ([#1601](https://github.com/container-registry/container-registry/issues/1601)) ([93986c7](https://github.com/container-registry/container-registry/commit/93986c71e531c1aec173433afc12f5283f351d2b))
* Replace Registryctl With A Distribution Patch ([#1410](https://github.com/container-registry/container-registry/issues/1410)) ([281c470](https://github.com/container-registry/container-registry/commit/281c470fd69fc166033cb1538fa910ac7eda6a89))
* Require A New Admin Password While The Default Is Set ([#1901](https://github.com/container-registry/container-registry/issues/1901)) ([0d5fbbc](https://github.com/container-registry/container-registry/commit/0d5fbbcf7a36bf7c1a5fcbdf4477a59561b4adde))
* Upgrade PostgreSQL 18 Data To 19 On Start ([#1548](https://github.com/container-registry/container-registry/issues/1548)) ([43a4a67](https://github.com/container-registry/container-registry/commit/43a4a67e62d545f63910bdd1a10eaf3a74d49fb7))
* Use PostgreSQL 19 ([#1534](https://github.com/container-registry/container-registry/issues/1534)) ([d8118e1](https://github.com/container-registry/container-registry/commit/d8118e1a245c6e617d7239e37f760a1c58280ee4))


### Bug Fixes

* **accessory:** Recognise Buildx Provenance As An Attestation ([#1892](https://github.com/container-registry/container-registry/issues/1892)) ([06e2459](https://github.com/container-registry/container-registry/commit/06e245968e7d3e2b3db0a95eedd6479c6415f240))
* Answer The Tab Icon Paths Through The API ([#1658](https://github.com/container-registry/container-registry/issues/1658)) ([991b8f6](https://github.com/container-registry/container-registry/commit/991b8f63164512eae75d22a8195f33670de32086))
* **artifact:** Copy Missing Attestations When The Image Already Exists ([#1891](https://github.com/container-registry/container-registry/issues/1891)) ([a18ac96](https://github.com/container-registry/container-registry/commit/a18ac96e414b514360899bf6c4b213e60fee4da6))
* **artifact:** Hold The Repository Until A Push Commits ([#1964](https://github.com/container-registry/container-registry/issues/1964)) ([b3871d9](https://github.com/container-registry/container-registry/commit/b3871d9559cbcce7a4a907d705bc44b2a5817aa7))
* **artifact:** Link All Layers When Copying An Image ([#1963](https://github.com/container-registry/container-registry/issues/1963)) ([cf915c6](https://github.com/container-registry/container-registry/commit/cf915c618c4af046767ac0d15ddb253fa27e24d9))
* **artifact:** page the artifact iterator by ID instead of OFFSET ([#1711](https://github.com/container-registry/container-registry/issues/1711)) ([9d62ae1](https://github.com/container-registry/container-registry/commit/9d62ae1c8bd245b64f044264c3ad4671a0e4f20b))
* **artifact:** Store Artifact JSON Columns Without HTML Escaping ([#1970](https://github.com/container-registry/container-registry/issues/1970)) ([9414ec8](https://github.com/container-registry/container-registry/commit/9414ec86b39c17a0d6acd9aeb88f265e52d58bf7))
* Audit A Multi-Arch Pull Once And Keep Its Tag ([#1553](https://github.com/container-registry/container-registry/issues/1553)) ([4fdcd92](https://github.com/container-registry/container-registry/commit/4fdcd92bdf1330e088fa1fa582b66ea6cb94020d))
* Audit Each Scan As One Row ([#1556](https://github.com/container-registry/container-registry/issues/1556)) ([03d2cef](https://github.com/container-registry/container-registry/commit/03d2cefdf281cf31db1b7174449ec8368633a8c7))
* Audit Every Platform Manifest Pull After Its Index ([#1762](https://github.com/container-registry/container-registry/issues/1762)) ([37a2d5a](https://github.com/container-registry/container-registry/commit/37a2d5a27ff4f33fea232a72a111d343c79983ce))
* **blob:** Bound The Touch Skip To A Short Staleness Window ([#1569](https://github.com/container-registry/container-registry/issues/1569)) ([008ff69](https://github.com/container-registry/container-registry/commit/008ff698505e7c904bbb925822514e39a9b8d08f))
* **blob:** Keep A Shared Layer When Another Image Is Deleted During A Push ([#1955](https://github.com/container-registry/container-registry/issues/1955)) ([616a56f](https://github.com/container-registry/container-registry/commit/616a56f2d6b7f43d4c34e0fd476dca203be2b110))
* Bump Distribution To v3.1.4 ([#1733](https://github.com/container-registry/container-registry/issues/1733)) ([8a897d0](https://github.com/container-registry/container-registry/commit/8a897d0abc6f1a91e14b412fbee534b29afce82b))
* Bump Distribution To v3.1.5 ([#1808](https://github.com/container-registry/container-registry/issues/1808)) ([3e6e22d](https://github.com/container-registry/container-registry/commit/3e6e22d1fc05d650d85e83707a120862989f5afb))
* Carry Audit Description Facts As Typed Fields ([#1740](https://github.com/container-registry/container-registry/issues/1740)) ([d12c1fd](https://github.com/container-registry/container-registry/commit/d12c1fdc120081063b8d9ade17c218a0ff9d7031))
* Carry Configuration Change Audit Facts ([#1744](https://github.com/container-registry/container-registry/issues/1744)) ([b38145d](https://github.com/container-registry/container-registry/commit/b38145daa643d1ae5c286e6484cea09f5e5e255d))
* Carry Member And Feature Audit Facts ([#1743](https://github.com/container-registry/container-registry/issues/1743)) ([7a21a14](https://github.com/container-registry/container-registry/commit/7a21a1421eafee6a8292e59402d23997a95b48dc))
* Carry Project, Repository, Tag, Robot And Scan Audit Facts ([#1741](https://github.com/container-registry/container-registry/issues/1741)) ([77d6a03](https://github.com/container-registry/container-registry/commit/77d6a0327db9799a4f10b6092cddce77305adfbd))
* Carry User, Role And Project Update Audit Facts ([#1742](https://github.com/container-registry/container-registry/issues/1742)) ([8d47a92](https://github.com/container-registry/container-registry/commit/8d47a9224477b61a3460b77f91b8d861787a335e))
* Compile Audit Resolver Patterns Once ([#1558](https://github.com/container-registry/container-registry/issues/1558)) ([2678b2e](https://github.com/container-registry/container-registry/commit/2678b2e7afddd8e29f1346d4bcf03a8221356e41))
* **compose:** Keep Temporary Files Of Large Uploads On Disk ([#1918](https://github.com/container-registry/container-registry/issues/1918)) ([5e24425](https://github.com/container-registry/container-registry/commit/5e24425954c58efad0847325aa516edafcda171f))
* **compose:** Keep The Trivy Cache Off The 2 GB tmpfs ([#1835](https://github.com/container-registry/container-registry/issues/1835)) ([d8a947f](https://github.com/container-registry/container-registry/commit/d8a947f618a1bbea633de0f58c3fd1e07f7e2a4a))
* **compose:** Keep The Trivy Cache Off The 2 GB tmpfs ([#1977](https://github.com/container-registry/container-registry/issues/1977)) ([957e0e4](https://github.com/container-registry/container-registry/commit/957e0e467bce06973b4a06f6d39573d5a30e8b24))
* **compose:** Leave No Unused Volume Behind After The Spool Init Container ([#1938](https://github.com/container-registry/container-registry/issues/1938)) ([e505dd7](https://github.com/container-registry/container-registry/commit/e505dd70bdfb0d433e26220707b812bcce9926c2))
* **compose:** Log A Leftover HARBOR_ALLOW_PRIVATE_NETWORK_ACCESS ([#1870](https://github.com/container-registry/container-registry/issues/1870)) ([59f12a5](https://github.com/container-registry/container-registry/commit/59f12a5bbd389727eb2d8f780f2fe335187f0c25))
* **compose:** Restart The Portal When Core Is Recreated ([#1868](https://github.com/container-registry/container-registry/issues/1868)) ([bcbe010](https://github.com/container-registry/container-registry/commit/bcbe0101031ab40383d3f99914ae2b60c3192cc4))
* **compose:** Route /pkg/ To Core In The Portal Proxy ([#1706](https://github.com/container-registry/container-registry/issues/1706)) ([fed9957](https://github.com/container-registry/container-registry/commit/fed9957a545538af7561488f9677aa826e93a266))
* **config:** Pass A Switch Set By Variable On Core To Jobservice ([#1956](https://github.com/container-registry/container-registry/issues/1956)) ([a36c98d](https://github.com/container-registry/container-registry/commit/a36c98dc0b103c130e3985665b83c0eaa64e84eb))
* **db:** Drop Empty Legacy Package Tables After A 2.16 Rollback ([#1661](https://github.com/container-registry/container-registry/issues/1661)) ([e7743d1](https://github.com/container-registry/container-registry/commit/e7743d10722f7e6b70a7c16fac99f634d524afd1))
* Delete SBOM And Signature Accessories With Their Image In Garbage Collection ([#1904](https://github.com/container-registry/container-registry/issues/1904)) ([783ce28](https://github.com/container-registry/container-registry/commit/783ce280ae85674d0f42ba7221198a5556e3e90c))
* Describe Each Audit Log Entry In One Sentence ([#1550](https://github.com/container-registry/container-registry/issues/1550)) ([1869b7b](https://github.com/container-registry/container-registry/commit/1869b7bca33ec8a70b0decbcf0c53630386d583d))
* **gc:** Keep The Time Window In Timezones East Of UTC ([#1860](https://github.com/container-registry/container-registry/issues/1860)) ([bb5c502](https://github.com/container-registry/container-registry/commit/bb5c502b8a352d451c39b92ccabc8fead28f40d4))
* Give Every Concurrent Pull The Tag Its HEAD Resolved ([#1765](https://github.com/container-registry/container-registry/issues/1765)) ([bfe8085](https://github.com/container-registry/container-registry/commit/bfe80859af439055e13cd6225557b9cb4d59a343))
* Harden Migrator DSN Parsing And Bound Authoritative Schema Locking ([#1559](https://github.com/container-registry/container-registry/issues/1559)) ([76724d4](https://github.com/container-registry/container-registry/commit/76724d4f847e47aafe30971499124b71350aa3bd)), refs [#743](https://github.com/container-registry/container-registry/issues/743) [#745](https://github.com/container-registry/container-registry/issues/745)
* Keep A Plus Sign In The q Query Parameter ([#1800](https://github.com/container-registry/container-registry/issues/1800)) ([dcccdbe](https://github.com/container-registry/container-registry/commit/dcccdbeaadd616d3a947e4099891fe3c7cf0ca08))
* Keep Go Default CA Directories In SSL_CERT_DIR ([#1665](https://github.com/container-registry/container-registry/issues/1665)) ([e3ab2bb](https://github.com/container-registry/container-registry/commit/e3ab2bb921670eb42cb327c237aab4dc558e3169))
* Let Tag Events Be Switched Off And Purged In The Audit Log ([#1557](https://github.com/container-registry/container-registry/issues/1557)) ([95a3d65](https://github.com/container-registry/container-registry/commit/95a3d650f7981b99d2deb96024e163ab16616d4d))
* Mark Webhook Executions As Error When The Job Cannot Be Submitted ([#1458](https://github.com/container-registry/container-registry/issues/1458)) ([d2aa8db](https://github.com/container-registry/container-registry/commit/d2aa8db986655560d03d47cd0c856f01b3a89fc8))
* Mask The Deleted User Where They Are The Audit Log Target ([#1771](https://github.com/container-registry/container-registry/issues/1771)) ([4b207f3](https://github.com/container-registry/container-registry/commit/4b207f337603de5be14ea1fb6aea6f21d549d463))
* Name The SBOM In The Audit Row Of An SBOM Generation ([#1914](https://github.com/container-registry/container-registry/issues/1914)) ([19a0b92](https://github.com/container-registry/container-registry/commit/19a0b92466c0be81388df672546f4562dea259d8))
* **network:** Remove HARBOR_ALLOW_PRIVATE_NETWORK_ACCESS ([#1537](https://github.com/container-registry/container-registry/issues/1537)) ([56b1023](https://github.com/container-registry/container-registry/commit/56b102314398064f11679b02a61f679bc164fb41))
* **oidc:** Follow The OAuth And OIDC Refresh Rules For CLI Secrets ([#1562](https://github.com/container-registry/container-registry/issues/1562)) ([6ca672d](https://github.com/container-registry/container-registry/commit/6ca672dfb7150c3f09583578480b7060b4da8f0c))
* Permit Package Registry Types For Proxy Cache By Default ([#1930](https://github.com/container-registry/container-registry/issues/1930)) ([3953d89](https://github.com/container-registry/container-registry/commit/3953d895371fd3d2d6044323555efa6d2b7f035c))
* **portal:** Deselect A Scanned Artifact Without SBOM Or Accessories ([#1944](https://github.com/container-registry/container-registry/issues/1944)) ([5652a9c](https://github.com/container-registry/container-registry/commit/5652a9c255264e6e40818df394b33c20eb62f7a3))
* **portal:** Guide First Push From The Empty Repository List ([#1492](https://github.com/container-registry/container-registry/issues/1492)) ([2b8f98e](https://github.com/container-registry/container-registry/commit/2b8f98ea10b7981520ca0502374cadc01687542d))
* **portal:** Hide The Copy Box When There Is Nothing To Copy ([#1920](https://github.com/container-registry/container-registry/issues/1920)) ([7c052a0](https://github.com/container-registry/container-registry/commit/7c052a034408c8a75a1a53d3ef66da4b799112c8))
* **portal:** Keep The Push Commands In View ([#1941](https://github.com/container-registry/container-registry/issues/1941)) ([0ffcbaa](https://github.com/container-registry/container-registry/commit/0ffcbaa4184b915ecaf07da409ce36e716db50df))
* **portal:** List Project Roles From Most To Fewest Rights ([#1942](https://github.com/container-registry/container-registry/issues/1942)) ([55ba5fa](https://github.com/container-registry/container-registry/commit/55ba5fa5b638bf040aee1973f27d5459243c4d30))
* **portal:** Show Failed And Stopped Scans In The Empty Vulnerabilities Tab ([#1915](https://github.com/container-registry/container-registry/issues/1915)) ([b7e55b5](https://github.com/container-registry/container-registry/commit/b7e55b536dd859ee5273b19b8c6139b6c8183481))
* **portal:** Show Proxy Cache Settings Only To System Admins ([#1501](https://github.com/container-registry/container-registry/issues/1501)) ([6b06dc9](https://github.com/container-registry/container-registry/commit/6b06dc92235df3e556e76aa5fc33f7380bdc76f5))
* **portal:** Show Push Commands In A Dialog With Format Tabs ([#1491](https://github.com/container-registry/container-registry/issues/1491)) ([fc07c36](https://github.com/container-registry/container-registry/commit/fc07c36b4192f8ad6af44df1d6295742916a2ab9))
* **portal:** Stop Listing Registries For Project Admins On Project Configuration ([#1489](https://github.com/container-registry/container-registry/issues/1489)) ([a7b5ebc](https://github.com/container-registry/container-registry/commit/a7b5ebcc405382666af47caebc505f1782592e20))
* **portal:** Wrap The Format Buttons On An Empty Project Page ([#1940](https://github.com/container-registry/container-registry/issues/1940)) ([50c1639](https://github.com/container-registry/container-registry/commit/50c1639745eba6628f3200dab550abf9bca3820e))
* **proxy:** Answer 503 When The Upstream Fails On An Uncached Blob ([#1958](https://github.com/container-registry/container-registry/issues/1958)) ([3705053](https://github.com/container-registry/container-registry/commit/3705053d8c0a259acaa5e613188fcca0f55c46cd))
* **proxy:** Answer 503 When The Upstream Fails On An Uncached Manifest ([#1959](https://github.com/container-registry/container-registry/issues/1959)) ([fab9912](https://github.com/container-registry/container-registry/commit/fab99121751ed0ffd8639da23d3d0c396fc8d7a6))
* **proxy:** Answer 503 When The Upstream Refuses The Login On Layers ([#1973](https://github.com/container-registry/container-registry/issues/1973)) ([f12c5ad](https://github.com/container-registry/container-registry/commit/f12c5ad59cd99434dc89f8ccc3fbdd35e062953d))
* **proxy:** Answer 503 When The Upstream Refuses The Login On Referrers ([#1972](https://github.com/container-registry/container-registry/issues/1972)) ([8b1f42a](https://github.com/container-registry/container-registry/commit/8b1f42aab060a419ea2f2f61e02143b26800d8c2))
* **proxy:** Ask The Upstream On HEAD For An Uncached Blob ([#1969](https://github.com/container-registry/container-registry/issues/1969)) ([e1470f1](https://github.com/container-registry/container-registry/commit/e1470f122f016f6fb20675cdb686c8ddaf6eb63a))
* **proxy:** Ask Upstream Again After A Cached Index Is Deleted ([#1875](https://github.com/container-registry/container-registry/issues/1875)) ([6e5794a](https://github.com/container-registry/container-registry/commit/6e5794a060afc949fe473589d8663cd7396b1d64))
* **proxy:** Keep A Tag On The Upstream Digest When An Older Fill Finishes Last ([#1673](https://github.com/container-registry/container-registry/issues/1673)) ([5cf4664](https://github.com/container-registry/container-registry/commit/5cf4664628810c5f901fad76e1121f5c7b5a5890))
* **proxy:** Keep The Newer Answer When Two Tag Checks Overlap ([#1849](https://github.com/container-registry/container-registry/issues/1849)) ([24349df](https://github.com/container-registry/container-registry/commit/24349df81025932a86287e56b3f0e4cb5608d2b2))
* **proxy:** Let A Push To A Proxy Project Reach Its Refusal ([#1983](https://github.com/container-registry/container-registry/issues/1983)) ([4a3dc14](https://github.com/container-registry/container-registry/commit/4a3dc1413cfc1a625febe4de3355059b15599389))
* **proxy:** List Referrers When The Upstream Has No Referrers API ([#1954](https://github.com/container-registry/container-registry/issues/1954)) ([7bb70d9](https://github.com/container-registry/container-registry/commit/7bb70d9d5dd7c6987035adddb10466477c593fb6))
* **proxy:** Pass On 429 And Answer 503 When The Upstream Fails On Referrers ([#1971](https://github.com/container-registry/container-registry/issues/1971)) ([ebc7089](https://github.com/container-registry/container-registry/commit/ebc70892b2d355fe2576337c8c48a58e60423b53))
* **proxy:** Pass On Retry-After When The Upstream Limits Requests ([#1947](https://github.com/container-registry/container-registry/issues/1947)) ([6c40bd4](https://github.com/container-registry/container-registry/commit/6c40bd4c67a7ff3383d67113092a65a520519a52))
* **proxy:** Pass Range To The Upstream For Uncached Blobs ([#1949](https://github.com/container-registry/container-registry/issues/1949)) ([d67b297](https://github.com/container-registry/container-registry/commit/d67b297a6b23d86edf0ff83a313c66e76e1746e4))
* **proxy:** Report The Manifest Size Of Local Referrers ([#1946](https://github.com/container-registry/container-registry/issues/1946)) ([bf622f7](https://github.com/container-registry/container-registry/commit/bf622f799fc0bf79863963402209ed3c87713615))
* **proxy:** Send Blobs When The Upstream Gives No Content-Length ([#1961](https://github.com/container-registry/container-registry/issues/1961)) ([c724aef](https://github.com/container-registry/container-registry/commit/c724aefdb0d9a168055023c9400e8f5f873097a5))
* **proxy:** Share One Client Per Upstream Registry ([#1966](https://github.com/container-registry/container-registry/issues/1966)) ([fe1330b](https://github.com/container-registry/container-registry/commit/fe1330bd8845fc26d6ac5a65273b94b111e2614b))
* **proxy:** Tag A Cached Index When It Is Pulled By Tag ([#1653](https://github.com/container-registry/container-registry/issues/1653)) ([673a306](https://github.com/container-registry/container-registry/commit/673a306a10d86568f63c6d7484396508400c7b73))
* **quota:** Let The Database Enforce The Detached Rollback Deadline ([#1570](https://github.com/container-registry/container-registry/issues/1570)) ([dff4557](https://github.com/container-registry/container-registry/commit/dff4557e351d49e32395ced3df7fbee899a73e3b))
* Raise Postgres max_connections In The Compose Deployment ([#1561](https://github.com/container-registry/container-registry/issues/1561)) ([a2f14be](https://github.com/container-registry/container-registry/commit/a2f14bea2beef153919f4b9950ed99dcf63cf7dd)), refs [#1461](https://github.com/container-registry/container-registry/issues/1461)
* **rbac:** Keep A Project Robot's Permissions When Another Project Is Checked First ([#1974](https://github.com/container-registry/container-registry/issues/1974)) ([04db05a](https://github.com/container-registry/container-registry/commit/04db05a60b6057b71898f8084fdd2c11b0d5c17f))
* Read The Cgroup V1 Memory Limit From The Process's Own Cgroup ([#1674](https://github.com/container-registry/container-registry/issues/1674)) ([a640086](https://github.com/container-registry/container-registry/commit/a640086095436452c8e9c4ccbd47962a8a9e6152))
* **registry:** Refuse Signing Keys That Name A Private Key Block ([#1921](https://github.com/container-registry/container-registry/issues/1921)) ([49180e4](https://github.com/container-registry/container-registry/commit/49180e4cd763a30f46a78f4baf8b9e1e20e3c77f))
* **registry:** Resolve Data Race In The Registry Authorizer ([#1957](https://github.com/container-registry/container-registry/issues/1957)) ([4bfeaa9](https://github.com/container-registry/container-registry/commit/4bfeaa9b0ff874b6ada7c141481badc45e567ed1))
* **registry:** Retry Once When A Cached Upstream Token Is Refused ([#1965](https://github.com/container-registry/container-registry/issues/1965)) ([7495956](https://github.com/container-registry/container-registry/commit/74959568367a21bc330615aabc86a169b8e55c5c))
* **registry:** Reuse Upstream Tokens Without Expiry Fields ([#1953](https://github.com/container-registry/container-registry/issues/1953)) ([d0e285a](https://github.com/container-registry/container-registry/commit/d0e285a71e68171813060883fe60d888c138c98d))
* **registry:** Stop Cutting Slow Blob Pulls After 30 Minutes ([#1960](https://github.com/container-registry/container-registry/issues/1960)) ([02a6db4](https://github.com/container-registry/container-registry/commit/02a6db430de267846d2b7703e834f9c5e41cba92))
* **repository:** Lock The Repository Before Listing Its Artifacts On Delete ([#1943](https://github.com/container-registry/container-registry/issues/1943)) ([2b5f822](https://github.com/container-registry/container-registry/commit/2b5f822a0a8d7db4b830efd2054dc48601c5b52f))
* **retention:** Return 400 When The Policy Has No Scope Or Trigger ([#1890](https://github.com/container-registry/container-registry/issues/1890)) ([3d7b580](https://github.com/container-registry/container-registry/commit/3d7b580ce32e197d575d9f4540ce81d916e91559))
* Return 503 Instead Of 401 When The Registry Auth Check Cannot Reach The Database ([#1459](https://github.com/container-registry/container-registry/issues/1459)) ([5b69dd9](https://github.com/container-registry/container-registry/commit/5b69dd93e526c0a4caaf843716a01bbb95dc0319))
* Return No Scan Report When Nothing Is Scannable ([#1746](https://github.com/container-registry/container-registry/issues/1746)) ([9300041](https://github.com/container-registry/container-registry/commit/930004145d96df85c8855da72dff27895150a7b0))
* Run One Proxy-Cache Manifest Fill Per Manifest ([#1468](https://github.com/container-registry/container-registry/issues/1468)) ([42c8881](https://github.com/container-registry/container-registry/commit/42c88819a4a703d066276168cc24cc400ab4ca7d))
* **scan:** Parse The Vulnerability Report Once During Conversion ([#1568](https://github.com/container-registry/container-registry/issues/1568)) ([6057024](https://github.com/container-registry/container-registry/commit/605702444883507ffb4f12464863912f65240564))
* **scan:** Submit SBOM Jobs After The Transaction Commits ([#1951](https://github.com/container-registry/container-registry/issues/1951)) ([9d4a13f](https://github.com/container-registry/container-registry/commit/9d4a13fbd8a32d34384f220fd8e33f484c3e2885))
* **scan:** Submit Vulnerability Scan Jobs After The Transaction Commits ([#1945](https://github.com/container-registry/container-registry/issues/1945)) ([523277f](https://github.com/container-registry/container-registry/commit/523277f4d8b64c6e60766fdc544079b343a84f32))
* **scan:** Use The Manifest Size For The SBOM Subject ([#1950](https://github.com/container-registry/container-registry/issues/1950)) ([4b3d033](https://github.com/container-registry/container-registry/commit/4b3d03311ce8d4482f8235c17dbed93519a2596b))
* Serve Cached Referrers When The Proxy Upstream Is Unhealthy ([#1456](https://github.com/container-registry/container-registry/issues/1456)) ([e3959a2](https://github.com/container-registry/container-registry/commit/e3959a2058b626bef14e65bcff7812d614685bdf))
* Set The Go Memory Limit From The Container Memory Limit ([#1587](https://github.com/container-registry/container-registry/issues/1587)) ([3c74aef](https://github.com/container-registry/container-registry/commit/3c74aef0baea5d1d15ae4cd6f035dd768cb83311))
* Show Old And New Values In Configuration Audit Entries ([#1551](https://github.com/container-registry/container-registry/issues/1551)) ([3cad5ac](https://github.com/container-registry/container-registry/commit/3cad5ac9cf06bd926b32ffb67541febec629eb25))
* Skip A Locked Repository Row When Bumping Its update_time ([#1466](https://github.com/container-registry/container-registry/issues/1466)) ([a066acc](https://github.com/container-registry/container-registry/commit/a066acc3aec6a6f5ed142812f3c0235464a31d05))
* Stabilize Security Hub Vulnerability Paging And Skip Redundant Counts ([#1535](https://github.com/container-registry/container-registry/issues/1535)) ([cdda590](https://github.com/container-registry/container-registry/commit/cdda59065e69e724b88440200ac194f60cbb0a0c))
* Store The Audit Client Address Without Its Port ([#1552](https://github.com/container-registry/container-registry/issues/1552)) ([d036a71](https://github.com/container-registry/container-registry/commit/d036a713bb8426c18dd26d55459e5f6b6f9d1eb0))
* **systemartifact:** Keep Exports For 24 Hours In Timezones East Of UTC ([#1866](https://github.com/container-registry/container-registry/issues/1866)) ([adf2281](https://github.com/container-registry/container-registry/commit/adf2281698470b353c95256c63cb0fa763c02f98))
* Trust Mounted CA Certificates In Scratch Images ([#1626](https://github.com/container-registry/container-registry/issues/1626)) ([f77eeae](https://github.com/container-registry/container-registry/commit/f77eeaebf8744e197370fe28f90987454037aa16))
* Trust The goharbor Chart's Internal TLS CA In The Images ([#1990](https://github.com/container-registry/container-registry/issues/1990)) ([02d948f](https://github.com/container-registry/container-registry/commit/02d948ffaeba5cde3118591cad3a4bc507a53ec9))
* Update Distribution To v3.1.3 And Refresh Registry Patches ([#1712](https://github.com/container-registry/container-registry/issues/1712)) ([3c23621](https://github.com/container-registry/container-registry/commit/3c23621f33d93a1a23d004e1f962d25361582423))
* **user:** Handle Unauthenticated Requests In matchUserID ([#1912](https://github.com/container-registry/container-registry/issues/1912)) ([45d6ace](https://github.com/container-registry/container-registry/commit/45d6acea88727ce10894780a319615c302cada8a))


### Upstream

* Archive ADDOPTERS and point to the community page only (goharbor/harbor[#24221](https://github.com/container-registry/container-registry/issues/24221)) ([#1332](https://github.com/container-registry/container-registry/issues/1332)) ([1717638](https://github.com/container-registry/container-registry/commit/17176385042db955be6483510c3a8d258c8ce9eb))
* docs: fix typos (goharbor/harbor[#24438](https://github.com/container-registry/container-registry/issues/24438)) ([#1518](https://github.com/container-registry/container-registry/issues/1518)) ([b90e921](https://github.com/container-registry/container-registry/commit/b90e9217d189d0c1edc4a9b716a797c22fe1e04c))
* enhance: refresh user state for active sessions (goharbor/harbor[#24315](https://github.com/container-registry/container-registry/issues/24315)) ([#1874](https://github.com/container-registry/container-registry/issues/1874)) ([63187e1](https://github.com/container-registry/container-registry/commit/63187e15cfa28481b3bf3025d0175fea539310d6))
* fix(i18n): correct wrong Korean labels (goharbor/harbor[#24483](https://github.com/container-registry/container-registry/issues/24483)) ([#1597](https://github.com/container-registry/container-registry/issues/1597)) ([deb790a](https://github.com/container-registry/container-registry/commit/deb790a7ca83a41a69eb798135f8dc01aa1bd498))
* fix(i18n): fix broken placeholders in Korean translation (goharbor/harbor[#24482](https://github.com/container-registry/container-registry/issues/24482)) ([#1596](https://github.com/container-registry/container-registry/issues/1596)) ([af28587](https://github.com/container-registry/container-registry/commit/af28587e45ed3590109baead42a99487d8e258f2))
* fix(i18n): translate Korean strings still shown in English (goharbor/harbor[#24488](https://github.com/container-registry/container-registry/issues/24488)) ([#1615](https://github.com/container-registry/container-registry/issues/1615)) ([c26ca49](https://github.com/container-registry/container-registry/commit/c26ca49d709a61e3689c340e994ed74400e24e92))
* fix(portal): preserve role list sorting after refresh (goharbor/harbor[#24485](https://github.com/container-registry/container-registry/issues/24485)) ([#1737](https://github.com/container-registry/container-registry/issues/1737)) ([7a49d69](https://github.com/container-registry/container-registry/commit/7a49d690b2a25093bdec343dd88e7d9bb5ae541b))
* fix(replication): ignore 401 when listing labels of a Harbor registry (goharbor/harbor[#24357](https://github.com/container-registry/container-registry/issues/24357)) ([#1471](https://github.com/container-registry/container-registry/issues/1471)) ([28b3ef5](https://github.com/container-registry/container-registry/commit/28b3ef57e25daefdfa8354495cf2b713a61484b1))
* Remove broken documentation link from scanner alert (goharbor/harbor[#24574](https://github.com/container-registry/container-registry/issues/24574)) ([#1770](https://github.com/container-registry/container-registry/issues/1770)) ([8ab4752](https://github.com/container-registry/container-registry/commit/8ab47525e4555e705c685b3472dad9650c28d929))


### Reverts

* fix(compose): Keep The Trivy Cache Off The 2 GB tmpfs ([#1879](https://github.com/container-registry/container-registry/issues/1879)) ([cc88b46](https://github.com/container-registry/container-registry/commit/cc88b46a4adb1a77d853a261c998dc52b41afbc7))


### Code Refactoring

* **middleware:** Move Accessory Creation Out Of The Handlers ([#1948](https://github.com/container-registry/container-registry/issues/1948)) ([8b74fd7](https://github.com/container-registry/container-registry/commit/8b74fd7eabdac880ede88e0f83ffb206335a863d))
* Rename Multi-format Artifacts To Package Repositories In Schema And Patch Series ([#1654](https://github.com/container-registry/container-registry/issues/1654)) ([af5be91](https://github.com/container-registry/container-registry/commit/af5be9167e9ad6b673c7d942eb262a45d188a0c4))
* Replace gorilla/mux in the unit test server helper ([#887](https://github.com/container-registry/container-registry/issues/887)) ([58de53c](https://github.com/container-registry/container-registry/commit/58de53cbab3f8cff1207cb1f8688775612c08c29))


### Documentation

* Add Release Statistics Instructions For .0 Releases ([#1734](https://github.com/container-registry/container-registry/issues/1734)) ([f5387ea](https://github.com/container-registry/container-registry/commit/f5387ea764ab7f1db0cc70e0ab4495b12eefc2db))
* Ask Contributors To Discuss Before Opening PRs ([#1634](https://github.com/container-registry/container-registry/issues/1634)) ([d34bbe1](https://github.com/container-registry/container-registry/commit/d34bbe181d8af9c17a4447a11b7e6bba848a7cb7))
* Clarify Preview Images And Security Reports In CONTRIBUTING ([#1635](https://github.com/container-registry/container-registry/issues/1635)) ([77e1ed6](https://github.com/container-registry/container-registry/commit/77e1ed6b7ec15edf678b0b1a170b51289fd9b0a5))
* **compose:** Describe The Move From Upstream Harbor ([#1837](https://github.com/container-registry/container-registry/issues/1837)) ([83ee5e3](https://github.com/container-registry/container-registry/commit/83ee5e31604296a1ba610d931b0b0d459cdc5a3a))
* **compose:** Describe The Recovery From A Dirty Database Version ([#1872](https://github.com/container-registry/container-registry/issues/1872)) ([34d78d3](https://github.com/container-registry/container-registry/commit/34d78d3a4fe311c7cf56b16e9661499fdef28d2e))
* **compose:** Fix The Quick Start Certificate And Config Steps ([#1719](https://github.com/container-registry/container-registry/issues/1719)) ([01ea059](https://github.com/container-registry/container-registry/commit/01ea059e12e1a4e79c9dcc92969cfd504bf21f67))
* **compose:** Mount The Private CA On The Trivy Adapter ([#1667](https://github.com/container-registry/container-registry/issues/1667)) ([bced520](https://github.com/container-registry/container-registry/commit/bced5201b25258487fcde31dbbd89bdee71693f7))
* Correct The Security Hub Dashboard Request Count ([#1853](https://github.com/container-registry/container-registry/issues/1853)) ([f91457b](https://github.com/container-registry/container-registry/commit/f91457b1a831b4af6072dee3a7763125dee4597c))
* Fix Spelling In The Adopters Archive ([#1710](https://github.com/container-registry/container-registry/issues/1710)) ([9cd8bd3](https://github.com/container-registry/container-registry/commit/9cd8bd3b872a46ae42df157c357fc70b25064509))
* Position 8gcr As A Harbor Distribution ([#1633](https://github.com/container-registry/container-registry/issues/1633)) ([2847c35](https://github.com/container-registry/container-registry/commit/2847c354203c95ec731eb369f4c1953f0e1faeae))
* Rename harbor-next To 8gcr ([#1549](https://github.com/container-registry/container-registry/issues/1549)) ([84a3e8e](https://github.com/container-registry/container-registry/commit/84a3e8e05d34c54373944424488b42f717218d51))

## [2.16.0](https://github.com/container-registry/8gcr/compare/v2.15.0...v2.16.0) (2026-11-17)


### Features

* Add authoritative Harbor Next schema reconciliation ([#711](https://github.com/container-registry/8gcr/issues/711)) ([5652b08](https://github.com/container-registry/8gcr/commit/5652b0806f2fcf82142d22393a8260eeb5642ad3))
* Add configurable default project for project-less pushes ([#774](https://github.com/container-registry/8gcr/issues/774)) ([adaf4ac](https://github.com/container-registry/8gcr/commit/adaf4acf810cb953ccfb4f72ba8a559c137b56f2))
* Add dedicated Audit Log configuration page ([#705](https://github.com/container-registry/8gcr/issues/705)) ([6553702](https://github.com/container-registry/8gcr/commit/655370290a8df20366ac355f185034a57ffe0859))
* Add Default Project To System Settings ([#1405](https://github.com/container-registry/8gcr/issues/1405)) ([a851d11](https://github.com/container-registry/8gcr/commit/a851d113145cc85c8ee410910312f25f50fef8f1))
* Add Features Settings Page For Optional Features ([#1406](https://github.com/container-registry/8gcr/issues/1406)) ([1c2225d](https://github.com/container-registry/8gcr/commit/1c2225d4aa8c174f0726daa5ca401731e9ea547b))
* Add Model Sync As Beta Feature ([#1478](https://github.com/container-registry/8gcr/issues/1478)) ([32e1f88](https://github.com/container-registry/8gcr/commit/32e1f88f155f18532b19339fb2c1b068727088a5))
* Add package repository and multi-project reference schema ([#780](https://github.com/container-registry/8gcr/issues/780)) ([bec6fbe](https://github.com/container-registry/8gcr/commit/bec6fbeb9e002613e4e61a3f99c8015bdf319166))
* Apply Distribution Patches When Building the Registry ([#1086](https://github.com/container-registry/8gcr/issues/1086)) ([284d0cc](https://github.com/container-registry/8gcr/commit/284d0ccfb47a86c54d726c245079cc2e1398c1e6))
* **audit:** audit-log events for custom roles via CommonEvent ([ba07ca8](https://github.com/container-registry/8gcr/commit/ba07ca85615795f71f379f53b7d3fdf7f88dcf65))
* Capture client IP and user agent for artifact push/pull/delete ([#704](https://github.com/container-registry/8gcr/issues/704)) ([bf0b195](https://github.com/container-registry/8gcr/commit/bf0b195ab9c6213a0f918dbca6cfdca73ff7fe8b))
* Capture client IP and user agent in audit logs ([#701](https://github.com/container-registry/8gcr/issues/701)) ([1a2eb25](https://github.com/container-registry/8gcr/commit/1a2eb258b2fdc523f6c2651d984de1c57a1f5247))
* **chart:** Add Harbor Grafana dashboard with 8gcr pgx monitoring ([#849](https://github.com/container-registry/8gcr/issues/849)) ([572676e](https://github.com/container-registry/8gcr/commit/572676e17868d52e4663c0bb4624732253b2021a))
* **chart:** Add production-ready Helm chart ([#56](https://github.com/container-registry/8gcr/issues/56)) ([2f19897](https://github.com/container-registry/8gcr/commit/2f19897b0bec27af1cc896b3621cb95ff5c27a35))
* **chart:** Add Webhook Egress Policy Levels And Allowlist ([#1185](https://github.com/container-registry/8gcr/issues/1185)) ([ba299a8](https://github.com/container-registry/8gcr/commit/ba299a85a625f5cdb6fa17e4ae87f564491dbc34))
* **ci:** Add Zero CVE Pipeline ([#359](https://github.com/container-registry/8gcr/issues/359)) ([d77262f](https://github.com/container-registry/8gcr/commit/d77262f51fd99d2f3f945ffe5d405dbf4c559874))
* **db:** Add The Trusted Issuer Audience Column ([#1236](https://github.com/container-registry/8gcr/issues/1236)) ([49190ae](https://github.com/container-registry/8gcr/commit/49190ae97a408f42291bd0e68056be705ed3e80a))
* **metric:** Run exporter collectors in core ([#566](https://github.com/container-registry/8gcr/issues/566)) ([5639834](https://github.com/container-registry/8gcr/commit/56398345a38be9e01f0cf15a30d1b42f5831b261))
* **portal:** Add Bookmarks For Projects, Repositories, Tags And Filters ([#1428](https://github.com/container-registry/8gcr/issues/1428)) ([316265f](https://github.com/container-registry/8gcr/commit/316265f2e87f5afdda9e99a73b8cfe36c294634a))
* **portal:** Serve /.well-known/security.txt ([#995](https://github.com/container-registry/8gcr/issues/995)) ([743fd56](https://github.com/container-registry/8gcr/commit/743fd56bca3ec8ef96df30b205d75523c1978802))
* Replace ValidateHTTPURL with schema-aware ValidateURL ([#742](https://github.com/container-registry/8gcr/issues/742)) ([fa85864](https://github.com/container-registry/8gcr/commit/fa85864e0a7061b1b9cbcd637c585225fe189868))


### Bug Fixes

* Address upstream sync review feedback ([63b3ab4](https://github.com/container-registry/8gcr/commit/63b3ab4476691825cd43feb1398dccd7a8d9c806))
* Address Upstream Sync Review Feedback ([f071003](https://github.com/container-registry/8gcr/commit/f0710039c461179efd61127617ca04e2ce599b94))
* Address Upstream Sync Review Feedback ([a01fa1f](https://github.com/container-registry/8gcr/commit/a01fa1fffe324977e4f1b6f4df779c291b9ced30))
* **api:** Advertise only https in the OpenAPI spec ([#988](https://github.com/container-registry/8gcr/issues/988)) ([91df4ee](https://github.com/container-registry/8gcr/commit/91df4eec86267407da1dda2ffe47d312c9baa75e))
* **api:** Bound Audited And Manifest Request Bodies ([#1138](https://github.com/container-registry/8gcr/issues/1138)) ([5a418ee](https://github.com/container-registry/8gcr/commit/5a418ee38266578c3a301720cd8ea1b48244e8e8))
* **api:** Let Any Authenticated User Read The Permissions Catalog ([#1349](https://github.com/container-registry/8gcr/issues/1349)) ([a0991b2](https://github.com/container-registry/8gcr/commit/a0991b2674d52754e12b76da3c9cfec4ef8572e4))
* **api:** Omit Role Timestamps That Were Never Set ([#1273](https://github.com/container-registry/8gcr/issues/1273)) ([4417c8c](https://github.com/container-registry/8gcr/commit/4417c8ccfff65aae70da6aa77459aac42fd46b66))
* **api:** Reject query operands the column cannot take ([#925](https://github.com/container-registry/8gcr/issues/925)) ([a39a4d7](https://github.com/container-registry/8gcr/commit/a39a4d7edbddf343f4ec521c1440f1c157c4c1e5))
* **api:** Require schemes to be exactly https in the Spectral ruleset ([#1161](https://github.com/container-registry/8gcr/issues/1161)) ([9e09099](https://github.com/container-registry/8gcr/commit/9e090990b4cfb033b3177ba2d7a56973ee870fab))
* **api:** Use valid OpenAPI 2.0 numeric format values ([#991](https://github.com/container-registry/8gcr/issues/991)) ([d3b8ab5](https://github.com/container-registry/8gcr/commit/d3b8ab5a6cf0be19f1cfbab9098e0edfd4d5aa6e))
* Audit Feature Toggles ([#1480](https://github.com/container-registry/8gcr/issues/1480)) ([7647151](https://github.com/container-registry/8gcr/commit/7647151b6b6ef92d1aa4085832453526e48074d0))
* **auth:** Keep Basic Auth For LDAP And UAA Users ([#1275](https://github.com/container-registry/8gcr/issues/1275)) ([df4d16e](https://github.com/container-registry/8gcr/commit/df4d16ebe6c439f84b16484bb22dc1f9a8577769))
* **authproxy:** Clear Leaked Local Sysadmin Flag In The http_auth /v2 Context ([#1128](https://github.com/container-registry/8gcr/issues/1128)) ([a5d103a](https://github.com/container-registry/8gcr/commit/a5d103a00bc1ece8f3699e78899012ac98f989ad))
* Block Deleting An Attestation Out From Under Its Index ([311c2aa](https://github.com/container-registry/8gcr/commit/311c2aadf4f7c60f59c3d2e92467ecbc379afe4d))
* Bound Proxy-Cache Background Goroutines To Prevent Leak ([#257](https://github.com/container-registry/8gcr/issues/257)) ([928b074](https://github.com/container-registry/8gcr/commit/928b074f641fd9216762a656b7be1e4b4a63f155))
* **build:** Stamp version metadata into trivy-adapter and Trivy binaries ([#459](https://github.com/container-registry/8gcr/issues/459)) ([044468c](https://github.com/container-registry/8gcr/commit/044468c8be20fba7bb39371aa79897b1cbcfc809))
* Bump Go to 1.27.3 to distrust compromised eMudhra CAs ([#1305](https://github.com/container-registry/8gcr/issues/1305)) ([79e92ac](https://github.com/container-registry/8gcr/commit/79e92ac3393cd50081e2720cdc9b659c7375b90b))
* Cache the Scannability Lookups Per Artifact-List Request ([#212](https://github.com/container-registry/8gcr/issues/212)) ([a88c02f](https://github.com/container-registry/8gcr/commit/a88c02fd57e2c32a9e8dc914cfe17810930c72bf))
* Carry X-Is-Resource-Name Header Into Audit Metadata ([#659](https://github.com/container-registry/8gcr/issues/659)) ([b81d11c](https://github.com/container-registry/8gcr/commit/b81d11c9992a4ed68b0e5cdcfaae5e797a32690b))
* Check Built-In Role Grants By Human Members For Escalation ([#1393](https://github.com/container-registry/8gcr/issues/1393)) ([fff5ab4](https://github.com/container-registry/8gcr/commit/fff5ab404ac0796febbc73cf27c7639d3b7e86bc))
* **compose:** Preserve the request port in the nginx Host header ([#926](https://github.com/container-registry/8gcr/issues/926)) ([2c5821f](https://github.com/container-registry/8gcr/commit/2c5821f4a04ee8ffd541534fdb3978db9db41496))
* **compose:** Provide The Core Secret Key In The Compose Deployment ([#1235](https://github.com/container-registry/8gcr/issues/1235)) ([d8b1f47](https://github.com/container-registry/8gcr/commit/d8b1f473258f0e56d2d8b9e98b54dec80fd54f9f))
* **config:** Refuse To Save A Secret That Cannot Be Encrypted ([#1359](https://github.com/container-registry/8gcr/issues/1359)) ([6e9ba89](https://github.com/container-registry/8gcr/commit/6e9ba89eca52c3112f441ec765cefa5cd874dc0b))
* constrain /registries/ping to saved registry settings ([#398](https://github.com/container-registry/8gcr/issues/398)) ([3e1cfb0](https://github.com/container-registry/8gcr/commit/3e1cfb0b6af610bfd7d621e5a2a8533ef2103dc5))
* Constrain Pagination Link Next URL To The Request Origin ([#1134](https://github.com/container-registry/8gcr/issues/1134)) ([cceca05](https://github.com/container-registry/8gcr/commit/cceca05fc2eb889b8c5c37ad038813558a0d30fd))
* **core:** Serve the API docs page only when it is enabled ([#996](https://github.com/container-registry/8gcr/issues/996)) ([e1bce1c](https://github.com/container-registry/8gcr/commit/e1bce1c4f6afc2e478afc2751cf2c704634453b6))
* **core:** Set Secure and SameSite on the session cookie ([#993](https://github.com/container-registry/8gcr/issues/993)) ([1a78bf4](https://github.com/container-registry/8gcr/commit/1a78bf4b71470a76abe421e0d1eaa35a1af99ca8))
* Correct Committed Key Comment Grammar ([#505](https://github.com/container-registry/8gcr/issues/505)) ([ac924d9](https://github.com/container-registry/8gcr/commit/ac924d9bf3ceb5cfb35e665306539190ff3bab6b))
* Correct grammar and capitalization inconsistencies across Go source files and docs ([9783d50](https://github.com/container-registry/8gcr/commit/9783d50f7556cdc42d238e57d0d54e3a12096028))
* **csrf:** Replace gorilla/csrf with net/http.CrossOriginProtection ([#1072](https://github.com/container-registry/8gcr/issues/1072)) ([0468921](https://github.com/container-registry/8gcr/commit/0468921a1f4fa0bccea5a0b91174156ae9f9cd32))
* **db:** Align Migration 0190 With Upstream v2.16.0 ([#1416](https://github.com/container-registry/8gcr/issues/1416)) ([ba305fc](https://github.com/container-registry/8gcr/commit/ba305fc28be1c9c48d82a85132324cff15555fce))
* **db:** Fill The Trusted Issuer Audience From Its Legacy aud Claim ([#1248](https://github.com/container-registry/8gcr/issues/1248)) ([26cc0aa](https://github.com/container-registry/8gcr/commit/26cc0aaade519f5c1e107dd6f889b2faa4df0845))
* **db:** Honour an explicitly configured min_conns of 0 ([#565](https://github.com/container-registry/8gcr/issues/565)) ([c6ab633](https://github.com/container-registry/8gcr/commit/c6ab633c36b160545b3de88acec7f17780d38990))
* **db:** Reset The Retired Commercial Schema Version 182 On Main ([#1250](https://github.com/container-registry/8gcr/issues/1250)) ([a9540e9](https://github.com/container-registry/8gcr/commit/a9540e921e4005ac05babcd034c3ed55dbf485c3))
* **db:** Resolve the execution table through search_path in the revision guard ([#929](https://github.com/container-registry/8gcr/issues/929)) ([b6a9fa0](https://github.com/container-registry/8gcr/commit/b6a9fa0f68307a055eba52b1bb817f66aa0b888d))
* **db:** Widen execution.revision to bigint ([#924](https://github.com/container-registry/8gcr/issues/924)) ([48e574d](https://github.com/container-registry/8gcr/commit/48e574d1e354a00226a125f6ce9e1572c20b7218))
* Default The Action And Template Of Immutable Tag Rules ([#1446](https://github.com/container-registry/8gcr/issues/1446)) ([25545b6](https://github.com/container-registry/8gcr/commit/25545b6be51d6dac21ea1f0e4d35cb782606333e))
* **deps:** Bump golang.org/x/crypto to v0.57.0 ([#895](https://github.com/container-registry/8gcr/issues/895)) ([048c171](https://github.com/container-registry/8gcr/commit/048c171bdd5b56d6120bb2f4f1bb0b36f43491c7))
* **deps:** Bump Harbor Scanner Trivy To v0.38.1 ([#415](https://github.com/container-registry/8gcr/issues/415)) ([825dc8c](https://github.com/container-registry/8gcr/commit/825dc8ce989c31d8bc3ad762a408f9bee7753077))
* **deps:** Bump trivy-adapter to v0.41.0 ([#902](https://github.com/container-registry/8gcr/issues/902)) ([80a5853](https://github.com/container-registry/8gcr/commit/80a5853a898581cc043c969aa8310b595ca0db40))
* **deps:** Pair otlploghttp with otel/log v0.21.0 ([#1066](https://github.com/container-registry/8gcr/issues/1066)) ([63bf0be](https://github.com/container-registry/8gcr/commit/63bf0be3677464f3ac37d2680d80c46611aad9eb))
* **deps:** Remediate zero CVE findings ([#467](https://github.com/container-registry/8gcr/issues/467)) ([871bef7](https://github.com/container-registry/8gcr/commit/871bef72c1e49735dcdb2c33ca9f6ff742ddebf2))
* **deps:** Remediate zero CVE findings ([#509](https://github.com/container-registry/8gcr/issues/509)) ([fb6a41b](https://github.com/container-registry/8gcr/commit/fb6a41b90eb1a25b5835dcf4fa0a66baff77b956))
* **deps:** Remediate zero CVE findings ([#516](https://github.com/container-registry/8gcr/issues/516)) ([83f8201](https://github.com/container-registry/8gcr/commit/83f8201bdd522c628d646103b7ac61b0f8c2c7a3))
* **deps:** Resolve Non-UI CVEs ([#374](https://github.com/container-registry/8gcr/issues/374)) ([abef6af](https://github.com/container-registry/8gcr/commit/abef6af09018ef52c2976a35c6a2ba14a946f5d5))
* **deps:** update github.com/beego/i18n digest to e930894 (main) ([#758](https://github.com/container-registry/8gcr/issues/758)) ([9e3348c](https://github.com/container-registry/8gcr/commit/9e3348c67e03374c10dd04a96e9d23a7cb753db8))
* **gc:** Use the current registry Redis URL for scheduled runs ([#1046](https://github.com/container-registry/8gcr/issues/1046)) ([e7122fa](https://github.com/container-registry/8gcr/commit/e7122fa26dd4b505cd27c15e08af637467fe02a7))
* Harden Proxy Cache Repository Filter Validation ([ef3f626](https://github.com/container-registry/8gcr/commit/ef3f626946090e932baf82711b296d3c2f3aef62))
* **immutable:** Evaluate All Repository And Tag Selectors ([#1139](https://github.com/container-registry/8gcr/issues/1139)) ([d076eb5](https://github.com/container-registry/8gcr/commit/d076eb52e1eceab2808c631d4c033fedb9f28b74))
* **jobservice:** Rebase the status hook URL on the current CORE_URL ([#961](https://github.com/container-registry/8gcr/issues/961)) ([16a38a8](https://github.com/container-registry/8gcr/commit/16a38a8d4893ea3459b3283ff79a924da2f3cb36))
* **jobservice:** Unschedule periodic policy by ID instead of score ([#1050](https://github.com/container-registry/8gcr/issues/1050)) ([f0875cd](https://github.com/container-registry/8gcr/commit/f0875cd53d42eb54e3d903b2068bad9872d172f6))
* Keep DELETE Idempotent For Missing Members And Retention Policies ([#1445](https://github.com/container-registry/8gcr/issues/1445)) ([ff2629b](https://github.com/container-registry/8gcr/commit/ff2629b3611a357cd682fef266241ecc7ca99685))
* Keep the HTTPS port in the portal redirect and healthcheck ([#1061](https://github.com/container-registry/8gcr/issues/1061)) ([efef63e](https://github.com/container-registry/8gcr/commit/efef63e88e9b3fd4ec763e7fa30872e9ca0716eb))
* Let Registry Tokens Read The Catalog When The Principal Holds catalog:read ([#1384](https://github.com/container-registry/8gcr/issues/1384)) ([b38ad78](https://github.com/container-registry/8gcr/commit/b38ad7806b9219969c9db21bddefd347ac00420c))
* Let Robot Accounts Export And Read CVE Reports ([#1385](https://github.com/container-registry/8gcr/issues/1385)) ([362e8bd](https://github.com/container-registry/8gcr/commit/362e8bd592dc3247c65d1d1c7be8edc7125b2c15))
* Main CI Lint Portal And Retention Test ([#1295](https://github.com/container-registry/8gcr/issues/1295)) ([c80b8be](https://github.com/container-registry/8gcr/commit/c80b8bedf43d284bde1db0db5451b3b5e6e32e72))
* Match The Role Audit Resolver To ResolveIDToNameFunc ([#1422](https://github.com/container-registry/8gcr/issues/1422)) ([3257277](https://github.com/container-registry/8gcr/commit/3257277ef84da54f9d5b1df5778585d6bc09ba2f))
* max_upstream_conn validation bugs ([10d4e9d](https://github.com/container-registry/8gcr/commit/10d4e9d9257d62aafaddf32959e3125508da7185))
* **member:** Allow System Robots With All-Project Member Access To Grant Project-Admin ([#1210](https://github.com/container-registry/8gcr/issues/1210)) ([7a4e0b2](https://github.com/container-registry/8gcr/commit/7a4e0b24da3550905ddf8b260b4930e84250734b))
* **member:** Require Project-Admin Authority To Grant The Project-Admin Role ([#1137](https://github.com/container-registry/8gcr/issues/1137)) ([9725b11](https://github.com/container-registry/8gcr/commit/9725b11aad7ba704a2f9eda2133e7f9900bac234))
* nil deref in StopScanArtifact scan type param ([a84d6a6](https://github.com/container-registry/8gcr/commit/a84d6a6bc5bc80cdf6f745c355b2c0b8b88a5237))
* Open the request transaction after the middlewares that read the DB ([#890](https://github.com/container-registry/8gcr/issues/890)) ([060a302](https://github.com/container-registry/8gcr/commit/060a3029db7ab6c19111ef699df10ff28b4f34d9))
* **orm:** Detach AfterCommit hooks from a cloned or copied context ([#833](https://github.com/container-registry/8gcr/issues/833)) ([9bde345](https://github.com/container-registry/8gcr/commit/9bde345ff2e41a2d79771507d5de839858f802b6))
* **orm:** Discard AfterCommit hooks of a rolled-back savepoint ([#598](https://github.com/container-registry/8gcr/issues/598)) ([13c1c43](https://github.com/container-registry/8gcr/commit/13c1c4355072c2223f4bc4006cb679e358f68dfb))
* **policy:** Stop User-Agent From Bypassing Content-Trust And Vulnerability Policies ([#1130](https://github.com/container-registry/8gcr/issues/1130)) ([9407ac7](https://github.com/container-registry/8gcr/commit/9407ac704101233e9b3bc57ca21be721516b1ed7))
* **portal:** Check Job Service Queue Health Only For System Admins ([#1447](https://github.com/container-registry/8gcr/issues/1447)) ([d0acc8e](https://github.com/container-registry/8gcr/commit/d0acc8eb246c3667b15326168e49db8f6c7337d9))
* **portal:** Gate Tag Retention Actions By Permission ([#1455](https://github.com/container-registry/8gcr/issues/1455)) ([e0e7789](https://github.com/container-registry/8gcr/commit/e0e77899cadfe77b7fe7951a36362326acedc74d))
* **portal:** Line Up the Authentication Tab Controls ([#1079](https://github.com/container-registry/8gcr/issues/1079)) ([ecccdd2](https://github.com/container-registry/8gcr/commit/ecccdd2a4bdbd14ec4d44cd20806b88a8f0f34ba))
* **portal:** Make Log Rotation settings savable and surface no-op purge schedules ([#463](https://github.com/container-registry/8gcr/issues/463)) ([8653bca](https://github.com/container-registry/8gcr/commit/8653bcaf4284d573b3d45a031b810bc670caf751))
* Prevent 500 on invalid query input ([f8d604c](https://github.com/container-registry/8gcr/commit/f8d604c7c5e8e35054316b2ff40a1ec54a5d5404))
* prevent project ListAll goroutine leak ([#955](https://github.com/container-registry/8gcr/issues/955)) ([07b74f2](https://github.com/container-registry/8gcr/commit/07b74f2561917c15eeebf49bde0b0fc4deb3bb76))
* propagate CSV marshal error in scan data export ([02a70ac](https://github.com/container-registry/8gcr/commit/02a70ace864b2d3b764bee7fccda4995583e52c3))
* **quota:** Enable retry backoff on quota usage updates ([#716](https://github.com/container-registry/8gcr/issues/716)) ([3e29427](https://github.com/container-registry/8gcr/commit/3e294277167daed1ba2651a0a8ac41214daefa9f))
* **quota:** Refresh usage before enforcing a changed hard limit ([#1123](https://github.com/container-registry/8gcr/issues/1123)) ([a7b9a10](https://github.com/container-registry/8gcr/commit/a7b9a105f9336eb66d9d60259021079423a43c1f))
* **rbac:** Stop Cover-All Robot Scope From Reaching Sub-Resources ([#1127](https://github.com/container-registry/8gcr/issues/1127)) ([ca78ded](https://github.com/container-registry/8gcr/commit/ca78dedc4631776eb079f199a155d445f73d94f3))
* **registry:** Answer 400 when the endpoint URL cannot be reached ([#923](https://github.com/container-registry/8gcr/issues/923)) ([4f01b71](https://github.com/container-registry/8gcr/commit/4f01b712d3a03063ff78a34c67acb9eadd604b75))
* **registry:** prevent JobserviceSecret and stored credential exfiltration ([ad44801](https://github.com/container-registry/8gcr/commit/ad4480113d6470468f87915f8f244f9ca811ae79))
* **registry:** Reject Dot Segments In /v2/ Distribution Paths ([#1136](https://github.com/container-registry/8gcr/issues/1136)) ([a3a90ae](https://github.com/container-registry/8gcr/commit/a3a90ae7227c15ddea3dfd445f4599b2c90fc780))
* **registry:** Validate Chunk-Upload Location Against The Registry Origin ([#1133](https://github.com/container-registry/8gcr/issues/1133)) ([f27ae4d](https://github.com/container-registry/8gcr/commit/f27ae4d00b9fa038bb549ce90dee54458ee7a9f9))
* Reject Feature Toggles On The Configurations API ([#1481](https://github.com/container-registry/8gcr/issues/1481)) ([3d28233](https://github.com/container-registry/8gcr/commit/3d282337625ee05bca5d0282f393e339e068fa6d))
* **release:** Track Next Development Version On Main ([#360](https://github.com/container-registry/8gcr/issues/360)) ([ddeb4b7](https://github.com/container-registry/8gcr/commit/ddeb4b7b4e8ecd968be7091a83569464be7eb3b8))
* Removed redis URL from error logs exposing potentional redis password ([e24eae6](https://github.com/container-registry/8gcr/commit/e24eae6d65a60a1b96a25520b39d03fd162fdb07))
* **replication:** Normalise CORE_URL comparison in isLocalHarbor ([#873](https://github.com/container-registry/8gcr/issues/873)) ([51dda34](https://github.com/container-registry/8gcr/commit/51dda34e8ebb3c04f213aee44e38ba143e36e259))
* Require A Name For Webhook Policies ([#1453](https://github.com/container-registry/8gcr/issues/1453)) ([034b27c](https://github.com/container-registry/8gcr/commit/034b27cdd7cc2197553427b0ccd8b3c371561fa0))
* Require Sysadmin Identity For Grants ([#1135](https://github.com/container-registry/8gcr/issues/1135)) ([3de6a70](https://github.com/container-registry/8gcr/commit/3de6a70553a458379bf30b00c8e4d75b5afbc6ba))
* Resolve audit and auth lookups on the request's own DB connection ([#888](https://github.com/container-registry/8gcr/issues/888)) ([3487ae7](https://github.com/container-registry/8gcr/commit/3487ae723a1a7faa90282d86a5ead2a88805faa7))
* Resolve Graceful Shutdown Cherry-Pick Conflicts ([4b24277](https://github.com/container-registry/8gcr/commit/4b2427720e7430cf61d8bc5433a7e6dcb36fdef0))
* Resolve Upstream Sync Review Inconsistencies ([9765e4e](https://github.com/container-registry/8gcr/commit/9765e4ed03139ba6a69b0dbafec464bf339e8611))
* Restore Buildable Trivy Adapter Pin ([a5101ec](https://github.com/container-registry/8gcr/commit/a5101ec052844ba31573735d3dd4b4b238e100b0))
* Restore Dev Up With Rootless Podman ([#401](https://github.com/container-registry/8gcr/issues/401)) ([715249d](https://github.com/container-registry/8gcr/commit/715249d385826ce4fc1fda8ba39e7b2ed1e67838))
* **retention:** Require Durable Deletion Authority ([#1164](https://github.com/container-registry/8gcr/issues/1164)) ([c570dcf](https://github.com/container-registry/8gcr/commit/c570dcfd79e37683c0671f08c427b069716571d4))
* Return 400 For An Unknown Registry Type ([#1443](https://github.com/container-registry/8gcr/issues/1443)) ([ec8a286](https://github.com/container-registry/8gcr/commit/ec8a28664e8a7c34e7126250166914f92d5f06e9))
* Return 400 When Creating A Proxy Cache Project With A Missing Registry ([#1442](https://github.com/container-registry/8gcr/issues/1442)) ([6bb1c7c](https://github.com/container-registry/8gcr/commit/6bb1c7cfcd9e485c11c1d7256b05e2cccc1e7898))
* Return 404 For A Missing Retention Policy ([#1438](https://github.com/container-registry/8gcr/issues/1438)) ([fe40463](https://github.com/container-registry/8gcr/commit/fe40463f27a52142d5c776c03ca161e9e2522f95))
* Return 404 When Updating Or Deleting A Missing Project Member ([#1437](https://github.com/container-registry/8gcr/issues/1437)) ([ffdc404](https://github.com/container-registry/8gcr/commit/ffdc404e4697e78b2da053f4541526ed2e3c1624))
* Return 409 When Renaming A Role To An Existing Name ([#1440](https://github.com/container-registry/8gcr/issues/1440)) ([ca0fa3d](https://github.com/container-registry/8gcr/commit/ca0fa3d81895c10d15a4216551f71b3a375de4c8))
* Return The Creation Time When Creating A Role ([#1441](https://github.com/container-registry/8gcr/issues/1441)) ([aca67e0](https://github.com/container-registry/8gcr/commit/aca67e01994b2aef2f8ad3ca6cc2063f180f1754))
* **role:** Require Artifact Delete For Custom Roles That Write Tag Retention ([#1269](https://github.com/container-registry/8gcr/issues/1269)) ([0b336a3](https://github.com/container-registry/8gcr/commit/0b336a3099e3b544ae67c4f5bae24413ab3c226e))
* **scan:** Keep SBOM accessory push on the local registry when CORE_URL has no port ([#465](https://github.com/container-registry/8gcr/issues/465)) ([bf895ae](https://github.com/container-registry/8gcr/commit/bf895ae7cb4f81409251ab22b8238bc7007d95f1))
* **scan:** keep the last report when the raw report is empty ([#863](https://github.com/container-registry/8gcr/issues/863)) ([ba5ef5c](https://github.com/container-registry/8gcr/commit/ba5ef5ce38c137634bab6df94ccdd7924b2e9022))
* **scan:** make vulnerability report persistence idempotent ([#259](https://github.com/container-registry/8gcr/issues/259)) ([b0679cb](https://github.com/container-registry/8gcr/commit/b0679cb197b6e0b67c1f639a9b38d5124f01362f))
* **scanner:** Stop Filtering Scanner Registrations By access_cred ([#1129](https://github.com/container-registry/8gcr/issues/1129)) ([f13c521](https://github.com/container-registry/8gcr/commit/f13c52127e77c6fe70be862f5d1462d0edced053))
* **scan:** Verify TLS And Bound Body On Scanner Bearer Token Request ([#1131](https://github.com/container-registry/8gcr/issues/1131)) ([305fbc5](https://github.com/container-registry/8gcr/commit/305fbc5c93e71f41402f67591c544aa1ec3ae68c))
* **scheduler:** Ignore randomized seconds when comparing cron ([#1051](https://github.com/container-registry/8gcr/issues/1051)) ([7d54686](https://github.com/container-registry/8gcr/commit/7d546866cec283b03e92e94e2659ab336e817256))
* **security:** avoid audit event panic on nil user data ([#402](https://github.com/container-registry/8gcr/issues/402)) ([41a3cb8](https://github.com/container-registry/8gcr/commit/41a3cb8665b54da45b50eb7aa1d09a9732d309c2))
* **security:** Fail Closed When Auth Mode Lookup Fails ([#1132](https://github.com/container-registry/8gcr/issues/1132)) ([e2998e4](https://github.com/container-registry/8gcr/commit/e2998e402e995e8151be655b9f7b664975eee330))
* Send Cache-Control no-store On API And Static JSON Responses ([#992](https://github.com/container-registry/8gcr/issues/992)) ([6f90be5](https://github.com/container-registry/8gcr/commit/6f90be58edaf93482e6f5591b77212c06ad93afa))
* Send Referrer-Policy And Permissions-Policy From Portal And Core ([#994](https://github.com/container-registry/8gcr/issues/994)) ([f8f658c](https://github.com/container-registry/8gcr/commit/f8f658ce8430293abbb18fa4b69d2dffe62f5e7d))
* Send X-Content-Type-Options nosniff From Portal And Core ([#990](https://github.com/container-registry/8gcr/issues/990)) ([08858a4](https://github.com/container-registry/8gcr/commit/08858a48865715f352d93de9655f11456c134ae3))
* Send X-Frame-Options And CSP frame-ancestors From Portal And Core ([#989](https://github.com/container-registry/8gcr/issues/989)) ([bbeb449](https://github.com/container-registry/8gcr/commit/bbeb4498766854b36c63dfc704e4d4f16f95cc38))
* Serve user settings from memory, synced by Postgres change notifications ([#1024](https://github.com/container-registry/8gcr/issues/1024)) ([473fe43](https://github.com/container-registry/8gcr/commit/473fe43e07b162e5f5bbfda5eca0317cb651e16c))
* Show Ellipsis For Truncated Tags In Artifact List ([#666](https://github.com/container-registry/8gcr/issues/666)) ([80c3882](https://github.com/container-registry/8gcr/commit/80c3882aa57b4db3f0be1c72d23b21ca89e8a9bc))
* Stop Scan All holding a pool connection per artifact ([#889](https://github.com/container-registry/8gcr/issues/889)) ([e7d0b9c](https://github.com/container-registry/8gcr/commit/e7d0b9c2784dec958573746d70711027c53cd9dc))
* Sweep Scan Executions Of Deleted Artifacts ([#1467](https://github.com/container-registry/8gcr/issues/1467)) ([4411a56](https://github.com/container-registry/8gcr/commit/4411a5669eb64f036f9d5a4d3d9a769ec17c3dcb))
* **ui:** remove hardcoded SBOM permission override ([4c512b5](https://github.com/container-registry/8gcr/commit/4c512b52714bd383882284b25d1af45be4740c5f)), closes [#23218](https://github.com/container-registry/8gcr/issues/23218)
* Use harbor-next base commit hash in local release image builds ([#768](https://github.com/container-registry/8gcr/issues/768)) ([fc9caaa](https://github.com/container-registry/8gcr/commit/fc9caaa7d36d8668d87184d9cb283a56310bedf5))
* Validate and truncate client IP/user agent before audit capture ([#709](https://github.com/container-registry/8gcr/issues/709)) ([396d71e](https://github.com/container-registry/8gcr/commit/396d71ec426e289acdb70f6a23c49c0985648f3f))
* Validate Labels On Create ([#1452](https://github.com/container-registry/8gcr/issues/1452)) ([d1fe23e](https://github.com/container-registry/8gcr/commit/d1fe23e38b47e47f6ef289130fa5aca6324d3741))
* Validate The New Audit Log Forward Endpoint, Not The Old One ([#1451](https://github.com/container-registry/8gcr/issues/1451)) ([1ba6fb3](https://github.com/container-registry/8gcr/commit/1ba6fb35b47a474d46a9832396b2ba23910046c5))
* **webhook:** Block Private-Network Targets And Stop Reflecting Response Bodies ([#1140](https://github.com/container-registry/8gcr/issues/1140)) ([ff8c122](https://github.com/container-registry/8gcr/commit/ff8c12202c3d2487cb587d524cb0c82559f52268))


### Performance Improvements

* **blob:** Skip redundant blob Touch when blob is already StatusNone ([#397](https://github.com/container-registry/8gcr/issues/397)) ([2004d19](https://github.com/container-registry/8gcr/commit/2004d1981dd5d702646ba861bd398cfa6722f1ef))
* **quota:** Coalesce per-request refresh through the deferred flush ([#719](https://github.com/container-registry/8gcr/issues/719)) ([d53f626](https://github.com/container-registry/8gcr/commit/d53f626f35df2864efeadc7ab5c996faabdb6999))
* **quota:** Skip usage reservation when hard limits are unlimited ([#734](https://github.com/container-registry/8gcr/issues/734)) ([49cda64](https://github.com/container-registry/8gcr/commit/49cda649dbd7e34fc529554d539ad12ae660d249))
* Skip request-wide DB transaction for POST initiate blob upload ([#713](https://github.com/container-registry/8gcr/issues/713)) ([a9f0276](https://github.com/container-registry/8gcr/commit/a9f02762f392974d805b4c7574f38e605b7ef9c4))


### Upstream

* 【fix issue 22865】TCR provider adaptor can't parse intertional secret ID ([4793ab2](https://github.com/container-registry/8gcr/commit/4793ab24b2450026913a433eb9bd8577192396d4))
* Add a size limit for manifest uploads (goharbor/harbor[#23500](https://github.com/container-registry/8gcr/issues/23500)) ([#440](https://github.com/container-registry/8gcr/issues/440)) ([481151b](https://github.com/container-registry/8gcr/commit/481151b43688f386e5853ff94c1871c9d022d2fe))
* Add ListReferrers API to registry client and update parseScopes ([0ca3e92](https://github.com/container-registry/8gcr/commit/0ca3e924a4e30d3d6603b92ee9e93afe82fb277e))
* Add proxy cache hit/miss metrics (goharbor/harbor[#23578](https://github.com/container-registry/8gcr/issues/23578)) ([6b2b2a0](https://github.com/container-registry/8gcr/commit/6b2b2a08914236670f92004b82b6687484de5a38))
* add size limit for audit log payload (goharbor/harbor[#23755](https://github.com/container-registry/8gcr/issues/23755)) ([abc3928](https://github.com/container-registry/8gcr/commit/abc39288dd9ed2d34b811895d750edfd232130c6))
* Add UI option to enable proxy cache referrer API ([b06a216](https://github.com/container-registry/8gcr/commit/b06a216bf4dc8ac155edc048e55347638b474588))
* Align manual preheat execution with update permissions (goharbor/harbor[#24141](https://github.com/container-registry/8gcr/issues/24141)) ([b12d054](https://github.com/container-registry/8gcr/commit/b12d05447c12d3958d99578f237232a70e519a7b))
* bump Go version from 1.25.7 to 1.26.3 ([0815a33](https://github.com/container-registry/8gcr/commit/0815a33d642623fbdc1319abdfad66ebe850530b))
* Bump trivy to v0.71.1 and trivy adapter to v0.37.1-rc.1 ([d2598a8](https://github.com/container-registry/8gcr/commit/d2598a8f4e3ceb044facf7cbd36364514267f91e))
* chore: bump Trivy (goharbor/harbor[#24179](https://github.com/container-registry/8gcr/issues/24179)) ([a96d04c](https://github.com/container-registry/8gcr/commit/a96d04c339ec2dd25de7946ab3f33baaa44efe49))
* chore: update Trivy adapter version to v0.37.1 ([7f30d4b](https://github.com/container-registry/8gcr/commit/7f30d4badadbcd900b98af3191c94045cfd1310e))
* chore(deps): bump Go modules to fix known vulnerabilities (goharbor/harbor[#23720](https://github.com/container-registry/8gcr/issues/23720)) ([063b062](https://github.com/container-registry/8gcr/commit/063b062aa0f9a1018953f5ead9863da4633d75a0))
* chore(deps): revert github.com/gorilla/csrf to v1.7.2 (goharbor/harbor[#23759](https://github.com/container-registry/8gcr/issues/23759)) ([0e999aa](https://github.com/container-registry/8gcr/commit/0e999aa99340a280f87f5b7bde3e2c11066434e0))
* chore(deps): update go.mod dependencies to patch versions (goharbor/harbor[#23751](https://github.com/container-registry/8gcr/issues/23751)) ([aa36e04](https://github.com/container-registry/8gcr/commit/aa36e0434e368793846a2a888939412363f69160))
* Custom project roles — frontend UI (goharbor/harbor[#23970](https://github.com/container-registry/8gcr/issues/23970)) ([#1221](https://github.com/container-registry/8gcr/issues/1221)) ([fa058ee](https://github.com/container-registry/8gcr/commit/fa058ee96b437275f7db15bbd8c60ddced3f1c59))
* feat: custom project roles (hybrid — built-ins in code, custom in DB) (goharbor/harbor[#23804](https://github.com/container-registry/8gcr/issues/23804)) ([#1039](https://github.com/container-registry/8gcr/issues/1039)) ([c3b93f1](https://github.com/container-registry/8gcr/commit/c3b93f190be3daea7b10b5674c08a813d04dfe58))
* feat: Expose retention setting during proxy-cache project creation (goharbor/harbor[#23863](https://github.com/container-registry/8gcr/issues/23863)) ([ddb91a3](https://github.com/container-registry/8gcr/commit/ddb91a3c9524a7e61eca62048b56b464c6931cf7))
* feat(acr): add artifact to supported resource types ([fc16df9](https://github.com/container-registry/8gcr/commit/fc16df983a4609474eb15d0ec0cd00bcf8620778))
* feat(audit): add member create/update/delete audit events (goharbor/harbor[#23228](https://github.com/container-registry/8gcr/issues/23228)) ([#445](https://github.com/container-registry/8gcr/issues/445)) ([ea6e8c6](https://github.com/container-registry/8gcr/commit/ea6e8c677c73b7bc583752b2410294befe628d5a))
* feat(audit): audit-log events for custom roles (goharbor/harbor[#24018](https://github.com/container-registry/8gcr/issues/24018)) ([ba07ca8](https://github.com/container-registry/8gcr/commit/ba07ca85615795f71f379f53b7d3fdf7f88dcf65))
* feat(backend): implement proxy cache repository filter API (goharbor/harbor[#23527](https://github.com/container-registry/8gcr/issues/23527)) ([9db5b07](https://github.com/container-registry/8gcr/commit/9db5b075e0fb1893b7e31f7b280d6e0ed082027d))
* feat(backend): implement proxy cache repository filter API (goharbor/harbor[#23527](https://github.com/container-registry/8gcr/issues/23527)) ([e972887](https://github.com/container-registry/8gcr/commit/e9728874aa81197213a9994f065c2046502846a4))
* feat(replication): separate event-triggered replication into dedicate… (goharbor/harbor[#24138](https://github.com/container-registry/8gcr/issues/24138)) ([#1253](https://github.com/container-registry/8gcr/issues/1253)) ([564e608](https://github.com/container-registry/8gcr/commit/564e608894a928fa000f9c3525ca00b592062263))
* feat(task): aggregate execution error messages and surface task failure details (goharbor/harbor[#24028](https://github.com/container-registry/8gcr/issues/24028)) ([#1255](https://github.com/container-registry/8gcr/issues/1255)) ([4f79dd6](https://github.com/container-registry/8gcr/commit/4f79dd6bdb8fd55e1168242ad57b75be6fa5ee7a))
* feat(ui): support advanced proxy cache configurations in UI (goharbor/harbor[#23536](https://github.com/container-registry/8gcr/issues/23536)) ([38749c9](https://github.com/container-registry/8gcr/commit/38749c977305c3282e03a9ddddd1d0caafa70f29))
* feat(webhook): add webhook egress policy levels and allowlist (goharbor/harbor[#24079](https://github.com/container-registry/8gcr/issues/24079)) ([#1198](https://github.com/container-registry/8gcr/issues/1198)) ([665c037](https://github.com/container-registry/8gcr/commit/665c037cf4088fa5551821bf07bf29256667d052))
* Fit Permission Matrices In The Role And Robot Wizards (goharbor/harbor[#24275](https://github.com/container-registry/8gcr/issues/24275)) ([1ba7fc3](https://github.com/container-registry/8gcr/commit/1ba7fc3d4968066028054032820aad2f76b778a8))
* Fix CPU saturation in artifact deletion by indexing sbom_digest (goharbor/harbor[#23773](https://github.com/container-registry/8gcr/issues/23773)) ([#764](https://github.com/container-registry/8gcr/issues/764)) ([16f5c35](https://github.com/container-registry/8gcr/commit/16f5c35f82cc7acc61b0e9104bf9c447ef02381b))
* Fix webhook egress allow all (goharbor/harbor[#24126](https://github.com/container-registry/8gcr/issues/24126)) ([#1256](https://github.com/container-registry/8gcr/issues/1256)) ([4fa81ad](https://github.com/container-registry/8gcr/commit/4fa81adaa12e19e9932c0efb8c62a5221713d018))
* fix: Add \n to the escape pattern (goharbor/harbor[#23697](https://github.com/container-registry/8gcr/issues/23697)) ([76c7080](https://github.com/container-registry/8gcr/commit/76c7080cbe6b745df170922d08cef91c1f78f653))
* fix: Add i18n keys and missing translations ([09448d0](https://github.com/container-registry/8gcr/commit/09448d0a838f5b442e8b73cc72ae07615587b436))
* fix: Add missing validation when creating a rb account (goharbor/harbor[#23691](https://github.com/container-registry/8gcr/issues/23691)) ([b3dabbe](https://github.com/container-registry/8gcr/commit/b3dabbe7e1ba846be94a904ca6a232c920b29b00))
* fix: add registry component to proxy configuration support (goharbor/harbor[#23437](https://github.com/container-registry/8gcr/issues/23437)) ([#472](https://github.com/container-registry/8gcr/issues/472)) ([f8c7c65](https://github.com/container-registry/8gcr/commit/f8c7c65ec5586f5ab18de69cb6b226c8a79b22df))
* fix: address unsafe type assertions causing potential panics across packages (goharbor/harbor[#23571](https://github.com/container-registry/8gcr/issues/23571)) ([#475](https://github.com/container-registry/8gcr/issues/475)) ([c4e39be](https://github.com/container-registry/8gcr/commit/c4e39bee9731611205afb205f153403d9276fa74))
* fix: allow resizing of the SBOM column in artifact table (goharbor/harbor[#23646](https://github.com/container-registry/8gcr/issues/23646)) ([0fe4d51](https://github.com/container-registry/8gcr/commit/0fe4d51cd12368743a0dc3ff539b00c71a0f33c5))
* fix: Bump repository update_time on tag and artifact changes ([7038733](https://github.com/container-registry/8gcr/commit/70387339f10de4eabc076675da8b6345f62bc32d))
* fix: convert robot account ID columns and sequence to bigint (goharbor/harbor[#23633](https://github.com/container-registry/8gcr/issues/23633)) ([4c6306e](https://github.com/container-registry/8gcr/commit/4c6306ed7db249b503547cd6cf03780e23d30cc4))
* fix: convert setup_timestamp, status_revision, and revision columns to bigint to avoid Y2K38 overflow ([#23711](https://github.com/container-registry/8gcr/issues/23711)) (goharbor/harbor[#23718](https://github.com/container-registry/8gcr/issues/23718)) ([7e83fc7](https://github.com/container-registry/8gcr/commit/7e83fc7d20aacc7ed85ff982d17df20d4fe88a71))
* fix: correct grammar and typos in user-facing error messages (goharbor/harbor[#23818](https://github.com/container-registry/8gcr/issues/23818)) ([61298ef](https://github.com/container-registry/8gcr/commit/61298efc4c2d09883c446cfbe90f2388ece7d3cd))
* fix: correct grammar, formatting, and non-actionable error messages (goharbor/harbor[#23974](https://github.com/container-registry/8gcr/issues/23974)) ([#975](https://github.com/container-registry/8gcr/issues/975)) ([cbbb0e2](https://github.com/container-registry/8gcr/commit/cbbb0e2e487a7acee3c4afbf15dd1412ea07d9bb))
* fix: correct max_upstream_conn validation and disabled bindings ([10d4e9d](https://github.com/container-registry/8gcr/commit/10d4e9d9257d62aafaddf32959e3125508da7185))
* fix: Disallow Empty `robot_name_prefix` to prevent OIDC CLI login from being blocked ([9ffb23b](https://github.com/container-registry/8gcr/commit/9ffb23b46c583b2243feeb2aede7cbfa9b5cad4f))
* fix: duplicated "by" in beego ORM TableName comments ([2d8aa62](https://github.com/container-registry/8gcr/commit/2d8aa625df28767e4a90717b28f014bcb4e578d0))
* fix: enable chunked blob upload for Azure ACR replication ([9df3210](https://github.com/container-registry/8gcr/commit/9df32107b5235c8e33496ba9167cbfe733d462e7))
* fix: Fix potentional SQLi ([edab6f8](https://github.com/container-registry/8gcr/commit/edab6f819f74b71539dd5d75fa50a7f2eccb5486))
* fix: Fix theoretical timing vulnerability (goharbor/harbor[#23433](https://github.com/container-registry/8gcr/issues/23433)) ([#378](https://github.com/container-registry/8gcr/issues/378)) ([5a98797](https://github.com/container-registry/8gcr/commit/5a9879759be4704a99d3d04a343873eca340e5ad))
* fix: guard against division by zero when merging scan report summaries (goharbor/harbor[#23572](https://github.com/container-registry/8gcr/issues/23572)) ([#476](https://github.com/container-registry/8gcr/issues/476)) ([bb57ab7](https://github.com/container-registry/8gcr/commit/bb57ab7d6417133fba101b1e2feaf51f85a9c1be))
* fix: Harden proxy cache repository filter validation (goharbor/harbor[#23762](https://github.com/container-registry/8gcr/issues/23762)) ([c762dee](https://github.com/container-registry/8gcr/commit/c762dee6ca4183059dfae337f6c2da251df50d80))
* fix: ignore http.ErrServerClosed on graceful shutdown (goharbor/harbor[#23296](https://github.com/container-registry/8gcr/issues/23296)) ([7a52da8](https://github.com/container-registry/8gcr/commit/7a52da80a29542fae71aa000cf8c4e02d43ca16d))
* fix: implement signature inheritance for OCI index children (goharbor/harbor[#23540](https://github.com/container-registry/8gcr/issues/23540)) ([7e9d8b0](https://github.com/container-registry/8gcr/commit/7e9d8b034032ad7de92c777ae166267394d7a2ae))
* fix: increase access_key column length to 4096 ([759e29a](https://github.com/container-registry/8gcr/commit/759e29aa1192d06ee10e2254308421e096eb60b8))
* fix: make endpoint handling and validation case-insensitive (goharbor/harbor[#23889](https://github.com/container-registry/8gcr/issues/23889)) ([f3260d0](https://github.com/container-registry/8gcr/commit/f3260d062b0461d8df328060aeef6ee259cfdc97))
* fix: make endpoint validation host case-insensitive (goharbor/harbor[#23889](https://github.com/container-registry/8gcr/issues/23889)) ([#866](https://github.com/container-registry/8gcr/issues/866)) ([b1a75da](https://github.com/container-registry/8gcr/commit/b1a75dac5fdbb4837b955af4abf31466e1ecd7bc))
* fix: make hostname and endpoint comparisons case-insensitive(2) (goharbor/harbor[#23842](https://github.com/container-registry/8gcr/issues/23842)) ([#1431](https://github.com/container-registry/8gcr/issues/1431)) ([4912411](https://github.com/container-registry/8gcr/commit/4912411389619f7f0988e386bc335ed6539ed990))
* Fix: member audit log resolution after transaction commit (goharbor/harbor[#23586](https://github.com/container-registry/8gcr/issues/23586)) ([955b0d1](https://github.com/container-registry/8gcr/commit/955b0d1dc54d38af68ad642a1ee1e719c1cf3460))
* fix: neutralize CSV formula in scan export (goharbor/harbor[#23677](https://github.com/container-registry/8gcr/issues/23677)) ([62defc4](https://github.com/container-registry/8gcr/commit/62defc4324e18d3d95be39fbc78726a4794b1c2b))
* fix: Prevent 500 on invalid query input for robot accounts (goharbor/harbor[#23670](https://github.com/container-registry/8gcr/issues/23670)) ([f8d604c](https://github.com/container-registry/8gcr/commit/f8d604c7c5e8e35054316b2ff40a1ec54a5d5404))
* fix: Prevent redis pw exposure in error logs (goharbor/harbor[#23657](https://github.com/container-registry/8gcr/issues/23657)) ([e24eae6](https://github.com/container-registry/8gcr/commit/e24eae6d65a60a1b96a25520b39d03fd162fdb07))
* fix: propagate CSV marshal errors in scan data export ([02a70ac](https://github.com/container-registry/8gcr/commit/02a70ace864b2d3b764bee7fccda4995583e52c3))
* fix: restore robot member role assignment compatibility (goharbor/harbor[#24300](https://github.com/container-registry/8gcr/issues/24300)) ([#1396](https://github.com/container-registry/8gcr/issues/1396)) ([9d2eef8](https://github.com/container-registry/8gcr/commit/9d2eef8830b6baff55f6a9ebceca269326c4c41a))
* fix: set MaxIdleConnsPerHost on internal HTTP transports (goharbor/harbor[#23591](https://github.com/container-registry/8gcr/issues/23591)) ([#533](https://github.com/container-registry/8gcr/issues/533)) ([5eb7075](https://github.com/container-registry/8gcr/commit/5eb7075e30b19d00465fadc4f0c3ae60f6057c96))
* fix: skip corrupted encrypted config values on decryption failure ([ffc35ca](https://github.com/container-registry/8gcr/commit/ffc35ca4889a78d717d0b994e47ae013df7eb19b))
* fix: use errors.Is for sentinel error checks in usergroup controller (goharbor/harbor[#23636](https://github.com/container-registry/8gcr/issues/23636)) ([ef9e319](https://github.com/container-registry/8gcr/commit/ef9e319ee927302ac794699491de8898d922b737))
* fix: use errors.Is for sentinel error comparisons (goharbor/harbor[#24149](https://github.com/container-registry/8gcr/issues/24149)) ([aca23c0](https://github.com/container-registry/8gcr/commit/aca23c06e9ea134bc6c572f3f704392f6591979e))
* fix: use LEFT JOIN in projectBasicSQL to include projects without quota records (goharbor/harbor[#23520](https://github.com/container-registry/8gcr/issues/23520)) ([#522](https://github.com/container-registry/8gcr/issues/522)) ([1c6b5c3](https://github.com/container-registry/8gcr/commit/1c6b5c379b00f53a71093c2b21fbf7cd458a8bcf))
* fix: use validated scan type in StopScanArtifact ([#367](https://github.com/container-registry/8gcr/issues/367)) ([a84d6a6](https://github.com/container-registry/8gcr/commit/a84d6a6bc5bc80cdf6f745c355b2c0b8b88a5237))
* fix: validate max_upstream_conn values on the backend ([#508](https://github.com/container-registry/8gcr/issues/508)) ([9a57f99](https://github.com/container-registry/8gcr/commit/9a57f9963d0f83362e3438cb196c4bdbdec3d7a7))
* fix(api): return 404 when listing artifacts of a non-existing repository (goharbor/harbor[#17618](https://github.com/container-registry/8gcr/issues/17618)) ([#857](https://github.com/container-registry/8gcr/issues/857)) ([8747227](https://github.com/container-registry/8gcr/commit/87472279fa58de007b960f19817e1ba21577b446))
* fix(cache): avoid double prefix when removing expired entries (goharbor/harbor[#23913](https://github.com/container-registry/8gcr/issues/23913)) ([1770b75](https://github.com/container-registry/8gcr/commit/1770b7517f7f95b3aee211ed41ff54b611d94ad7))
* fix(cache): replace keyMutex with singleflight and avoid canceling cache (goharbor/harbor[#23336](https://github.com/container-registry/8gcr/issues/23336)) ([#377](https://github.com/container-registry/8gcr/issues/377)) ([90bab7a](https://github.com/container-registry/8gcr/commit/90bab7a5dd08f1577bd463e93dfcdc3cb33fa3cc))
* fix(cnai-parser): enforce actual byte limit to prevent decompression (goharbor/harbor[#23497](https://github.com/container-registry/8gcr/issues/23497)) ([#503](https://github.com/container-registry/8gcr/issues/503)) ([3c47b6e](https://github.com/container-registry/8gcr/commit/3c47b6e7697a5a4f4c02f1c02099047b37dce2e1))
* fix(contenttrust): allow legacy signer pull by default to avoid regre… (goharbor/harbor[#24085](https://github.com/container-registry/8gcr/issues/24085)) ([#1199](https://github.com/container-registry/8gcr/issues/1199)) ([e6c2324](https://github.com/container-registry/8gcr/commit/e6c2324a3ccea5bc26359f1d607ffc842c3456a1))
* fix(ecr): use amazonaws.com.cn domain for AWS China region endpoints ([e3783d5](https://github.com/container-registry/8gcr/commit/e3783d5277dd2d0ca5e32fccdfd0baa6da29106a))
* fix(gc): do not count blobs missing from storage as freed space (goharbor/harbor[#23972](https://github.com/container-registry/8gcr/issues/23972)) ([0da9771](https://github.com/container-registry/8gcr/commit/0da9771f15e7a3c13e1858dfec43f3772b610bd6))
* fix(i18n): improve Korean translation of FULL_NAME (goharbor/harbor[#22701](https://github.com/container-registry/8gcr/issues/22701)) ([07af193](https://github.com/container-registry/8gcr/commit/07af193a59b2e5eb7cf6a85f7d227ac6992b43b6))
* fix(i18n): localize max upstream connection placeholder ([d3de48e](https://github.com/container-registry/8gcr/commit/d3de48e211c391ac8cb6e08816e626920d19afe9))
* fix(i18n): translate remaining French UI strings (goharbor/harbor[#24088](https://github.com/container-registry/8gcr/issues/24088)) ([e1b29a4](https://github.com/container-registry/8gcr/commit/e1b29a4545ba265ea50580a488e55699438f1968))
* fix(jobservice): prevent CPU spin from unreachable cron expressions (goharbor/harbor[#23925](https://github.com/container-registry/8gcr/issues/23925)) ([#1251](https://github.com/container-registry/8gcr/issues/1251)) ([452d990](https://github.com/container-registry/8gcr/commit/452d99045c633a77436de0618a035c77b4fd2425))
* fix(portal): Add Missing Operate And Configuration i18n (goharbor/harbor[#24104](https://github.com/container-registry/8gcr/issues/24104)) ([#1274](https://github.com/container-registry/8gcr/issues/1274)) ([941ac83](https://github.com/container-registry/8gcr/commit/941ac83c8694706c0bbd0c42ead833fb1fe271f2))
* fix(portal): Keep the swagger-ui loading page intact when webpack minifies HTML (goharbor/harbor[#23859](https://github.com/container-registry/8gcr/issues/23859)) ([9fe319c](https://github.com/container-registry/8gcr/commit/9fe319c73193ffef67b31a36e37505971146f2a3))
* fix(portal): prevent resource names from wrapping in permissions panel (goharbor/harbor[#24284](https://github.com/container-registry/8gcr/issues/24284)) ([b56cda1](https://github.com/container-registry/8gcr/commit/b56cda1121b05cb470b847f548b71122f69d6799))
* fix(portal): Project Tab Access Permissions Match the User Permissions (goharbor/harbor[#22708](https://github.com/container-registry/8gcr/issues/22708)) ([#1427](https://github.com/container-registry/8gcr/issues/1427)) ([6f1bf70](https://github.com/container-registry/8gcr/commit/6f1bf70b85b8fe0247591e8efd726186c658c585))
* fix(portal): remove temporary SBOM permission override ([4c512b5](https://github.com/container-registry/8gcr/commit/4c512b52714bd383882284b25d1af45be4740c5f))
* fix(portal): update label and tooltip of serve stale content option (goharbor/harbor[#23978](https://github.com/container-registry/8gcr/issues/23978)) ([2e137c0](https://github.com/container-registry/8gcr/commit/2e137c00d7fdfb4487f688ee5a5958a9c14f6cd0))
* fix(project): reject registry_id changes in UpdateProject (goharbor/harbor[#24162](https://github.com/container-registry/8gcr/issues/24162)) ([290641b](https://github.com/container-registry/8gcr/commit/290641b70ca0536d2a89afe8957d137a8511a789))
* fix(registry): Refactor registry update handling to improve URL validation (goharbor/harbor[#23671](https://github.com/container-registry/8gcr/issues/23671)) ([ad44801](https://github.com/container-registry/8gcr/commit/ad4480113d6470468f87915f8f244f9ca811ae79))
* fix(registry): validate upload Location against the request origin, n… (goharbor/harbor[#24113](https://github.com/container-registry/8gcr/issues/24113)) ([#1202](https://github.com/container-registry/8gcr/issues/1202)) ([9a01de6](https://github.com/container-registry/8gcr/commit/9a01de6e6cebf20a5d3ae572c055b1feb6638bc4))
* fix(registryctl): reject empty secrets to prevent authentication bypass (goharbor/harbor[#23946](https://github.com/container-registry/8gcr/issues/23946)) ([e5b9a15](https://github.com/container-registry/8gcr/commit/e5b9a152db5ba79611a0b8b35f726df263a34748))
* fix(replication): fix incorrect error propagation in getAccessoryArts (goharbor/harbor[#23569](https://github.com/container-registry/8gcr/issues/23569)) ([#473](https://github.com/container-registry/8gcr/issues/473)) ([2b876bc](https://github.com/container-registry/8gcr/commit/2b876bc57d2de3697004765637d11985341ef89e))
* fix(replication): make the image resource filter take effect again (goharbor/harbor[#24176](https://github.com/container-registry/8gcr/issues/24176)) ([#1279](https://github.com/container-registry/8gcr/issues/1279)) ([55ac7ae](https://github.com/container-registry/8gcr/commit/55ac7aecde47a07c517e453f4718b069c6a2c7f3))
* fix(replication): preserve artifact type for multi-tier accessories (goharbor/harbor[#24200](https://github.com/container-registry/8gcr/issues/24200)) ([0e83f24](https://github.com/container-registry/8gcr/commit/0e83f245f86d965fb70f3d2aad04e99b3088397e))
* fix(repoproxy): prevent proxy-cache poisoning via robot-name prefix (goharbor/harbor[#23675](https://github.com/container-registry/8gcr/issues/23675)) ([942679c](https://github.com/container-registry/8gcr/commit/942679caab404b04f4a2f12e4df57302c5a8bbc2))
* fix(repoproxy): query robot account to validate proxy session and fix ut (goharbor/harbor[#23776](https://github.com/container-registry/8gcr/issues/23776)) ([#707](https://github.com/container-registry/8gcr/issues/707)) ([2eba4c5](https://github.com/container-registry/8gcr/commit/2eba4c5f319324afcb8feeeec4da6c6edfb22322))
* fix(retention): avoid stripping repository path twice (goharbor/harbor[#23546](https://github.com/container-registry/8gcr/issues/23546)) ([#470](https://github.com/container-registry/8gcr/issues/470)) ([8a8a309](https://github.com/container-registry/8gcr/commit/8a8a30995b78b80a1fe8fd82fe178d1208e9d1b5))
* fix(retention): drop retention_id metadata on project delete (goharbor/harbor[#23942](https://github.com/container-registry/8gcr/issues/23942)) ([e623db8](https://github.com/container-registry/8gcr/commit/e623db89cb1bd478f278900ffc745730dd289580))
* fix(scan): scope scan stop lookup to caller artifact (goharbor/harbor[#23948](https://github.com/container-registry/8gcr/issues/23948)) ([02ae1c9](https://github.com/container-registry/8gcr/commit/02ae1c9bcc6f2ad018e1d9b9b784359155205959))
* fix(scanner): redact scanner URL in candidate list for non-admin users (goharbor/harbor[#23947](https://github.com/container-registry/8gcr/issues/23947)) ([1e8f197](https://github.com/container-registry/8gcr/commit/1e8f197a046a15713027d61dc021afa11aa0c2a5))
* fix(security): validate blob-mount source project and reject tokens missing iat ([728c685](https://github.com/container-registry/8gcr/commit/728c6853f9964bc3de5867eb5293545d4962662d))
* fix(systeminfo): make HTTPS URL scheme check case-insensitive for CA download (goharbor/harbor[#23888](https://github.com/container-registry/8gcr/issues/23888)) ([aeb4d12](https://github.com/container-registry/8gcr/commit/aeb4d12b3eea73ab7e30b9bd3d16b68b4c216c8b))
* fix(ui): keep multi-value filters when editing a P2P preheat policy (goharbor/harbor[#24056](https://github.com/container-registry/8gcr/issues/24056)) ([6a4f56e](https://github.com/container-registry/8gcr/commit/6a4f56e6d2b22dbc92a91f5909bde1c10326c816))
* fix(ui): Update bindings in Project Policy Config ([c862a28](https://github.com/container-registry/8gcr/commit/c862a28959d3b3246629cff3501c5e7a94fa85ed))
* fix(ui): use selected tag for pull command copy ([5613c0f](https://github.com/container-registry/8gcr/commit/5613c0fcd9b16c6687b8e453bd545ade605fdc6d))
* Fix/api completeness (goharbor/harbor[#23476](https://github.com/container-registry/8gcr/issues/23476)) ([#432](https://github.com/container-registry/8gcr/issues/432)) ([e912279](https://github.com/container-registry/8gcr/commit/e9122799001345626ba1d0c0577805a04d825953))
* Harden crypto usage and drop unused SMTP package ([069c28d](https://github.com/container-registry/8gcr/commit/069c28d7656414e00fb876d0e8e0af64492c7ccb))
* Improve global label listing behavior (goharbor/harbor[#24140](https://github.com/container-registry/8gcr/issues/24140)) ([7119214](https://github.com/container-registry/8gcr/commit/71192143a545c42eaa9115e9b625fab4fbfb6c95))
* Improve job status hook handling (goharbor/harbor[#24137](https://github.com/container-registry/8gcr/issues/24137)) ([#1245](https://github.com/container-registry/8gcr/issues/1245)) ([f315863](https://github.com/container-registry/8gcr/commit/f31586322ebeb0a3638be14502a5c03363ad7b89))
* Improve project metadata cache consistency (goharbor/harbor[#24139](https://github.com/container-registry/8gcr/issues/24139)) ([#1280](https://github.com/container-registry/8gcr/issues/1280)) ([a164357](https://github.com/container-registry/8gcr/commit/a164357ef2da2fcf3ee7b41fceacc43f978490d5))
* Keep credentials and secrets out of debug logs (goharbor/harbor[#23835](https://github.com/container-registry/8gcr/issues/23835)) ([#806](https://github.com/container-registry/8gcr/issues/806)) ([77f0220](https://github.com/container-registry/8gcr/commit/77f0220f8cb2cb7ef1406543e42830b0e1d4ce7e))
* make hostname and endpoint comparisons case-insensitive (goharbor/harbor[#23827](https://github.com/container-registry/8gcr/issues/23827), [#23842](https://github.com/container-registry/8gcr/issues/23842)) ([#1308](https://github.com/container-registry/8gcr/issues/1308)) ([418876f](https://github.com/container-registry/8gcr/commit/418876f2ad726f4710b66a43a3783fea7807bff1))
* perf(replication): filter event policies in query ([63b7b89](https://github.com/container-registry/8gcr/commit/63b7b89968303c5edc494e456634eea2fc35c820))
* portal: align robot account immutability label (goharbor/harbor[#24171](https://github.com/container-registry/8gcr/issues/24171)) ([#1277](https://github.com/container-registry/8gcr/issues/1277)) ([61a84f2](https://github.com/container-registry/8gcr/commit/61a84f234a1341da1a8904165d503e6930c0805a))
* Prevent 500 if no project members have been provided (goharbor/harbor[#23642](https://github.com/container-registry/8gcr/issues/23642)) ([e14f711](https://github.com/container-registry/8gcr/commit/e14f7116b9b2de84195f09523e0cbd21765c40aa))
* Proxy the referrer API to upstream registry with paging and local merge (goharbor/harbor[#23237](https://github.com/container-registry/8gcr/issues/23237)) ([440fbd7](https://github.com/container-registry/8gcr/commit/440fbd77b0c7707083e86b42dfddd3c913e76f0c))
* Redact The Upload Location In Rejection Errors (goharbor/harbor[#24068](https://github.com/container-registry/8gcr/issues/24068)) ([#1426](https://github.com/container-registry/8gcr/issues/1426)) ([29985f0](https://github.com/container-registry/8gcr/commit/29985f0e29f14be71c8f5ae50ba0308a8fb7841d))
* refactor: remove deprecated io/ioutil usage (goharbor/harbor[#23611](https://github.com/container-registry/8gcr/issues/23611)) ([82ab3b1](https://github.com/container-registry/8gcr/commit/82ab3b13f139d46a5b6a07167148216eaa728b0c))
* refactor: replace deprecated golang.org/x/net/context (goharbor/harbor[#23630](https://github.com/container-registry/8gcr/issues/23630)) ([a92ae76](https://github.com/container-registry/8gcr/commit/a92ae7683d81728bfaa4c3470bab63f01ea4c241))
* refactor: Resolve every project role's permissions from the database (goharbor/harbor[#24029](https://github.com/container-registry/8gcr/issues/24029)) ([#1287](https://github.com/container-registry/8gcr/issues/1287)) ([c30c0b3](https://github.com/container-registry/8gcr/commit/c30c0b3134904eb34528da4e1000c675493c13be))
* refactor: sanitize connection details in logs and enhance error message formatting (goharbor/harbor[#23878](https://github.com/container-registry/8gcr/issues/23878)) ([6da7d9b](https://github.com/container-registry/8gcr/commit/6da7d9bb32ddf51aa2971889bfd89e9fbd1daa1d))
* refactor(config): centralize registry HTTP client timeout ([4a0f675](https://github.com/container-registry/8gcr/commit/4a0f6753629429251db1da4e5db67c7312ec4352))
* refactor(p2p): improve HTTP client request logging and credential string formatting (goharbor/harbor[#23873](https://github.com/container-registry/8gcr/issues/23873)) ([8e47ad0](https://github.com/container-registry/8gcr/commit/8e47ad0714ddd13ae754351c980c9d29865da968))
* refactor(task): use Redis SET with SPOP for outdate execution status … ([594c228](https://github.com/container-registry/8gcr/commit/594c22889e513b785450fb6c0775fe7b678fe83e))
* Refine utils function IsLocalPath (goharbor/harbor[#23756](https://github.com/container-registry/8gcr/issues/23756)) ([95e331a](https://github.com/container-registry/8gcr/commit/95e331ab0c09de84623edb60e7872be9302cf885))
* Replace gopkg.in/yaml.v2 with github.com/goccy/go-yaml ([62f6d94](https://github.com/container-registry/8gcr/commit/62f6d94e86d40e5ffb66c17bf84e599efd573b1d))
* Set blob response headers before streaming the body (goharbor/harbor[#23374](https://github.com/container-registry/8gcr/issues/23374)) ([#498](https://github.com/container-registry/8gcr/issues/498)) ([878d3bf](https://github.com/container-registry/8gcr/commit/878d3bf997ff983d07b0033a7526d018db603f0f))
* test: accelerate flaky tests by removing time.Sleep (goharbor/harbor[#23692](https://github.com/container-registry/8gcr/issues/23692)) ([b7f4dd8](https://github.com/container-registry/8gcr/commit/b7f4dd8423004adf36344d58205211f1bd92cc88))
* test: eliminate arbitrary sleep delays in artifact DAO and gtask pool tests (goharbor/harbor[#23778](https://github.com/container-registry/8gcr/issues/23778)) ([#729](https://github.com/container-registry/8gcr/issues/729)) ([5916927](https://github.com/container-registry/8gcr/commit/5916927be5788c4f9e428505bda0c4df15daed8c))
* test: reduce arbitrary sleep delays in core auth and awsecr tests (goharbor/harbor[#23722](https://github.com/container-registry/8gcr/issues/23722)) ([45549f6](https://github.com/container-registry/8gcr/commit/45549f6fc9c902cf31359f1f80762fe9f265a319))
* Update and improve zh-TW Traditional Chinese locale ([1bed488](https://github.com/container-registry/8gcr/commit/1bed4888967e48de126e7cef890c2767fc24c1c3))
* Update artifact_accessory to add source column to identify accessory ([ac3a351](https://github.com/container-registry/8gcr/commit/ac3a35155efb0cb2feea8420b78f7c2dd4e4614e))
* update ECR adapter to allow for ecr-public to be mirored ([a3a52a7](https://github.com/container-registry/8gcr/commit/a3a52a7c744a11d75284733fa9315313a73c1502))
* Upgrade harbor go.mod OSS packages ([efca784](https://github.com/container-registry/8gcr/commit/efca784d71eb8c9ccc125690fe3c9f1dae64642c))


### Reverts

* Drop The Project-Admin Grant Guard ([#1137](https://github.com/container-registry/8gcr/issues/1137)) ([#1228](https://github.com/container-registry/8gcr/issues/1228)) ([e69e2c9](https://github.com/container-registry/8gcr/commit/e69e2c90342000c926ceb07acc5c7ef7aed27e4d))
* Drop The System Robot Project-Admin Grant Exemption ([#1212](https://github.com/container-registry/8gcr/issues/1212)) ([5ab2fb3](https://github.com/container-registry/8gcr/commit/5ab2fb3834b8163f52315b6459fa8d43539076a7))
* Durable Deletion Authority And Limit Developers To Reading Policies (Revert [#1164](https://github.com/container-registry/8gcr/issues/1164)) ([#1267](https://github.com/container-registry/8gcr/issues/1267)) ([f8625dd](https://github.com/container-registry/8gcr/commit/f8625ddf819c2b30074a73c7f6428e417eb14b21))


### Code Refactoring

* Bound Attestation Subject Lookups In The Index Abstractor ([5dc252d](https://github.com/container-registry/8gcr/commit/5dc252d69509bcafb78419ac32e91010e6f743fa))
* Complete YS review and update to ys-0.2.31 ([#672](https://github.com/container-registry/8gcr/issues/672)) ([3061c18](https://github.com/container-registry/8gcr/commit/3061c1869ab921531421ba86ebb6806a5498775f))
* Decouple The Lookup Budget From The Child Count And Cache Subjects ([7a7b308](https://github.com/container-registry/8gcr/commit/7a7b3080fd1659a7e34bdc4316c48aaf2fb1fbb9))
* Extract Manifest Abstraction Into A Registry ([e32dcbd](https://github.com/container-registry/8gcr/commit/e32dcbd8e4ec269e1b1e44fbbf01ea1726059e88))
* Fail Startup When A Manifest Abstractor Cannot Register ([40a463e](https://github.com/container-registry/8gcr/commit/40a463eba5581208de0d8c8432856f7e93791948))
* Match The Upstream Comments On AccessoryCandidate ([7fd676a](https://github.com/container-registry/8gcr/commit/7fd676a25b83b9c41f50c5d7ca230d98d6aa3484))
* Move Attestation Classification Into The Manifest Package ([3d699f5](https://github.com/container-registry/8gcr/commit/3d699f50d42a92f63f5929063a89a31ad16afbc1))
* Skip Building The Child List For Indexes Without Attestations ([b87515e](https://github.com/container-registry/8gcr/commit/b87515edebabff5a2ae69890e30d70390090dcbd))
* **task:** use Redis SET with SPOP for outdate execution status refresh ([594c228](https://github.com/container-registry/8gcr/commit/594c22889e513b785450fb6c0775fe7b678fe83e))


### Documentation

* Add publiccode.yml for public-sector software catalogues ([#811](https://github.com/container-registry/8gcr/issues/811)) ([91e9dfb](https://github.com/container-registry/8gcr/commit/91e9dfbb20635b393bec85511fa7fa1e1935d0dc))
* Adopt GitHub Private Vulnerability Reporting Workflow ([#477](https://github.com/container-registry/8gcr/issues/477)) ([90c135c](https://github.com/container-registry/8gcr/commit/90c135ca661a070cde943902fe8af3bd111e3f6d))
* Update Community Section In README ([#732](https://github.com/container-registry/8gcr/issues/732)) ([a83c9ce](https://github.com/container-registry/8gcr/commit/a83c9ce4740872eeaa49ed7c70edcaef5aea9db7))

## [2.15.14](https://github.com/container-registry/8gcr/compare/v2.15.13...v2.15.14) (2026-10-23)


### Bug Fixes

* Bump Go to 1.27.3 to distrust compromised eMudhra CAs (backport [#1305](https://github.com/container-registry/8gcr/issues/1305)) ([#1306](https://github.com/container-registry/8gcr/issues/1306)) ([a636767](https://github.com/container-registry/8gcr/commit/a636767cf352112e7a7937809103d8c490733da4))

## [2.15.13](https://github.com/container-registry/8gcr/compare/v2.15.12...v2.15.13) (2026-10-19)


### Reverts

* Durable Deletion Authority And Limit Developers To Reading Policies (Revert [#1171](https://github.com/container-registry/8gcr/issues/1171) / [#1164](https://github.com/container-registry/8gcr/issues/1164)) ([#1268](https://github.com/container-registry/8gcr/issues/1268)) ([20d7f0b](https://github.com/container-registry/8gcr/commit/20d7f0b8dacc548a9b60d4afbd012bc25f7ded04))

## [2.15.12](https://github.com/container-registry/8gcr/compare/v2.15.11...v2.15.12) (2026-10-14)


### Bug Fixes

* **db:** Add The Trusted Issuer Audience Column (backport [#1236](https://github.com/container-registry/8gcr/issues/1236)) ([#1239](https://github.com/container-registry/8gcr/issues/1239)) ([bf87416](https://github.com/container-registry/8gcr/commit/bf8741686559276029baf52123ce199787a19df7))
* **db:** Fill The Trusted Issuer Audience From Its Legacy aud Claim (backport [#1248](https://github.com/container-registry/8gcr/issues/1248)) ([#1249](https://github.com/container-registry/8gcr/issues/1249)) ([ac68e28](https://github.com/container-registry/8gcr/commit/ac68e286c0793496930f638ea639f9eeae67fc54))


### Reverts

* Drop The Project-Admin Grant Guard (backport [#1137](https://github.com/container-registry/8gcr/issues/1137) revert) ([#1227](https://github.com/container-registry/8gcr/issues/1227)) ([42badca](https://github.com/container-registry/8gcr/commit/42badcae7cdf8b38f888c3adc959d975840bfadd))

## [2.15.11](https://github.com/container-registry/8gcr/compare/v2.15.10...v2.15.11) (2026-10-09)


### Bug Fixes

* **contenttrust:** Allow The Legacy Signer Pull By Default (backport [#1191](https://github.com/container-registry/8gcr/issues/1191)) ([#1192](https://github.com/container-registry/8gcr/issues/1192)) ([3cd2204](https://github.com/container-registry/8gcr/commit/3cd2204cca88102e03f2a215bf1a4e574e42290f))
* **member:** Allow System Robots With All-Project Member Access To Grant Project-Admin (backport [#1210](https://github.com/container-registry/8gcr/issues/1210)) ([#1211](https://github.com/container-registry/8gcr/issues/1211)) ([a47bf61](https://github.com/container-registry/8gcr/commit/a47bf6193d8a470e575f37787b7b471ad15f736c))

## [2.15.10](https://github.com/container-registry/8gcr/compare/v2.15.9...v2.15.10) (2026-10-06)


### Bug Fixes

* **api:** Advertise only https in the OpenAPI spec ([#1097](https://github.com/container-registry/8gcr/issues/1097)) ([6d5e04c](https://github.com/container-registry/8gcr/commit/6d5e04c7f6a9d66966b0d9703cbc6f65ec4cd41f))
* **api:** Bound Audited And Manifest Request Bodies (backport [#1138](https://github.com/container-registry/8gcr/issues/1138)) ([#1170](https://github.com/container-registry/8gcr/issues/1170)) ([f0269d9](https://github.com/container-registry/8gcr/commit/f0269d9f52902d4fc94b72646de7899ebf2e494c))
* **api:** Use valid OpenAPI 2.0 numeric format values ([#1098](https://github.com/container-registry/8gcr/issues/1098)) ([74526dd](https://github.com/container-registry/8gcr/commit/74526dd68630059db79b4ceaa120b8cb7aa052ac))
* **authproxy:** Clear Leaked Local Sysadmin Flag In The http_auth /v2 Context (backport [#1128](https://github.com/container-registry/8gcr/issues/1128)) ([#1149](https://github.com/container-registry/8gcr/issues/1149)) ([f5af0e4](https://github.com/container-registry/8gcr/commit/f5af0e4f142bfc77c3baa405ecf7902cdf846e3f))
* Constrain Pagination Link Next URL To The Request Origin (backport [#1134](https://github.com/container-registry/8gcr/issues/1134)) ([#1157](https://github.com/container-registry/8gcr/issues/1157)) ([45f535c](https://github.com/container-registry/8gcr/commit/45f535c148c83264a673772f0e5c363116e2dd66))
* **core:** Serve the API docs page only when it is enabled ([#1096](https://github.com/container-registry/8gcr/issues/1096)) ([c587c03](https://github.com/container-registry/8gcr/commit/c587c034f9f12476f9975c1c857b570a80824307))
* **core:** Set Secure and SameSite on the session cookie ([#1102](https://github.com/container-registry/8gcr/issues/1102)) ([68e880b](https://github.com/container-registry/8gcr/commit/68e880b19223fc56f8226960eb7dbe4f0257b62c))
* **db:** Resolve the execution table through search_path in the revision guard (backport [#929](https://github.com/container-registry/8gcr/issues/929)) ([#933](https://github.com/container-registry/8gcr/issues/933)) ([6b05f65](https://github.com/container-registry/8gcr/commit/6b05f65db287ea5f07d112c4a00759382935fe76))
* **deps:** Bump OpenTelemetry To v1.46.0 ([#1114](https://github.com/container-registry/8gcr/issues/1114)) ([d5cfbc6](https://github.com/container-registry/8gcr/commit/d5cfbc6272b86896a355e243369675aff14a277d))
* **gc:** do not count blobs missing from storage as freed space ([#23972](https://github.com/container-registry/8gcr/issues/23972)) ([3188dc5](https://github.com/container-registry/8gcr/commit/3188dc5d79c663c9d682e32286c6f578c1dad387))
* **gc:** Use the current registry Redis URL for scheduled runs ([#1053](https://github.com/container-registry/8gcr/issues/1053)) ([3881368](https://github.com/container-registry/8gcr/commit/3881368d5681b7700b8ed38624ceebe2a16371ee))
* **immutable:** Evaluate All Repository And Tag Selectors (backport [#1139](https://github.com/container-registry/8gcr/issues/1139)) ([#1163](https://github.com/container-registry/8gcr/issues/1163)) ([189b785](https://github.com/container-registry/8gcr/commit/189b7852fa2845b788dd5003cf53fa37db7238d2))
* **jobservice:** Unschedule periodic policy by ID instead of score ([#1055](https://github.com/container-registry/8gcr/issues/1055)) ([9b4390f](https://github.com/container-registry/8gcr/commit/9b4390f05e94fac3e3f120652faf92428d5022df))
* Keep the HTTPS port in the portal redirect and healthcheck ([#1064](https://github.com/container-registry/8gcr/issues/1064)) ([e0ddbc7](https://github.com/container-registry/8gcr/commit/e0ddbc7f2c185de344938dcbef24847d73396464))
* **member:** Require Project-Admin Authority To Grant The Project-Admin Role (backport [#1137](https://github.com/container-registry/8gcr/issues/1137)) ([#1159](https://github.com/container-registry/8gcr/issues/1159)) ([55c454a](https://github.com/container-registry/8gcr/commit/55c454a5164cf5ee377e6891aacf33c7888370e4))
* Open the request transaction after the middlewares that read the DB ([#1058](https://github.com/container-registry/8gcr/issues/1058)) ([b90edaa](https://github.com/container-registry/8gcr/commit/b90edaaf6f07e292458bc08e30ec8b4b052fccd8))
* **orm:** Detach AfterCommit hooks from a cloned or copied context ([#1104](https://github.com/container-registry/8gcr/issues/1104)) ([a25448f](https://github.com/container-registry/8gcr/commit/a25448f2459a35e91c4bb61d4ebcc66e5139edbd))
* **policy:** Stop User-Agent From Bypassing Content-Trust And Vulnerability Policies (backport [#1130](https://github.com/container-registry/8gcr/issues/1130)) ([#1155](https://github.com/container-registry/8gcr/issues/1155)) ([21cd2c5](https://github.com/container-registry/8gcr/commit/21cd2c5273264373df9f2959e0e3972705ca1fb7))
* **portal:** Line Up the Authentication Tab Controls ([#1082](https://github.com/container-registry/8gcr/issues/1082)) ([f3715e5](https://github.com/container-registry/8gcr/commit/f3715e5058cbe11fda9bd70cafa9c2476fb0efbb))
* **quota:** Refresh usage before enforcing a changed hard limit (backport [#1123](https://github.com/container-registry/8gcr/issues/1123)) ([#1153](https://github.com/container-registry/8gcr/issues/1153)) ([37bdd35](https://github.com/container-registry/8gcr/commit/37bdd35855d01426a7d9dcad5d333684b79a397d))
* **rbac:** Stop Cover-All Robot Scope From Reaching Sub-Resources (backport [#1127](https://github.com/container-registry/8gcr/issues/1127)) ([#1148](https://github.com/container-registry/8gcr/issues/1148)) ([fd14a47](https://github.com/container-registry/8gcr/commit/fd14a476497a5b5b04627eca880eca438e8dabcd))
* **registry:** Reject Dot Segments In /v2/ Distribution Paths (backport [#1136](https://github.com/container-registry/8gcr/issues/1136)) ([#1160](https://github.com/container-registry/8gcr/issues/1160)) ([bbc907d](https://github.com/container-registry/8gcr/commit/bbc907d35e1b6dc38fdcd6f167d8ad8a63272285))
* **registry:** Validate Chunk-Upload Location Against The Registry Origin (backport [#1133](https://github.com/container-registry/8gcr/issues/1133)) ([#1156](https://github.com/container-registry/8gcr/issues/1156)) ([50148a8](https://github.com/container-registry/8gcr/commit/50148a81ee0d38b995cb959279e6613df1f66f57))
* **repoproxy:** query robot account to validate proxy session and fix unit tests ([aa33a5a](https://github.com/container-registry/8gcr/commit/aa33a5a0c1cc80077360a0441d8fbc9f88bdab8e))
* Require Sysadmin Identity For Grants (backport [#1135](https://github.com/container-registry/8gcr/issues/1135)) ([#1158](https://github.com/container-registry/8gcr/issues/1158)) ([6a76b10](https://github.com/container-registry/8gcr/commit/6a76b102ed67a6851027e45e3d651501cc9bdf5b))
* Resolve audit and auth lookups on the request's own DB connection ([#1099](https://github.com/container-registry/8gcr/issues/1099)) ([c902381](https://github.com/container-registry/8gcr/commit/c9023810fb0198d5fa71077694be744ffe343486))
* **retention:** Require Durable Deletion Authority (backport [#1164](https://github.com/container-registry/8gcr/issues/1164)) ([#1171](https://github.com/container-registry/8gcr/issues/1171)) ([22eb611](https://github.com/container-registry/8gcr/commit/22eb61171b5796e128459e8d1bbf08416338a539))
* **scanner:** Stop Filtering Scanner Registrations By access_cred (backport [#1129](https://github.com/container-registry/8gcr/issues/1129)) ([#1150](https://github.com/container-registry/8gcr/issues/1150)) ([cbc3f35](https://github.com/container-registry/8gcr/commit/cbc3f3596ae5c3e040912d83089cc849d0f18594))
* **scan:** Verify TLS And Bound Body On Scanner Bearer Token Request (backport [#1131](https://github.com/container-registry/8gcr/issues/1131)) ([#1151](https://github.com/container-registry/8gcr/issues/1151)) ([588ecd6](https://github.com/container-registry/8gcr/commit/588ecd6c3be2c3ff9fd8965c0ce847d7f64377cd))
* **scheduler:** Ignore randomized seconds when comparing cron ([#1054](https://github.com/container-registry/8gcr/issues/1054)) ([927e641](https://github.com/container-registry/8gcr/commit/927e6412cf82e5a4cfd90d511ed2e6a6ceeece36))
* **security:** Fail Closed When Auth Mode Lookup Fails (backport [#1132](https://github.com/container-registry/8gcr/issues/1132)) ([#1152](https://github.com/container-registry/8gcr/issues/1152)) ([c8e28a6](https://github.com/container-registry/8gcr/commit/c8e28a674f2c947ab58fb3e51201b234a0922f99))
* Send Cache-Control no-store On API And Static JSON Responses ([#1111](https://github.com/container-registry/8gcr/issues/1111)) ([42e8044](https://github.com/container-registry/8gcr/commit/42e8044cf49cc1c6ba447530c89ce1532d2da5e5))
* Send Referrer-Policy And Permissions-Policy From Portal And Core ([#1112](https://github.com/container-registry/8gcr/issues/1112)) ([99c97f4](https://github.com/container-registry/8gcr/commit/99c97f46682aaa53e321c91487498aacf3e32848))
* Send X-Content-Type-Options nosniff From Portal And Core ([#1110](https://github.com/container-registry/8gcr/issues/1110)) ([81975c6](https://github.com/container-registry/8gcr/commit/81975c690078d366ff2756513141fdadc2634d0a))
* Send X-Frame-Options And CSP frame-ancestors From Portal And Core ([#1109](https://github.com/container-registry/8gcr/issues/1109)) ([3cccf77](https://github.com/container-registry/8gcr/commit/3cccf77241bd102cb6dca32879c879a877ba6bdd))
* Serve user settings from memory, synced by Postgres change notifications ([#1057](https://github.com/container-registry/8gcr/issues/1057)) ([aa7fbc6](https://github.com/container-registry/8gcr/commit/aa7fbc6d81b3c3360a918e748ba493f06631b19e))
* Stop Scan All holding a pool connection per artifact ([#1100](https://github.com/container-registry/8gcr/issues/1100)) ([a127fdc](https://github.com/container-registry/8gcr/commit/a127fdcceb247b749c3dcbd3e9be17d4bf05976a))
* **webhook:** Block Private-Network Targets And Stop Reflecting Response Bodies (backport [#1140](https://github.com/container-registry/8gcr/issues/1140)) ([#1172](https://github.com/container-registry/8gcr/issues/1172)) ([fcffe07](https://github.com/container-registry/8gcr/commit/fcffe0704fceb67dea5080d26c470bb44e30c8fc))


### Performance Improvements

* **quota:** Coalesce per-request refresh through the deferred flush (backport [#719](https://github.com/container-registry/8gcr/issues/719)) ([#1126](https://github.com/container-registry/8gcr/issues/1126)) ([324f80a](https://github.com/container-registry/8gcr/commit/324f80a9a4b6f194e0c5565229f16f9c3ce2fcb5))
* **quota:** Skip usage reservation when hard limits are unlimited (backport [#734](https://github.com/container-registry/8gcr/issues/734)) ([#1120](https://github.com/container-registry/8gcr/issues/1120)) ([6e1b5b5](https://github.com/container-registry/8gcr/commit/6e1b5b5e8ba7af95b70a5b85d5fe00cdfad9b02a))
* Skip request-wide DB transaction for POST initiate blob upload ([#1059](https://github.com/container-registry/8gcr/issues/1059)) ([06f5ba8](https://github.com/container-registry/8gcr/commit/06f5ba8da666b660b659759d1f59006636ddc1ef))


### Upstream

* fix(gc): do not count blobs missing from storage as freed space (goharbor/harbor[#23972](https://github.com/container-registry/8gcr/issues/23972)) ([3188dc5](https://github.com/container-registry/8gcr/commit/3188dc5d79c663c9d682e32286c6f578c1dad387))
* fix(repoproxy): query robot account to validate proxy session (goharbor/harbor[#23776](https://github.com/container-registry/8gcr/issues/23776)) ([aa33a5a](https://github.com/container-registry/8gcr/commit/aa33a5a0c1cc80077360a0441d8fbc9f88bdab8e))
* refactor(p2p): Redact credentials in HTTP client logging (goharbor/harbor[#23873](https://github.com/container-registry/8gcr/issues/23873)) ([dcd74b7](https://github.com/container-registry/8gcr/commit/dcd74b716fb414d0ec8147ab58ef13d33d412867))
* Refine utils function IsLocalPath (goharbor/harbor[#23756](https://github.com/container-registry/8gcr/issues/23756)) ([9be4af4](https://github.com/container-registry/8gcr/commit/9be4af4892df03c2bb793ed3b63bdc3cb75b2506))
* Remove hardcoded credentials and prevent passwords in logs (goharbor/harbor[#23835](https://github.com/container-registry/8gcr/issues/23835)) ([61cbc87](https://github.com/container-registry/8gcr/commit/61cbc8795c7f138f135d21d1c0e2ad2ac5e88e3a))
* Sanitize connection details in logs (goharbor/harbor[#23878](https://github.com/container-registry/8gcr/issues/23878)) ([c4e3a96](https://github.com/container-registry/8gcr/commit/c4e3a96c731e73d47004000ffd652c52841bba97))


### Code Refactoring

* **p2p:** improve HTTP client request logging and credential string formatting ([#23873](https://github.com/container-registry/8gcr/issues/23873)) ([dcd74b7](https://github.com/container-registry/8gcr/commit/dcd74b716fb414d0ec8147ab58ef13d33d412867))
* sanitize connection details in logs and enhance error message formatting ([#23878](https://github.com/container-registry/8gcr/issues/23878)) ([c4e3a96](https://github.com/container-registry/8gcr/commit/c4e3a96c731e73d47004000ffd652c52841bba97))

## [2.15.9](https://github.com/container-registry/8gcr/compare/v2.15.8...v2.15.9) (2026-09-16)


### Bug Fixes

* **api:** Reject query operands the column cannot take (backport [#925](https://github.com/container-registry/8gcr/issues/925)) ([30d06ea](https://github.com/container-registry/8gcr/commit/30d06ea8c0f63d32334ffa413fe945fba5c8d141))
* **compose:** Preserve the request port in the nginx Host header ([#926](https://github.com/container-registry/8gcr/issues/926)) ([310d6e0](https://github.com/container-registry/8gcr/commit/310d6e028ee84d0e11d6f9b3c30d0d7f5e6e9b37))
* **db:** Widen execution.revision to bigint (backport [#924](https://github.com/container-registry/8gcr/issues/924)) ([1d5719e](https://github.com/container-registry/8gcr/commit/1d5719ee49c069dd225301339d2baa393bb4a3c1))
* **deps:** Bump go dependencies minor versions (backport [#895](https://github.com/container-registry/8gcr/issues/895)) ([#899](https://github.com/container-registry/8gcr/issues/899)) ([a4b7e1c](https://github.com/container-registry/8gcr/commit/a4b7e1c644a67c0fa354d8b7ba6ad51a9459cb60))
* **deps:** Bump vendored builds: trivy 0.74.0, adapter v0.41.0, pin cleanup (backport [#893](https://github.com/container-registry/8gcr/issues/893)) ([#898](https://github.com/container-registry/8gcr/issues/898)) ([5bcfece](https://github.com/container-registry/8gcr/commit/5bcfece8a4dcfebb270633393bd5b0657769ff51))
* **deps:** Upgrade Go to 1.26.8 (backport [#892](https://github.com/container-registry/8gcr/issues/892)) ([#897](https://github.com/container-registry/8gcr/issues/897)) ([ff01ea1](https://github.com/container-registry/8gcr/commit/ff01ea16f3687806d71523e0005602962c931af5))
* **quota:** Enable retry backoff on quota usage updates (backport [#716](https://github.com/container-registry/8gcr/issues/716)) ([75fab53](https://github.com/container-registry/8gcr/commit/75fab53f4f00b02c147826422fcf79d9fc901933))
* **registry:** Answer 400 when the endpoint URL cannot be reached ([#923](https://github.com/container-registry/8gcr/issues/923)) ([07d4436](https://github.com/container-registry/8gcr/commit/07d4436f9517460098e6ad7ac46e7077ecf61704))
* **replication:** Normalise CORE_URL comparison in isLocalHarbor ([#873](https://github.com/container-registry/8gcr/issues/873)) ([49cd3cb](https://github.com/container-registry/8gcr/commit/49cd3cba8f093d5b880ff0d4c07b0d3aa842d0a3))
* **scan:** Keep the last report when the raw report is empty (backport [#863](https://github.com/container-registry/8gcr/issues/863)) ([1433e30](https://github.com/container-registry/8gcr/commit/1433e30fd8eadc1818de1f64f694ca974ea5ce5f))


### Upstream

* add size limit for audit log payload (goharbor/harbor[#23755](https://github.com/container-registry/8gcr/issues/23755)) ([45e97fd](https://github.com/container-registry/8gcr/commit/45e97fd48773e414c62d31f8161ea2a7a6444d2c))
* fix(i18n): improve Korean translation of FULL_NAME (goharbor/harbor[#22701](https://github.com/container-registry/8gcr/issues/22701)) ([9ea0d71](https://github.com/container-registry/8gcr/commit/9ea0d718e72e7d9cf58a649be0bbe05fb8f6f47d))
* Prevent 500 if no project members have been provided (goharbor/harbor[#23642](https://github.com/container-registry/8gcr/issues/23642)) ([c518ae7](https://github.com/container-registry/8gcr/commit/c518ae7b13e8d5bc0a5910c57d6066fca73ea426))

## [2.15.8](https://github.com/container-registry/8gcr/compare/v2.15.7...v2.15.8) (2026-08-26)


### Features

* Replace ValidateHTTPURL with schema-aware ValidateURL ([#744](https://github.com/container-registry/8gcr/issues/744)) ([e7e4729](https://github.com/container-registry/8gcr/commit/e7e4729d3580f9c4072820b0dfa8aeaca66364d3))


### Bug Fixes

* Backport Authoritative Harbor Next Schema Reconciliation ([#711](https://github.com/container-registry/8gcr/issues/711), [#722](https://github.com/container-registry/8gcr/issues/722)) ([#733](https://github.com/container-registry/8gcr/issues/733)) ([5cce3a3](https://github.com/container-registry/8gcr/commit/5cce3a3e1e02867177f0ba47176b360d7dbc70d3))
* **orm:** Discard AfterCommit hooks of a rolled-back savepoint ([#598](https://github.com/container-registry/8gcr/issues/598)) ([d9d76de](https://github.com/container-registry/8gcr/commit/d9d76de3c88d67105e37a80d2b5427c98d16946e))
* Reset retired commercial schema version 182 before migration ([#748](https://github.com/container-registry/8gcr/issues/748)) ([070426e](https://github.com/container-registry/8gcr/commit/070426ea4972776c13f4c8073e0b26fab6b1dfa2))


### Upstream

* chore(deps): bump Go modules to fix known vulnerabilities (goharbor/harbor[#23720](https://github.com/container-registry/8gcr/issues/23720)) ([442b6df](https://github.com/container-registry/8gcr/commit/442b6df1d77e29a7ddc939d5aa3c932ffec24907))
* chore(deps): revert github.com/gorilla/csrf to v1.7.2 (goharbor/harbor[#23759](https://github.com/container-registry/8gcr/issues/23759)) ([18decf5](https://github.com/container-registry/8gcr/commit/18decf52f69d6fc7b5e4622975d8b35dac369fe6))
* chore(deps): update go.mod dependencies to patch versions (goharbor/harbor[#23751](https://github.com/container-registry/8gcr/issues/23751)) ([6cfcba3](https://github.com/container-registry/8gcr/commit/6cfcba34d2ea9bfad63b7a6eb789359ccba83eaa))
* feat(ui): support advanced proxy cache configurations in UI (goharbor/harbor[#23536](https://github.com/container-registry/8gcr/issues/23536)) ([7bbcbd4](https://github.com/container-registry/8gcr/commit/7bbcbd47a7097f8bcc02474e9df70506785a5339))

## [2.15.7](https://github.com/container-registry/8gcr/compare/v2.15.6...v2.15.7) (2026-08-24)


### Bug Fixes

* Harden Proxy Cache Repository Filter Validation ([#654](https://github.com/container-registry/8gcr/issues/654)) ([debbe35](https://github.com/container-registry/8gcr/commit/debbe350af0a7f4b6e5457f70b8eedd099a8491c))
* Prevent 500 on invalid query input ([766a4eb](https://github.com/container-registry/8gcr/commit/766a4ebbe650bbd26ab60cd0f9233dbf50642b73))
* **registry:** prevent JobserviceSecret and stored credential exfiltration ([1e2dae4](https://github.com/container-registry/8gcr/commit/1e2dae4b216ec635c8b937e5526b68e597100843))
* Removed redis URL from error logs exposing potentional redis password ([0da7ccc](https://github.com/container-registry/8gcr/commit/0da7cccc2ccc7fe3544ebe2561290b344d8ae5ed))
* Show Ellipsis For Truncated Tags In Artifact List ([#666](https://github.com/container-registry/8gcr/issues/666)) ([3d9e1f7](https://github.com/container-registry/8gcr/commit/3d9e1f7aa676dfce47c101cb5e53551a248b827b))


### Upstream

* feat(backend): Implement Proxy Cache Repository Filter API (goharbor/harbor[#23527](https://github.com/container-registry/8gcr/issues/23527)) ([#653](https://github.com/container-registry/8gcr/issues/653)) ([3a144ff](https://github.com/container-registry/8gcr/commit/3a144ffb24bd632533f9c50b4f0e8de1164759fc))
* fix: Add \n to the escape pattern (goharbor/harbor[#23697](https://github.com/container-registry/8gcr/issues/23697)) ([43f6c53](https://github.com/container-registry/8gcr/commit/43f6c535b5b604b7b567371de6dd5aee85bb83f2))
* fix: Add missing validation when creating a rb account (goharbor/harbor[#23691](https://github.com/container-registry/8gcr/issues/23691)) ([10cc1ba](https://github.com/container-registry/8gcr/commit/10cc1ba073e19362ad107cae83c2fd872fec1a49))
* fix: allow resizing of the SBOM column in artifact table (goharbor/harbor[#23646](https://github.com/container-registry/8gcr/issues/23646)) ([a8695e5](https://github.com/container-registry/8gcr/commit/a8695e57af8432196185a8eedc41050c4ff245f5))
* fix: convert setup_timestamp, status_revision, and revision columns to bigint to avoid Y2K38 overflow ([#23711](https://github.com/container-registry/8gcr/issues/23711)) (goharbor/harbor[#23718](https://github.com/container-registry/8gcr/issues/23718)) ([9b2a0ab](https://github.com/container-registry/8gcr/commit/9b2a0aba20278ced8ddec476efb7af36dc81906e))
* fix: neutralize CSV formula in scan export (goharbor/harbor[#23677](https://github.com/container-registry/8gcr/issues/23677)) ([6089668](https://github.com/container-registry/8gcr/commit/6089668b8569156eb0d22201260cc89dffd622d9))
* fix: Prevent 500 on invalid query input for robot accounts (goharbor/harbor[#23670](https://github.com/container-registry/8gcr/issues/23670)) ([766a4eb](https://github.com/container-registry/8gcr/commit/766a4ebbe650bbd26ab60cd0f9233dbf50642b73))
* fix: Prevent redis pw exposure in error logs (goharbor/harbor[#23657](https://github.com/container-registry/8gcr/issues/23657)) ([0da7ccc](https://github.com/container-registry/8gcr/commit/0da7cccc2ccc7fe3544ebe2561290b344d8ae5ed))
* fix: use errors.Is for sentinel error checks in usergroup controller (goharbor/harbor[#23636](https://github.com/container-registry/8gcr/issues/23636)) ([da547b4](https://github.com/container-registry/8gcr/commit/da547b4eb18e96d4eaf7badd53b5db8478180885))
* fix(registry): Refactor registry update handling to improve URL validation (goharbor/harbor[#23671](https://github.com/container-registry/8gcr/issues/23671)) ([1e2dae4](https://github.com/container-registry/8gcr/commit/1e2dae4b216ec635c8b937e5526b68e597100843))
* fix(repoproxy): prevent proxy-cache poisoning via robot-name prefix (goharbor/harbor[#23675](https://github.com/container-registry/8gcr/issues/23675)) ([7897002](https://github.com/container-registry/8gcr/commit/78970025f0f476a067a083ae4d8ae388860c9737))
* test: accelerate flaky tests by removing time.Sleep (goharbor/harbor[#23692](https://github.com/container-registry/8gcr/issues/23692)) ([9530feb](https://github.com/container-registry/8gcr/commit/9530feb5671611bf38eae842e7374ea41736b01f))
* test: reduce arbitrary sleep delays in core auth and awsecr tests (goharbor/harbor[#23722](https://github.com/container-registry/8gcr/issues/23722)) ([c13ca29](https://github.com/container-registry/8gcr/commit/c13ca2931a74021045bd9ce5ff83efe5e449676d))

## [2.15.6](https://github.com/container-registry/8gcr/compare/v2.15.5...v2.15.6) (2026-08-18)


### Bug Fixes

* **scan:** make vulnerability report persistence idempotent ([#259](https://github.com/container-registry/8gcr/issues/259)) ([2783f46](https://github.com/container-registry/8gcr/commit/2783f46e46cf74939b94e06ec53449fe573ea570))


### Upstream

* fix: use LEFT JOIN in projectBasicSQL to include projects without quota records (goharbor/harbor[#23520](https://github.com/container-registry/8gcr/issues/23520)) ([#522](https://github.com/container-registry/8gcr/issues/522)) ([4e7c513](https://github.com/container-registry/8gcr/commit/4e7c5131b1a3b8b8517cfe3deabd9c4b2b75eb89))
* refactor: remove deprecated io/ioutil usage (goharbor/harbor[#23611](https://github.com/container-registry/8gcr/issues/23611)) ([210e54a](https://github.com/container-registry/8gcr/commit/210e54a0a98c1190637f949735a34409cad5ca06))
* refactor: replace deprecated golang.org/x/net/context (goharbor/harbor[#23630](https://github.com/container-registry/8gcr/issues/23630)) ([9ab2392](https://github.com/container-registry/8gcr/commit/9ab23927344c14b786e45a3c9e3b3df86c90249d))

## [2.15.5](https://github.com/container-registry/8gcr/compare/v2.15.4...v2.15.5) (2026-08-07)


### Bug Fixes

* **scan:** Keep SBOM accessory push on the local registry when CORE_URL has no port ([#465](https://github.com/container-registry/8gcr/issues/465)) ([85edefa](https://github.com/container-registry/8gcr/commit/85edefac288b62f88ad3f774b6a8b72aa97cf8d8))
* **security:** avoid audit event panic on nil user data ([#402](https://github.com/container-registry/8gcr/issues/402)) ([1013a93](https://github.com/container-registry/8gcr/commit/1013a93eabaf397e0a098089bc617663b53fffa2))


### Upstream

* Add a size limit for manifest uploads (goharbor/harbor[#23500](https://github.com/container-registry/8gcr/issues/23500)) ([#440](https://github.com/container-registry/8gcr/issues/440)) ([e4cf7d4](https://github.com/container-registry/8gcr/commit/e4cf7d47a75973fc862629db046d902a8d0bde22))
* fix: add registry component to proxy configuration support (goharbor/harbor[#23437](https://github.com/container-registry/8gcr/issues/23437)) ([#472](https://github.com/container-registry/8gcr/issues/472)) ([cfab275](https://github.com/container-registry/8gcr/commit/cfab275b53df376c14f43a63dbaab3c9b9726af3))
* fix: address unsafe type assertions causing potential panics across packages (goharbor/harbor[#23571](https://github.com/container-registry/8gcr/issues/23571)) ([#475](https://github.com/container-registry/8gcr/issues/475)) ([8b3577d](https://github.com/container-registry/8gcr/commit/8b3577d97755bc0e92ba3121338a469c4a3e085f))
* fix: guard against division by zero when merging scan report summaries (goharbor/harbor[#23572](https://github.com/container-registry/8gcr/issues/23572)) ([#476](https://github.com/container-registry/8gcr/issues/476)) ([d3526e9](https://github.com/container-registry/8gcr/commit/d3526e9ea9ef08479e7084667feeb8b66b275782))
* fix: validate max_upstream_conn values on the backend ([#508](https://github.com/container-registry/8gcr/issues/508)) ([d05ac4c](https://github.com/container-registry/8gcr/commit/d05ac4c74e80f4723cd6b47a6a095702d4774751))
* fix(cache): replace keyMutex with singleflight and avoid canceling cache (goharbor/harbor[#23336](https://github.com/container-registry/8gcr/issues/23336)) ([#377](https://github.com/container-registry/8gcr/issues/377)) ([6db4cad](https://github.com/container-registry/8gcr/commit/6db4cadfcf9d004c3ce2da1f7a03d6bad0d5eb7a))
* fix(cnai-parser): enforce actual byte limit to prevent decompression (goharbor/harbor[#23497](https://github.com/container-registry/8gcr/issues/23497)) ([#503](https://github.com/container-registry/8gcr/issues/503)) ([95c7c5c](https://github.com/container-registry/8gcr/commit/95c7c5c918f12597e7e20a0f1e643adad62d4f3a))
* fix(replication): fix incorrect error propagation in getAccessoryArts (goharbor/harbor[#23569](https://github.com/container-registry/8gcr/issues/23569)) ([#473](https://github.com/container-registry/8gcr/issues/473)) ([ea25d3a](https://github.com/container-registry/8gcr/commit/ea25d3a5c7ed8738ec60ca6d6d23c319bfee98ab))
* fix(retention): avoid stripping repository path twice (goharbor/harbor[#23546](https://github.com/container-registry/8gcr/issues/23546)) ([#470](https://github.com/container-registry/8gcr/issues/470)) ([792c7f3](https://github.com/container-registry/8gcr/commit/792c7f392f1ce938033cdab7d259e592e8891d58))
* Set blob response headers before streaming the body (goharbor/harbor[#23374](https://github.com/container-registry/8gcr/issues/23374)) ([#498](https://github.com/container-registry/8gcr/issues/498)) ([cfc6f34](https://github.com/container-registry/8gcr/commit/cfc6f342f5128d75f580f99561d9e9acf767439f))

## [2.15.4](https://github.com/container-registry/8gcr/compare/v2.15.3...v2.15.4) (2026-07-30)


### Features

* **ci:** Add Zero CVE Pipeline ([#359](https://github.com/container-registry/8gcr/issues/359)) ([a435200](https://github.com/container-registry/8gcr/commit/a435200ec042114573e566a28dfa5653c590830c))
* **lint:** Add Go Quality Linters ([#325](https://github.com/container-registry/8gcr/issues/325)) ([0dfb924](https://github.com/container-registry/8gcr/commit/0dfb9245e50882fb43a59161c80b4dc20f0371cb))


### Bug Fixes

* add missing release cherry-pick updates ([fa878ce](https://github.com/container-registry/8gcr/commit/fa878cea3acc3a9cfd80d8ebd78328915e5ddd82))
* Address upstream sync review feedback ([d12027a](https://github.com/container-registry/8gcr/commit/d12027a66a6d64eb476a86cde6aa4c68b2787dbf))
* Bound Proxy-Cache Background Goroutines To Prevent Leak ([#392](https://github.com/container-registry/8gcr/issues/392)) ([b49cb66](https://github.com/container-registry/8gcr/commit/b49cb661648552c5eb3835d346c1b47efbb0d349))
* Cache the Scannability Lookups Per Artifact-List Request ([#212](https://github.com/container-registry/8gcr/issues/212)) ([#417](https://github.com/container-registry/8gcr/issues/417))  ([0f3c907](https://github.com/container-registry/8gcr/commit/0f3c907eebfee3dc18bca985fd3b96b79434394b))
* constrain /registries/ping to saved registry settings ([#403](https://github.com/container-registry/8gcr/issues/403)) ([5c66e6e](https://github.com/container-registry/8gcr/commit/5c66e6ef32e72f694ab81d3d87e450d77f62abc6))
* **deps:** Align release Go toolchain version ([581d294](https://github.com/container-registry/8gcr/commit/581d29469e5fe559c0909674f39d4ce8f6f7ecdb))
* **deps:** Bump Harbor Scanner Trivy To v0.38.1 ([#416](https://github.com/container-registry/8gcr/issues/416)) ([f8ba5dd](https://github.com/container-registry/8gcr/commit/f8ba5ddaa9474130fda2ee763c239563965cbc84))
* **deps:** Remediate zero CVE findings ([#467](https://github.com/container-registry/8gcr/issues/467)) ([6024f59](https://github.com/container-registry/8gcr/commit/6024f59fd0cb206482aa83bb1453ddd972a72c51))
* **deps:** Remediate zero CVE findings ([#509](https://github.com/container-registry/8gcr/issues/509)) ([3835a22](https://github.com/container-registry/8gcr/commit/3835a22b49e27ed11d857d3bcc28122297025ad5))
* **deps:** Remediate zero CVE findings ([#516](https://github.com/container-registry/8gcr/issues/516)) ([b38030d](https://github.com/container-registry/8gcr/commit/b38030d3a111e2f60a7f25953237f330ee02a872))
* **deps:** Resolve Non-UI CVEs ([#374](https://github.com/container-registry/8gcr/issues/374)) ([c505d9d](https://github.com/container-registry/8gcr/commit/c505d9d13fa343a6b993c7a2d8fa649cabff818f))
* max_upstream_conn validation bugs ([7c9bc73](https://github.com/container-registry/8gcr/commit/7c9bc739448bcbbe831f9d95bad79ce5a694145e))
* nil deref in StopScanArtifact scan type param ([a96cd4c](https://github.com/container-registry/8gcr/commit/a96cd4c5a854d63fc99b479ddcb1e2b509ba2054))
* propagate CSV marshal error in scan data export ([aec93bc](https://github.com/container-registry/8gcr/commit/aec93bccef2ea00fbf227df463beed2b5d45d669))
* Remove unintended 2.16 accessory migration from release 2.15 ([#514](https://github.com/container-registry/8gcr/issues/514)) ([55b36a2](https://github.com/container-registry/8gcr/commit/55b36a2e5151fd5fc4760efda49f267c50f1e617))
* Resolve Upstream Sync Review Inconsistencies ([e2b0114](https://github.com/container-registry/8gcr/commit/e2b01145ae24ebc704aa90f4685e2e4561cd3362))
* Restore Buildable Trivy Adapter Pin ([32cb24e](https://github.com/container-registry/8gcr/commit/32cb24e44578b7aa0a92d368606fa8cbf025b6ca))
* **ui:** remove hardcoded SBOM permission override ([f601f38](https://github.com/container-registry/8gcr/commit/f601f381c25abef13ea7c1b7892bb6f7bf465052)), closes [#23218](https://github.com/container-registry/8gcr/issues/23218)
* Update Harbor Satellite adapter for referrers ([983961e](https://github.com/container-registry/8gcr/commit/983961e99df4e8dff593a9a4bb696acfa5530d52))


### Upstream

* 【fix issue 22865】TCR provider adaptor can't parse intertional secret ID ([950e99e](https://github.com/container-registry/8gcr/commit/950e99edd036e920769ccf31c61fef3127795847))
* Add ListReferrers API to registry client and update parseScopes ([894b72e](https://github.com/container-registry/8gcr/commit/894b72ebe8c968b9c390db3424da38058b9c58f0))
* bump Go version from 1.25.7 to 1.26.3 ([bfba61b](https://github.com/container-registry/8gcr/commit/bfba61b14bcc5f23da4d0f0fa27e4a9541cfe6da))
* Bump trivy to v0.71.1 and trivy adapter to v0.37.1-rc.1 ([4be2f6f](https://github.com/container-registry/8gcr/commit/4be2f6f0d0a97966be0511a3a05fc93c644200a7))
* chore: update Trivy adapter version to v0.37.1 ([3ddc073](https://github.com/container-registry/8gcr/commit/3ddc0737477aa332bb2cb6fe546b4d06d9e9780f))
* feat(acr): add artifact to supported resource types ([488ec17](https://github.com/container-registry/8gcr/commit/488ec179e10c75ee17f4c46e4765f72c168212ad))
* fix: Add i18n keys and missing translations ([56bd32f](https://github.com/container-registry/8gcr/commit/56bd32f3cf54f787bac64fd5a8afe265c9526a55))
* fix: Bump repository update_time on tag and artifact changes ([94933ed](https://github.com/container-registry/8gcr/commit/94933edd19321c352abc4ff194cc19f6b5952bcc))
* fix: correct max_upstream_conn validation and disabled bindings ([7c9bc73](https://github.com/container-registry/8gcr/commit/7c9bc739448bcbbe831f9d95bad79ce5a694145e))
* fix: Disallow Empty `robot_name_prefix` to prevent OIDC CLI login from being blocked ([14ce6f2](https://github.com/container-registry/8gcr/commit/14ce6f2e290000ae44eeface17f256a48f877427))
* fix: duplicated "by" in beego ORM TableName comments ([51bc61c](https://github.com/container-registry/8gcr/commit/51bc61cfb3f072c74430df92855081ff35f3ebbb))
* fix: enable chunked blob upload for Azure ACR replication ([d0ce3f2](https://github.com/container-registry/8gcr/commit/d0ce3f22c77d2b2e7a4d334e509decc57eef308d))
* fix: Fix potential SQLi ([d4262e4](https://github.com/container-registry/8gcr/commit/d4262e447eed527d328cbb58288f31897c027a02))
* fix: Fix theoretical timing vulnerability (goharbor/harbor[#23433](https://github.com/container-registry/8gcr/issues/23433)) ([#378](https://github.com/container-registry/8gcr/issues/378)) ([60411b7](https://github.com/container-registry/8gcr/commit/60411b7da3fa664fbbc8ee666157e352c286c2c5))
* fix: propagate CSV marshal errors in scan data export ([aec93bc](https://github.com/container-registry/8gcr/commit/aec93bccef2ea00fbf227df463beed2b5d45d669))
* fix: skip corrupted encrypted config values on decryption failure ([9db88ca](https://github.com/container-registry/8gcr/commit/9db88cab7b6da45686639b509b30a4ae2ceb670a))
* fix: use validated scan type in StopScanArtifact ([#367](https://github.com/container-registry/8gcr/issues/367)) ([a96cd4c](https://github.com/container-registry/8gcr/commit/a96cd4c5a854d63fc99b479ddcb1e2b509ba2054))
* fix(ecr): use amazonaws.com.cn domain for AWS China region endpoints ([561a432](https://github.com/container-registry/8gcr/commit/561a4321a46c5bc3bd027103706c8a286afd89c8))
* fix(i18n): localize max upstream connection placeholder ([5b390f6](https://github.com/container-registry/8gcr/commit/5b390f62a047125340cb72a404efaec2df7859ce))
* fix(portal): remove temporary SBOM permission override ([f601f38](https://github.com/container-registry/8gcr/commit/f601f381c25abef13ea7c1b7892bb6f7bf465052))
* fix(security): validate blob-mount source project and reject tokens missing iat ([6dbfdf8](https://github.com/container-registry/8gcr/commit/6dbfdf8094b2cf8ef35733f04ecbe6c52bbbefd5))
* fix(ui): Update bindings in Project Policy Config ([35c7b94](https://github.com/container-registry/8gcr/commit/35c7b94f21bc4e68298479c8e0fef611b0849388))
* fix(ui): use selected tag for pull command copy ([e399711](https://github.com/container-registry/8gcr/commit/e39971199fcca424c50462a788bf3f028c02badf))
* Fix/api completeness (goharbor/harbor[#23476](https://github.com/container-registry/8gcr/issues/23476)) ([#432](https://github.com/container-registry/8gcr/issues/432)) ([0e44fca](https://github.com/container-registry/8gcr/commit/0e44fca2834a7135559738f47f603d94b653c656))
* Harden crypto usage and drop unused SMTP package ([48e8fd6](https://github.com/container-registry/8gcr/commit/48e8fd67132e25a7e9e755d6a1489019cafc9a4a))
* perf(replication): filter event policies in query ([cad48ed](https://github.com/container-registry/8gcr/commit/cad48ed366af053ac748bf666d6df1e2e07a6956))
* refactor(config): centralize registry HTTP client timeout ([37a1b3c](https://github.com/container-registry/8gcr/commit/37a1b3c9416b37a0cfe1dcc276797756f97132b1))
* refactor(task): use Redis SET with SPOP for outdate execution status … ([1b7f4e1](https://github.com/container-registry/8gcr/commit/1b7f4e1d9d431ec520a2372ef88d435d05a9969e))
* Replace gopkg.in/yaml.v2 with github.com/goccy/go-yaml ([9f3f58e](https://github.com/container-registry/8gcr/commit/9f3f58e9b3dab32ea009a6d5e7f3a085857c6705))
* Update and improve zh-TW Traditional Chinese locale ([8c354ef](https://github.com/container-registry/8gcr/commit/8c354efd111c6a0937b310175c64d88ccd8c6a6e))
* Update artifact_accessory to add source column to identify accessory ([aa455ab](https://github.com/container-registry/8gcr/commit/aa455abf592fe5ff43854e38dcc0b32900ea0712))
* update ECR adapter to allow for ecr-public to be mirrored ([b4c3c66](https://github.com/container-registry/8gcr/commit/b4c3c66b0c8ec0e2c8ce17b03b360d0fe6389b39))
* Upgrade harbor go.mod OSS packages ([dbceb18](https://github.com/container-registry/8gcr/commit/dbceb1810419b304b6342bb8ae6427227ea58b18))


### Code Refactoring

* **task:** use Redis SET with SPOP for outdate execution status refresh ([1b7f4e1](https://github.com/container-registry/8gcr/commit/1b7f4e1d9d431ec520a2372ef88d435d05a9969e))

## [2.15.3](https://github.com/container-registry/8gcr/compare/v2.15.2...v2.15.3) (2026-06-23)


### Bug Fixes

* **core:** Reduce auth-failure log noise and skip basic auth for non-admin in OIDC/LDAP/UAA ([#314](https://github.com/container-registry/8gcr/issues/314)) ([c957b8a](https://github.com/container-registry/8gcr/commit/c957b8ad5c118cb63d81d7be4a509d0971e51fd7))
* Invalid UTF-8 Input Should not Cause HTTP 500 Errors ([#344](https://github.com/container-registry/8gcr/issues/344)) ([e931400](https://github.com/container-registry/8gcr/commit/e9314001f7daa0133fde782a1f7745ab30a75e7b))
* **ldap:** Use custom orm.ReadOrCreate to prevent LDAP login failure ([#341](https://github.com/container-registry/8gcr/issues/341)) ([5426f9b](https://github.com/container-registry/8gcr/commit/5426f9b62652aa79bb8488436c740dbac9c4c1d5))
* Return 404 For Missing Repository Artifacts ([#342](https://github.com/container-registry/8gcr/issues/342)) ([bb81448](https://github.com/container-registry/8gcr/commit/bb81448d4a77aea46eff45073b4522826490b54c))


### Performance Improvements

* **core:** Avoid eager structured-logger build on demoted auth-failure logs ([#319](https://github.com/container-registry/8gcr/issues/319)) ([7702de0](https://github.com/container-registry/8gcr/commit/7702de0b24cc633bbb2118dc5951c75b198eeb47))

## [2.15.2](https://github.com/container-registry/8gcr/compare/v2.15.1...v2.15.2) (2026-06-16)


### Bug Fixes

* **cache:** Defer Cache Eviction Until After Commit And Make Retry Context-Aware ([#310](https://github.com/container-registry/8gcr/issues/310)) ([00e5d12](https://github.com/container-registry/8gcr/commit/00e5d12f2a0ab098c3e19f7273acfd530f6eca1a))
* **cache:** replace keyMutex with singleflight and avoid canceling cache Save (upstream [#23336](https://github.com/container-registry/8gcr/issues/23336)) ([#307](https://github.com/container-registry/8gcr/issues/307)) ([c28cbd4](https://github.com/container-registry/8gcr/commit/c28cbd4e97ec37b649d41ebc50f5187e74a05071))
* Point More Info Link to 8GCR ([#295](https://github.com/container-registry/8gcr/issues/295)) ([09f0b9a](https://github.com/container-registry/8gcr/commit/09f0b9a089b1ff8a9668c460e1d967bcede7eb1a))
* Prevent Core FD/Goroutine Leak When Registry Is Unresponsive ([#306](https://github.com/container-registry/8gcr/issues/306)) ([49f24ab](https://github.com/container-registry/8gcr/commit/49f24ab12d9e809730f3ebc0d786d59525e80c10))
* Restore 0171 Migration For Upstream 2.14.x Upgrade Path ([#296](https://github.com/container-registry/8gcr/issues/296)) ([145d1f3](https://github.com/container-registry/8gcr/commit/145d1f3686d498ac7679dab85b9060480449610f))

## [2.15.1](https://github.com/container-registry/8gcr/compare/v2.15.0...v2.15.1) (2026-06-11)


### Bug Fixes

* Install gh CLI in release workflow ([ac3c546](https://github.com/container-registry/8gcr/commit/ac3c546b9632376ce995bf896c871464a55bc57b))
* Preserve categorized release notes ([#215](https://github.com/container-registry/8gcr/issues/215)) ([489e9f0](https://github.com/container-registry/8gcr/commit/489e9f0dd0260bb5a7949be5ca659cd9da9c761a))
* Push Trivy Adapter Images Without Harbor Prefix ([#227](https://github.com/container-registry/8gcr/issues/227)) ([bbef5c1](https://github.com/container-registry/8gcr/commit/bbef5c183074c1c3fa4b1db8f09dabe400c279e6))
* Update release-please-config-maintenance.json ([#278](https://github.com/container-registry/8gcr/issues/278)) ([ed8e7bb](https://github.com/container-registry/8gcr/commit/ed8e7bb2feed8f044de5a137ca163ae4b98830a8))


### Upstream

* Call /v2/auth/token api to get bearer token for dockerhub adapter ([74437f2](https://github.com/container-registry/8gcr/commit/74437f248c35bdadccdec3588053f8cab47f5b39))
* feat(gc): use human-readable sizes in GC log messages ([b9f8766](https://github.com/container-registry/8gcr/commit/b9f87667341b4e13e820fa664b1612565aa978a5))
* feat(session): prevent background polling from renewing session TTL ([24c5294](https://github.com/container-registry/8gcr/commit/24c52945981a30061b64a5c9d05d4f3f17091ddd))
* Fix issue related to scanner API ([fd908a9](https://github.com/container-registry/8gcr/commit/fd908a9955951c40cb1623d3b538e4818e2712f5))
* fix(auditext): add nil guard in manager Create ([459810c](https://github.com/container-registry/8gcr/commit/459810c187e0453edc8eb30810f119ab8e24d8ed))
* fix(dao): use context-aware methods for database operations in MetaDAO ([4cb68f8](https://github.com/container-registry/8gcr/commit/4cb68f882971a3272e81b432486b6c4f74c55803))
* fix(distribution): allow editing instance without credentials ([a70609e](https://github.com/container-registry/8gcr/commit/a70609ef3d2264b0606b99c9b48d4e85bf9f9312))
* fix(gc): redact redis_url_reg from GC extra attrs ([092e59d](https://github.com/container-registry/8gcr/commit/092e59d6b2adb5f5a889be73145c318da183bc9c))
* fix(scan): use created time from annotations in accessory art ([3e3c1aa](https://github.com/container-registry/8gcr/commit/3e3c1aaab3421a29501413e59250e736c22cbf88))
* perf(blob): fix full table scan in unassociation check ([dae6656](https://github.com/container-registry/8gcr/commit/dae6656223e72b593391a1c009623bb234933f5f))

## [2.15.0](https://github.com/container-registry/8gcr/compare/v2.14.0...v2.15.0) (2026-05-12)


### Features

* Add CI/CD Pipelines, Release Automation, and Developer Tooling ([#45](https://github.com/container-registry/8gcr/issues/45)) ([aed9379](https://github.com/container-registry/8gcr/commit/aed9379016157fd40cfb20e3daf3653d92d29d45))
* Add Conditional Immutability Rules Compatible with Retention Policy ([#33](https://github.com/container-registry/8gcr/issues/33)) ([ab409ac](https://github.com/container-registry/8gcr/commit/ab409ac568fa5c5bb9e58e8ded6e56ff680cdada))
* Add configurable landing page for unauthenticated users ([#152](https://github.com/container-registry/8gcr/issues/152)) ([67fb2d6](https://github.com/container-registry/8gcr/commit/67fb2d6470fdec28bb0785cc9a39559f1f47374a))
* Add LDAP Admin Filter ([#34](https://github.com/container-registry/8gcr/issues/34)) ([7a919e9](https://github.com/container-registry/8gcr/commit/7a919e9bbe4df98cbb760c3fa88a7649e5a30d4e))
* Add Subscription Menu With Chargebee Integration ([#40](https://github.com/container-registry/8gcr/issues/40)) ([850da22](https://github.com/container-registry/8gcr/commit/850da2265c5ad2323ed160e1a274ffc7229e822a))
* Audit Log Max Page Size up to 10000 ([#37](https://github.com/container-registry/8gcr/issues/37)) ([21862b1](https://github.com/container-registry/8gcr/commit/21862b1de9281d6e850877dd24692431d260834b))
* **compose:** production compose, images, devenv overhaul with DHI base images, non-root containers, production compose ([bcc27db](https://github.com/container-registry/8gcr/commit/bcc27db46878dc191207022eeed4aa5b01f815bb))
* **db:** Upgrade to pgx/v5 and pgxpool for connection pooling ([#118](https://github.com/container-registry/8gcr/issues/118)) ([612a3c5](https://github.com/container-registry/8gcr/commit/612a3c5f7d989352585d9563ebfb7a11202068c3))
* **docs:** Add documentation generation tasks for helm-docs and SVGBob diagrams ([79abc5e](https://github.com/container-registry/8gcr/commit/79abc5e536a306e4c83c3bde5bc0543a231c9fc7))
* **portal:** Add Copy Pull Command Button on Tags ([#61](https://github.com/container-registry/8gcr/issues/61)) ([73ec73b](https://github.com/container-registry/8gcr/commit/73ec73b32596b06e7bbbd86fb5431846a323279b))
* **portal:** Add copy pull command to tag links ([e3fb9d3](https://github.com/container-registry/8gcr/commit/e3fb9d3a170de632aaed0a5e9010f9439195a8da))
* **portal:** add download button to export audit logs ([b536ad1](https://github.com/container-registry/8gcr/commit/b536ad16a002b5f414fc5d8de62f66d42e21cbd0))
* **portal:** Add Repository-Level Pull Command to Artifact List Tab ([#32](https://github.com/container-registry/8gcr/issues/32)) ([c3b9cf9](https://github.com/container-registry/8gcr/commit/c3b9cf9933d8b11671c3a78968ba5ce65bb22928))
* **portal:** always build OpenAPI UI in background ([7c27b9f](https://github.com/container-registry/8gcr/commit/7c27b9f263c10149b9ba24e9d3b8507dd0822ed0))
* Randomise Seconds When Scheduling Jobs ([#35](https://github.com/container-registry/8gcr/issues/35)) ([e88647f](https://github.com/container-registry/8gcr/commit/e88647f1b223df4d72bb45d03ae58b211e5b671f))
* **ui:** Redirect Pull URLs to Project Repository Page ([#63](https://github.com/container-registry/8gcr/issues/63)) ([3cfd879](https://github.com/container-registry/8gcr/commit/3cfd879eb194275e392a0e027823e3fd01c64d82))
* unauthenticated access to ui ([704dcd4](https://github.com/container-registry/8gcr/commit/704dcd4b026a5545645140f04aa63f52119975e2))


### Bug Fixes

* [upstream] Add missing AWS ECR regions by @nicknikolakakis in [goharbor/harbor#22941](https://github.com/goharbor/harbor/pull/22941) ([0d50d99](https://github.com/container-registry/8gcr/commit/0d50d99255dac7b0a288098c8d5df0e59d929bdc))
* [upstream] Add User-Agent header to all registry requests by @stonezdj in [goharbor/harbor#23054](https://github.com/goharbor/harbor/pull/23054) ([e7d0be5](https://github.com/container-registry/8gcr/commit/e7d0be59d897a34bbfcc72acf53e9a0fcc765334))
* [upstream] Append Custom CAs to System CA Pool by @wy65701436 in [goharbor/harbor#22826](https://github.com/goharbor/harbor/pull/22826) ([d8d52f9](https://github.com/container-registry/8gcr/commit/d8d52f9e3ca87d66c50d6060b655956a965389cb))
* [upstream] Bump Trivy to v0.69.2 Following Supply Chain Incident by @wy65701436 in [goharbor/harbor#22911](https://github.com/goharbor/harbor/pull/22911) ([c17e06c](https://github.com/container-registry/8gcr/commit/c17e06c5f0066af34435fc15aa08d33d9792877a))
* [upstream] Check Error First Before Other Checks by @liubin in [goharbor/harbor#22884](https://github.com/goharbor/harbor/pull/22884) ([2abc8da](https://github.com/container-registry/8gcr/commit/2abc8da923ed0ca6569a690fa0f7ccf3ef4a4ec2))
* [upstream] Format version span indentation in about dialog by @chlins in [goharbor/harbor#23012](https://github.com/goharbor/harbor/pull/23012) ([74ce587](https://github.com/container-registry/8gcr/commit/74ce5879b3e80d62f41a8f3ef6f7db8ebf63677f))
* [upstream] Proxy Cache Serve Local on Remote Not Found by @stonezdj in [goharbor/harbor#23049](https://github.com/goharbor/harbor/pull/23049) ([4d1c757](https://github.com/container-registry/8gcr/commit/4d1c757238c657ca069ff795820875cc8c2ca6c4))
* [upstream] Remove Payload From Config Audit Log by @stonezdj in [goharbor/harbor#22917](https://github.com/goharbor/harbor/pull/22917) ([b4a0a2c](https://github.com/container-registry/8gcr/commit/b4a0a2cf53f039129dddb7afa7cfee9075b3605b))
* [upstream] Swagger Replication Rule Invalid JSON by @mlimardo1984 in [goharbor/harbor#22724](https://github.com/goharbor/harbor/pull/22724) ([6d0f605](https://github.com/container-registry/8gcr/commit/6d0f605dbe346269222459bac75eaea67dc085de))
* [upstream] Update parent and child artifact pull times by @stonezdj in [goharbor/harbor#23022](https://github.com/goharbor/harbor/pull/23022) ([0fc0ec7](https://github.com/container-registry/8gcr/commit/0fc0ec7b04ab0456ea551269dcaa2d7518770c2a))
* [upstream] Update Verify Remote Cert Tooltip for Registry Endpoints by @wy65701436 in [goharbor/harbor#22867](https://github.com/goharbor/harbor/pull/22867) ([8f997c2](https://github.com/container-registry/8gcr/commit/8f997c27c86c92c7e39729ea5684dc4d07adb14d))
* [upstream] Wrong Operation Response Name for UpdateRepository by @liubin in [goharbor/harbor#22851](https://github.com/goharbor/harbor/pull/22851) ([e4e3a48](https://github.com/container-registry/8gcr/commit/e4e3a48a46e5534b01583c0deffcf71fc2b80d0d))
* add -trimpath to go build flags to prevent local path leaks ([31351a2](https://github.com/container-registry/8gcr/commit/31351a27c6bd81c28483df3fd9fc706b12ed5e15))
* Add Dockerfile Healthchecks ([#204](https://github.com/container-registry/8gcr/issues/204)) ([1bf2770](https://github.com/container-registry/8gcr/commit/1bf27704a5dac65733d43335c57d2dd4498b80b8))
* Address Devenv Review Feedback ([#196](https://github.com/container-registry/8gcr/issues/196)) ([5903d32](https://github.com/container-registry/8gcr/commit/5903d32229db55816b35bf140b387d04ca0cb03b))
* Address PR [#119](https://github.com/container-registry/8gcr/issues/119) review feedback ([d683f71](https://github.com/container-registry/8gcr/commit/d683f717228a0c50f7ba6fcbbfd0c939c75e572b))
* Allow Negative Serial Numbers in x509 Certificates ([#36](https://github.com/container-registry/8gcr/issues/36)) ([b3c99cb](https://github.com/container-registry/8gcr/commit/b3c99cb35ad4f9b2f9bc6db701e78ed55d85c7b9))
* Avoid holding pull time lock during async DB flushes ([d19d080](https://github.com/container-registry/8gcr/commit/d19d080e03273e854614ab50e2d6bce4c4f16504))
* Classify BuildKit attestations as accessories ([#85](https://github.com/container-registry/8gcr/issues/85)) ([01d2fc3](https://github.com/container-registry/8gcr/commit/01d2fc3dcd205e4963cda00772009d2189de6ae3))
* Clean up unused portal UI components and configuration ([966baee](https://github.com/container-registry/8gcr/commit/966baeeb485769cbfb17fb28667b0a88e745af42))
* **db:** Remove redundant sql.DB Close in dbpool.Pool.Close() ([#150](https://github.com/container-registry/8gcr/issues/150)) ([6b0e929](https://github.com/container-registry/8gcr/commit/6b0e929eaeb75972fb2f3c7897fbef7560281717))
* **deps:** Bump go-jose/go-jose/v4 to v4.1.4 for CVE-2026-34986 ([dce1151](https://github.com/container-registry/8gcr/commit/dce1151ecd27501cb0da67117bf1397abb8e43ba))
* **deps:** Bump go.opentelemetry.io/otel/sdk to v1.43.0 for PATH hijack CVE ([45b8d5f](https://github.com/container-registry/8gcr/commit/45b8d5feb20f9602dbcdf5513a4259f13c99372c))
* **devenv:** registryctl crashes on startup , missing config file argument ([#28](https://github.com/container-registry/8gcr/issues/28)) ([7e10546](https://github.com/container-registry/8gcr/commit/7e105464c5ae6d36b5ef3716c12170a065649bcc))
* **dev:** Fix Dev Environment Docker Compose and Trivy Adapter Setup ([#83](https://github.com/container-registry/8gcr/issues/83)) ([6bbe1e9](https://github.com/container-registry/8gcr/commit/6bbe1e9b4854e817d02af495b463725e60da1407))
* Expand Global Search Input ([6c15cf3](https://github.com/container-registry/8gcr/commit/6c15cf34d6abb17f39460e0e6854f351fe6f63f5))
* **exporter:** Bake Harbor version into exporter image at build time ([22b73ff](https://github.com/container-registry/8gcr/commit/22b73ff28fa0139c3f538bfb7e55acabce88dd4d))
* **exporter:** Remove redundant database URL field from exporter config ([#148](https://github.com/container-registry/8gcr/issues/148)) ([00b151e](https://github.com/container-registry/8gcr/commit/00b151e7b78e693a30ec578cfeb66695018387d0))
* Handle proxy-cache races in UpdatePullTime and correct artForPullTime construction ([1d9cc7e](https://github.com/container-registry/8gcr/commit/1d9cc7ecdbcf8bfe6e98147f0b49c2de0b26142e))
* Honor unauthenticated project redirects ([#187](https://github.com/container-registry/8gcr/issues/187)) ([362039c](https://github.com/container-registry/8gcr/commit/362039c048f89ce7f91a0b3b1a23f26af89c2f9c))
* **image:** Use pre-built binaries in registry and trivy-adapter dockerfiles, fix --load/--push output ([c7fd1bb](https://github.com/container-registry/8gcr/commit/c7fd1bb9090e7a92ba88728ed12ecc9aae720e99))
* implement cosign signature inheritance for OCI index children  ([#27](https://github.com/container-registry/8gcr/issues/27)) ([c6f9e37](https://github.com/container-registry/8gcr/commit/c6f9e37f3062875c16cac38d30d1831f4de1e8a1))
* Improve CA Pool Test Assertion and Use Typed NotFoundError in Purge API ([#55](https://github.com/container-registry/8gcr/issues/55)) ([f499a3c](https://github.com/container-registry/8gcr/commit/f499a3c012689836c62e8c08faed438bfeb59c67))
* **portal:** [upstream] UI Statistics Display Are Not Aligned by @mmoreiradj in [goharbor/harbor#22042](https://github.com/goharbor/harbor/pull/22042) ([78dc662](https://github.com/container-registry/8gcr/commit/78dc66293eb72127d7f4e8650d4a730e3f7507e9))
* **portal:** Fix i18n Key Typos and Add Missing zh-TW Translation ([#64](https://github.com/container-registry/8gcr/issues/64)) ([7759d0c](https://github.com/container-registry/8gcr/commit/7759d0cb83fc7bba316c7d47bda630470e327343))
* **portal:** Fix Proxy Cache Checkbox Visibility, Guard, and i18n Keys ([#54](https://github.com/container-registry/8gcr/issues/54)) ([d2034f0](https://github.com/container-registry/8gcr/commit/d2034f04fc86db8c07ab1f6c040dd0468b6ad612))
* **portal:** stabilize test runner ([3b23e05](https://github.com/container-registry/8gcr/commit/3b23e0547b3acfaad8890abf7847cf1126e51dfb))
* Proxy Cache Fallback Local - Even When Remote Does Not Exist ([#38](https://github.com/container-registry/8gcr/issues/38)) ([0fe897d](https://github.com/container-registry/8gcr/commit/0fe897d11d20d1250cd69249c32efe2bd110e317))
* **proxy:** [upstream] Preserve URL path prefix during registry auth discovery by @mco69 in [goharbor/harbor#22989](https://github.com/goharbor/harbor/pull/22989) ([cf4f538](https://github.com/container-registry/8gcr/commit/cf4f538c3a7768b5f02bb849c17dd036edf7c2ae))
* **proxy:** [upstream] Serve local artifact on remote not found in proxy cache by @stonezdj in [goharbor/harbor#23049](https://github.com/goharbor/harbor/pull/23049) ([e9877f1](https://github.com/container-registry/8gcr/commit/e9877f149488df4c1abe5b9544605d9db32ef9fa))
* Re-add missing in-toto attestation accessory model import ([#149](https://github.com/container-registry/8gcr/issues/149)) ([a508b0a](https://github.com/container-registry/8gcr/commit/a508b0ab5284f2525266976f3cef38fe89c84083))
* remove unauthorised banner ([704dcd4](https://github.com/container-registry/8gcr/commit/704dcd4b026a5545645140f04aa63f52119975e2))
* Replace scannable content type skiplist with allowlist and add scan timeout ([#151](https://github.com/container-registry/8gcr/issues/151)) ([29a0245](https://github.com/container-registry/8gcr/commit/29a0245804e999c374e0cfc33068e881abec8f75))
* Resolve Lint And Vulnerability Issues ([#210](https://github.com/container-registry/8gcr/issues/210)) ([7e5d534](https://github.com/container-registry/8gcr/commit/7e5d534216a70020ac58bbc99d0596e6c951b239))
* Restore Postgres 18 Volume Mount ([#197](https://github.com/container-registry/8gcr/issues/197)) ([b99f6f3](https://github.com/container-registry/8gcr/commit/b99f6f3d87dcbe96c3afb4d1c3a42a05ab621094))
* **security:** [upstream] Reject Bearer Tokens Issued Before Project Creation by @wy65701436 in [goharbor/harbor#22938](https://github.com/goharbor/harbor/pull/22938) ([4efbb56](https://github.com/container-registry/8gcr/commit/4efbb5657b761254ab53c3c3162307db4653ed94))
* **security:** reject bearer tokens issued before project creation ([#31](https://github.com/container-registry/8gcr/issues/31)) ([a7a7ce1](https://github.com/container-registry/8gcr/commit/a7a7ce1f5baced521975244c1630943d5ae18650))
* **session:** [upstream] Use Correct Maxlifetime in SessionRegenerate by @chlins in [goharbor/harbor#22881](https://github.com/goharbor/harbor/pull/22881) ([f8b5f82](https://github.com/container-registry/8gcr/commit/f8b5f82813aee2bd77f8a4f059bf95b8f53b0d45))
* Set Release-Please Manifest to 2.14.0 for Correct 2.15.0 First Release ([#51](https://github.com/container-registry/8gcr/issues/51)) ([0afa522](https://github.com/container-registry/8gcr/commit/0afa522aea335e2228296e622f9356778919ac8d))
* Use fully qualified PostgreSQL image name for Podman compatibility ([c300e3f](https://github.com/container-registry/8gcr/commit/c300e3fa6fbeaa5d22729bc1e7b324fcf1360839))


### Performance Improvements

* **ci:** speed up unit test pipeline ([#147](https://github.com/container-registry/8gcr/issues/147)) ([5c8c40b](https://github.com/container-registry/8gcr/commit/5c8c40b42f13bd3c8a30f2432045c38959ed16e5))


### Code Refactoring

* [upstream] Omit Unnecessary Reassignment by @vastonus in [goharbor/harbor#22407](https://github.com/goharbor/harbor/pull/22407) ([1f412ed](https://github.com/container-registry/8gcr/commit/1f412edd055ba613aff2cf66f95d804e19e0e393))
* **portal:** portal openapi refactor ([#48](https://github.com/container-registry/8gcr/issues/48)) ([7532146](https://github.com/container-registry/8gcr/commit/75321463141974ae4d5165f0e9963bda68c40a7d))


### Documentation

* Add PR Description Template to CLAUDE.md ([#62](https://github.com/container-registry/8gcr/issues/62)) ([ce9bffe](https://github.com/container-registry/8gcr/commit/ce9bffe22fd936d04bea10dda79e234b8ecd9365))
* Add Security Policy ([#190](https://github.com/container-registry/8gcr/issues/190)) ([63a5db2](https://github.com/container-registry/8gcr/commit/63a5db2924af9073ff26f646d1986ab60f90e10d))
* Align README security reporting ([#195](https://github.com/container-registry/8gcr/issues/195)) ([12fa891](https://github.com/container-registry/8gcr/commit/12fa89112c1c8409777e2666e3f77b7738bfda2d))
* Simplify CLAUDE.md ([#159](https://github.com/container-registry/8gcr/issues/159)) ([d19f8d3](https://github.com/container-registry/8gcr/commit/d19f8d3fae4fe134a204f65c765db8352bddb805))
* Update CONTRIBUTING.md with PR Description Template and Title Format ([#81](https://github.com/container-registry/8gcr/issues/81)) ([53cc0fa](https://github.com/container-registry/8gcr/commit/53cc0fa18dd002ba76d2940f7668acd9ad26399a))

## v2.14.x

### v2.14.2 (2026-01-15)
Component updates and bug fixes including trivy adapter bump and search user/groups fixes.

### v2.14.1 (2025-11-24)
- Add max_upstream_conn parameter for proxy_cache projects
- UI for limit upstream registry connection
- Robot account fixes and audit log improvements

### v2.14.0 (2025-09-17)
**New Features:**
- **Enhanced Proxy-cache**: Syncs state with upstream registry by deleting local cache when artifacts are removed
- **Single Active Replication**: Prevents parallel runs under the same policy
- **Enhanced artifact scanning**: Support for fixVersion in CVE reports
- **Enhanced garbage collection**: Displays GC progress while running
- **Enhanced CNAI Model integration**: Support for raw CNAI model format
- **Russian language support**

**Breaking Changes:**
- Replication adapter whitelist introduced to define actively supported adapters

---

## v2.13.x

### v2.13.4 (2026-01-15)
Bug fixes including artifact_type column typo fix and trivy adapter bump.

### v2.13.3 (2025-11-24)
Component updates and build improvements.

### v2.13.2 (2025-07-31)
Component updates including ORM filter updates and trivy bump.

### v2.13.1 (2025-05-26)
Component updates including Helm Chart Copy Button fix and build improvements.

### v2.13.0 (2025-04-10)
**New Features:**
- **Audit log extension**: Enhanced granular tracking of user actions and system events
- **Enhanced OIDC**: Improved support for user session logout and PKCE
- **Integration with CloudNativeAI (CNAI)**: AI model management and processing capabilities
- **Redis TLS support**: Enhanced security for Redis communication
- **Enhanced Dragonfly Preheating**: New parameters and customizable scope

**Breaking Changes:**
- Updated CSRF key generation
- Removed with_signature parameter
- Project maintainers, developers, and guests do not have permission to list project logs

**Deprecations:**
- Removed robotV1 from code base

---

## v2.12.x

### v2.12.4 (2025-05-23)
Component updates and build fixes.

### v2.12.3 (2025-05-07)
Component updates including UI fixes and trivy adapter pin.

### v2.12.2 (2025-01-16)
Base image updates.

### v2.12.1 (2024-12-24)
Bug fixes including robot deletion event and export CVE permission fixes.

### v2.12.0 (2024-11-08)
**New Features:**
- **Enhanced robot account**: Additional configuration options for better CI/CD integration
- **Speed limit of proxy cache project**: Control network speed when pulling from proxy cache
- **Enhanced LDAP on-boarding process**: Improved user login performance
- **Integration with ACR & ACR EE Registry**: Seamless image replication
- **SBOM Generation and Management**: Generate, view, download, and replicate SBOMs

---

## v2.11.x

### v2.11.2 (2024-11-19)
Component updates including golang bump and beego upgrade.

### v2.11.1 (2024-08-21)
Cherry-pick fixes including artifact accessory URL and scan button fixes.

### v2.11.0 (2024-06-06)
**New Features:**
- **SBOM Generation and Management**: Manual or automatic SBOM generation
- **Supporting OCI Distribution Spec v1.1.0**
- **Integration with VolcEngine Registry**
- **Korean UI Translation**

---

## v2.10.x

### v2.10.3 (2024-07-04)
Component updates and bug fixes.

### v2.10.2 (2024-04-10)
Bug fixes including retention task panic fix.

### v2.10.1 (2024-03-15)
Bug fixes including quota permissions and limited guest repository access.

### v2.10.0 (2023-12-19)
**New Features:**
- **Robot Account Full Access**: User-friendly tutorial for robot creation with customizable permissions
- **Supporting OCI Distribution Spec v1.1.0-rc3**
- **Quota Sorting**: Enable storage sorting in quota management
- **OIDC provider name customization**
- **Large-size blob support**: Uploads up to 128GB by default
- **GDPR compliant audit logs**

---

## v2.9.x

### v2.9.5 (2024-07-01)
Component updates and bug fixes.

### v2.9.4 (2024-04-18)
Component updates including trivy bump and golang upgrade.

### v2.9.3 (2024-03-08)
Component updates including IP family config and strong SSL ciphers.

### v2.9.2 (2024-01-29)
Bug fixes including scanner skip update pull time and accessory ordering.

### v2.9.1 (2023-11-02)
Component updates including redis batch job listing and trivy bump.

### v2.9.0 (2023-09-01)
**New Features:**
- **Security Hub**: Security insights including scanned/unscanned artifacts and vulnerability search
- **GC Enhancements**: Detailed execution history and parallel deletion
- **Supporting OCI Distribution Spec v1.1.0-rc2**: Notation signature and Nydus conversion support
- **Customized banner message**
- **Quota Update Provider**: Redis-based optimistic locking for quota updates

**Deprecations:**
- **Removal of Notary**: No longer included in UI or backend

**Breaking Changes:**
- Only PostgreSQL >= 12 supported for external databases

---

## v2.8.x

### v2.8.6 (2024-04-22)
Component updates and bug fixes.

### v2.8.5 (2024-03-07)
Bug fixes including beego max memory increase and URL limit to local site.

### v2.8.4 (2023-08-16)
Component updates including redis keys scan migration and cache db customization.

### v2.8.3 (2023-07-28)
Component updates including gitlab adapter fix and trivy bump.

### v2.8.2 (2023-06-05)
Bug fixes including proxy cache pull time and 429 error handling.

### v2.8.1 (2023-05-12)
Bug fixes including list artifacts performance improvement.

### v2.8.0 (2023-04-17)
**New Features:**
- **Supporting OCI Distribution Spec v1.1.0-rc1**: Referrers API
- **CloudEvents format for webhooks**
- **Jobservice Dashboard Phase 2**: Logs for running tasks, cleanup expired executions
- **Option to Skip Update Pull Time for Scanner**
- **Primary auth method from Identity Provider**

**Deprecations:**
- **Removal of ChartMuseum**: No longer included in UI or backend

---

## v2.7.x

### v2.7.4 (2023-11-30)
Component updates including golang and trivy bumps.

### v2.7.3 (2023-09-11)
Bug fixes including list artifacts performance and redis keys scan migration.

### v2.7.2 (2023-04-25)
Bug fixes including copy artifact and retention webhook fixes.

### v2.7.1 (2023-02-21)
Bug fixes including schedule list and retention/immutable API fixes.

### v2.7.0 (2022-12-19)
**New Features:**
- **Jobservice monitor**: Dashboard to monitor and control job queues/schedules/workers
- **Replication by chunk**: Copy over chunk when copying image blobs
- **JFrog Artifactory as Proxy-Cache source**
- **OIDC group filter**
- **Session timeout customization**

**Deprecations:**
- Chartmuseum deprecation (removal in v2.8.0)
- Notary deprecation (removal in v2.8.0)
- Email configuration removed
- PostgreSQL 9.6 support dropped

---

## v2.6.x

### v2.6.4 (2023-02-22)
Bug fixes including retention/immutable API and user password reset fixes.

### v2.6.3 (2023-01-05)
Bug fixes including RedHat registry proxy cache fix.

### v2.6.2 (2022-11-10)
Added copy-by-chunk for replication and registry HTTP client timeout customization.

### v2.6.1 (2022-10-11)
Bug fixes including sentinel redis URL parsing and audit log forward fixes.

### v2.6.0 (2022-08-29)
**New Features:**
- **Cache Layer**: Improved performance for pulling artifacts in high concurrency
- **CVE Export**: Export vulnerability data for artifacts
- **Purge AuditLog**: Periodic purge and remote syslog forwarding
- **Backup/Restore with Velero**
- **GDPR compliant user deletion**
- **WebAssembly artifact support** (Experimental)
- **GitHub GHCR as proxy cache**

---

## v2.5.x

### v2.5.6 (2023-02-23)
Bug fixes including retention/immutable API and trivy bump.

### v2.5.5 (2023-01-16)
Bug fixes including RedHat registry proxy cache fix.

### v2.5.4 (2022-08-29)
Bug fixes including robot update regression and docker compose v2 support.

### v2.5.3 (2022-07-08)
Bug fixes including execution status repair.

### v2.5.2 (2022-06-30)
Bug fixes including jobservice hook retry and retention policy update.

### v2.5.1 (2022-05-30)
Bug fixes including GC history update time and accessory count fixes.

### v2.5.0 (2022-04-11)
**New Features:**
- **Cosign Artifact Signing and Verification**: Sigstore/Cosign support for artifact signing
- Improved performance for concurrent pull requests
- Improved GC failure tolerance
- Replication skip for proxy cache projects
- Distribution upload purging

**Breaking Changes:**
- Only PostgreSQL >= 10 supported for external databases

---

## v2.4.x

### v2.4.3 (2022-08-03)
Bug fixes including retention policy and robot account update fixes.

### v2.4.2 (2022-03-17)
Bug fixes including LDAP user group privileges and GC failure tolerance.

### v2.4.1 (2021-12-17)
Bug fixes including user groups pagination and RSA key format fix.

### v2.4.0 (2021-10-28)
**New Features:**
- **Distributed tracing**: Enhanced troubleshooting and performance identification
- Replication with Robot Account
- Stop scan jobs
- Replication exclusions and rate limits
- OIDC auth based user deletion
- Trivy 0.20 with go.sum scanning

**Deprecations:**
- Legacy robot account removed
- Limited ChartMuseum support

---

## v2.3.x

### v2.3.5 (2021-12-15)
Bug fixes.

### v2.3.4 (2021-11-11)
Bug fixes.

### v2.3.3 (2021-09-28)
Bug fixes.

### v2.3.2 (2021-08-23)
Bug fixes.

### v2.3.1 (2021-07-23)
Bug fixes.

### v2.3.0 (2021-06-21)
**New Features:**
- **Declarative Config**: Environment variables to overwrite Harbor configuration
- **IPv6 support**: Running on IPv6-only infrastructure
- **Photon 4.0 upgrade**: PostgreSQL v13.3, Redis v6.0.13
- Jobservice metrics
- Destination namespace flattening for replication
- Trivy 0.17 with JAR/WAR/EAR and Go binary scanning

---

## v2.2.x

### v2.2.4 (2021-10-25)
Bug fixes.

### v2.2.3 (2021-07-07)
Bug fixes.

### v2.2.2 (2021-05-20)
Bug fixes.

### v2.2.1 (2021-03-30)
Bug fixes.

### v2.2.0 (2021-02-24)
**New Features:**
- **System Level Robot Account**: Access multiple projects with selective API access
- **Metrics & Observability**: Performance and system information indicators
- **OIDC Admin Group**: Privileged admin group for OIDC auth
- **Aqua CSP Scanner support**
- Proxy cache for GCR, ECR, Azure, Quay.io
- Dell EMC ECS s3 support

**Deprecations:**
- Built-in Clair deprecated

---

## v2.1.x

### v2.1.6 (2021-07-09)
Bug fixes.

### v2.1.5 (2021-04-28)
Bug fixes.

### v2.1.4 (2021-03-16)
Bug fixes.

### v2.1.3 (2021-01-11)
Bug fixes.

### v2.1.2 (2020-12-14)
Bug fixes.

### v2.1.1 (2020-10-28)
Bug fixes.

### v2.1.0 (2020-09-18)
**New Features:**
- **Non-blocking Garbage Collection**: Continue pushing/pulling during GC
- **Proxy Cache**: Pull through cache for Dockerhub and Harbor
- **P2P Preheat**: Integration with Alibaba Dragonfly and Uber Kraken
- **Harbor for AI/ML**: Kubeflow datamodels support
- **Sysdig Image Scanner support**

---

## v2.0.x

### v2.0.6 (2021-02-05)
Bug fixes.

### v2.0.5 (2020-12-10)
Bug fixes.

### v2.0.4 (2020-11-23)
Bug fixes.

### v2.0.3 (2020-09-22)
Bug fixes.

### v2.0.2 (2020-08-04)
Bug fixes.

### v2.0.1 (2020-06-30)
Bug fixes.

### v2.0.0 (2020-05-13)
**New Features:**
- **OCI compliant cloud native artifact support**: OCI images, image indexes, multi-arch images
- **Trivy as default scanner**
- **TLS between Harbor components**
- **Webhook enhancements**: Slack support, selectable events, multiple endpoints
- **Robot account expiration**: Individual expiration time per robot
- View and manage untagged images in UI

**Breaking Changes:**
- REST APIs use `/api/v2.0` prefix
- Default configuration file renamed to `harbor.yml.tmpl`
- Project quota based on image count removed
- CRON schedule follows UTC timezone

---

## v1.10.x

### v1.10.19 (2024-09-20)
Security and bug fixes.

### v1.10.18 (2023-06-05)
Security and bug fixes.

### v1.10.17 (2023-03-02)
Security and bug fixes.

### v1.10.16 (2023-02-06)
Security and bug fixes.

### v1.10.15 (2022-11-22)
Security and bug fixes.

### v1.10.14 (2022-09-30)
Security and bug fixes.

### v1.10.13 (2022-08-26)
Security and bug fixes.

### v1.10.12 (2022-08-04)
Security and bug fixes.

### v1.10.11 (2022-05-10)
Security and bug fixes.

### v1.10.10 (2022-01-12)
Security and bug fixes.

### v1.10.9 (2021-10-28)
Security and bug fixes.

### v1.10.8 (2021-06-30)
Security and bug fixes.

### v1.10.7 (2021-05-28)
Security and bug fixes.

### v1.10.6 (2020-11-19)
Security and bug fixes.

### v1.10.5 (2020-09-15)
Security and bug fixes.

### v1.10.4 (2020-07-15)
Security and bug fixes.

### v1.10.3 (2020-06-11)
Security and bug fixes.

### v1.10.2 (2020-04-09)
Security and bug fixes.

### v1.10.1 (2020-02-14)
Security and bug fixes.

### v1.10.0 (2019-12-13)
**New Features:**
- **Pluggable Scanners**: Aqua Security and Anchore scanner support
- **Tag Immutability**: Prevent overwriting images with matching tags
- **Replication enhancements**: Gitlab, Quay.io, JFrog Artifactory support
- **OIDC groups** and user-defined CLI secrets
- **Limited Guest role**: Lower permissions than Guest
- **Project quota exceeded webhook**

---

## v1.9.x

### v1.9.4 (2019-12-31)
Bug fixes.

### v1.9.3 (2019-11-18)
Bug fixes.

### v1.9.2 (2019-11-05)
Bug fixes.

### v1.9.1 (2019-10-15)
Bug fixes.

### v1.9.0 (2019-09-19)
**New Features:**
- **Project Quotas**: Limit artifacts or storage per project
- **Tag Retention**: Rules to retain/remove tags based on criteria
- **Webhooks**: Integration for push, pull, delete, scan events
- **CVE whitelists**: Exception policies for certain CVEs
- **Replication enhancements**: GCR, Azure, ECR, Alibaba Cloud, Helm Hub support
- Groups privileges prioritization
- External syslog endpoint configuration
- Non-root container security enhancement
- Robot accounts for chart upload/fetch

---

## v1.8.x

### v1.8.6 (2019-11-18)
Bug fixes.

### v1.8.5 (2019-11-05)
Bug fixes.

### v1.8.4 (2019-10-15)
Bug fixes.

### v1.8.3 (2019-09-18)
Bug fixes.

### v1.8.2 (2019-08-14)
Bug fixes.

### v1.8.1 (2019-06-17)
Bug fixes.

### v1.8.0 (2019-05-21)
[Full list of issues fixed in v1.8.0](https://github.com/goharbor/harbor/issues?q=is%3Aissue+is%3Aclosed+label%3Atarget%2F1.8.0)
* Support for OpenID Connect - OpenID Connect (OIDC) is an authentication layer on top of OAuth 2.0, allowing Harbor to verify the identity of users based on the authentication performed by an external authorization server or identity provider.
* Robot accounts - Robot accounts can be configured to provide administrators with a token that can be granted appropriate permissions for pulling or pushing images. Harbor users can continue operating Harbor using their enterprise SSO credentials, and use robot accounts for CI/CD systems that perform Docker client commands.
* Replication advancements - Harbor new version replication allows you to replicate your Harbor repository to and from non-Harbor registries. Harbor 1.8 expands on the Harbor-to-Harbor replication feature, adding the ability to replicate resources between Harbor and Docker Hub, Docker Registry, and Huawei Registry. This is enabled through both push and pull mode replication.
* Health check API, showing detailed status and health of all Harbor components.
* Support for defining cron-based scheduled tasks in the Harbor UI. Administrators can now use cron strings to define the schedule of a job. Scan, garbage collection and replication jobs are all supported.
  API explorer integration. End users can now explore and trigger Harbor's API via the swagger UI nested inside Harbor's UI.
* Introduce a new master role to project, the role's permissions are more than developer and less than project admin.
* Introduce harbor.yml as the replacement of harbor.cfg and refactor the prepare script to provide more flexibility to the installation process based on docker-compose
* Enhancement of the Job Service engine to include webhook events, additional APIs for automation, and numerous bug fixes to improve the stability of the service.
* Docker Registry upgraded to v2.7.1.

---

## Historical Releases (v1.7.x and earlier)

### v1.7.5 (2019-04-02)
* Bumped up Clair to v2.0.8
* Fixed issues in supporting windows images. #6992 #6369
* Removed user-agent check-in notification handler. #5729
* Fixed the issue global search not working if chartmuseum is not installed #6753

### v1.7.4 (2019-03-04)
[Full list of issues fixed in v1.7.4](https://github.com/goharbor/harbor/issues?q=is%3Aissue+is%3Aclosed+label%3Atarget%2F1.7.4)

### v1.7.1 (2019-01-07)
[Full list of issues fixed in v1.7.1](https://github.com/goharbor/harbor/issues?q=is%3Aissue+is%3Aclosed+label%3Atarget%2F1.7.1)

### v1.7.0 (2018-12-19)
* Support deploy Harbor with Helm Chart, enables the user to have high availability of Harbor services, refer to the [Installation and Configuration Guide](https://github.com/goharbor/harbor-helm/tree/1.0.0).
* Support on-demand Garbage Collection, enables the admin to configure run docker registry garbage collection manually or automatically with a cron schedule.
* Support Image Retag, enables the user to tag image to different repositories and projects, this is particularly useful in cases when images need to be retagged programmatically in a CI pipeline.
* Support Image Build History, makes it easy to see the contents of a container image, refer to the [User Guide](https://github.com/goharbor/harbor/blob/release-1.7.0/docs/user_guide.md#build-history).
* Support Logger customization, enables the user to customize STDOUT / STDERR / FILE / DB logger of running jobs.
* Improve the user experience of Helm Chart Repository:
  - Chart searching is included in the global search results
  - Show the total number of chart versions in the chart list
  - Mark labels in helm charts
  - The latest version can be downloaded as default one on the chart list view
  - The chart can be deleted by deleting all the versions under it


### v1.6.0 (2018-09-11)

- Support manages Helm Charts: From version 1.6.0, Harbor is upgraded to be a composite cloud-native registry, which supports both image management and helm charts management.
- Support LDAP group: User can import an LDAP/AD group to Harbor and assign project roles to it.
- Replicate images with label filter: Use newly added label filter to narrow down the sourcing image list when doing image replication.
- Migrate multiple databases to one unified PostgreSQL database.

### v1.5.0 (2018-05-07)

- Support read-only mode for registry: Admin can set registry to read-only mode before GC. [Details](https://github.com/vmware/harbor/blob/master/docs/user_guide.md#managing-registry-read-only)
- Label support: User can add label to image/repository, and filter images by label on UI/API. [Details](https://github.com/vmware/harbor/blob/master/docs/user_guide.md#managing-labels)
- Show repositories via Cardview.
- Re-work Job service to make it HA ready.

### v1.4.0 (2018-02-07)

- Replication policy rework to support wildcard, scheduled replication.
- Support repository level description.
- Batch operation on projects/repositories/users from UI.
- On board LDAP user when adding a member to a project.

### v1.3.0 (2018-01-04)

- Project level policies for blocking the pull of images with vulnerabilities and unknown provenance.
- Remote certificate verification of replication moved to target level.
- Refined all images to improve security.

### v1.2.0 (2017-09-15)

- Authentication and authorization, implementing vCenter Single Sign On across components and role-based access control at the project level. [Read more](https://vmware.github.io/vic-product/assets/files/html/1.2/vic_overview/introduction.html#projects)
- Full integration of the vSphere Integrated Containers Registry and Management Portal user interfaces. [Read more](https://vmware.github.io/vic-product/assets/files/html/1.2/vic_cloud_admin/)
- Image vulnerabilities scanning.

### v1.1.0 (2017-04-18)

- Add in Notary support
- User can update the configuration through Harbor UI
- Redesign of Harbor's UI using Clarity
- Some changes to API
- Fix some security issues in the token service
- Upgrade the base image of nginx to the latest openssl version
- Various bug fixes.

### v0.5.0 (2016-12-6)

- Refactor for a new build process
- Easier configuration for HTTPS in prepare script
- Script to collect logs of a Harbor deployment
- User can view the storage usage (default location) of Harbor.
- Add an attribute to disable normal users from creating projects.
- Various bug fixes.

For Harbor virtual appliance:

- Improve the bootstrap process of ova installation.
- Enable HTTPS by default for .ova deployment, users can download the default root cert from UI for docker client or VCH.
- Preload a photon:1.0 image to Harbor for users who have no internet connection.

### v0.4.5 (2016-10-31)

- Virtual appliance of Harbor for vSphere.
- Refactor for new build process.
- Easier configuration for HTTPS in prepare step.
- Updated documents.
- Various bug fixes.

### v0.4.0 (2016-09-23)

- Database schema changed, data migration/upgrade is needed for previous version.
- A project can be deleted when no images and policies are under it.
- Deleted users can be recreated.
- Replication policy can be deleted.
- Enhanced LDAP authentication, allowing multiple uid attributes.
- Pagination in UI.
- Improved authentication for remote image replication.
- Display release version in UI
- Offline installer.
- Various bug fixes.

### v0.3.5 (2016-08-13)

- Vendoring all dependencies and remove go get from dockerfile
- Installer using Docker Hub to download images
- Harbor base images moved to Photon OS (except for official images from third party)
- New Harbor logo
- Various bug fixes

### v0.3.0 (2016-07-15)

- Database schema changed, data migration/upgrade is needed for previous version.
- New UI
- Image replication across multiple registry instances
- Integration with registry v2.4.0 to support image deletion and garbage collection
- Database migration tool
- Bug fixes

### v0.1.1 (2016-04-08)

- Refactored database schema
- Migrate to docker-compose v2 template
- Update token service to support layer mount
- Various bug fixes

### v0.1.0 (2016-03-11)

Initial release, key features include

- Role based access control (RBAC)
- LDAP / AD integration
- Graphical user interface (GUI)
- Auditing and logging
- RESTful API
- Internationalization
