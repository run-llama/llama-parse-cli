# Changelog

## [1.12.0](https://github.com/run-llama/llama-parse-cli/compare/v1.11.0...v1.12.0) (2026-12-07)


### Features

* **parse:** Cost Effective 2026-11-24 reads a page ocria-1 failed with ocria-agentic ([#35066](https://github.com/run-llama/llama-parse-cli/issues/35066)) ([eb850d6](https://github.com/run-llama/llama-parse-cli/commit/eb850d6f0542a8392a2fe0bd309ec0cd64c98109))
* **projects:** deprecate GET /api/v1/projects and cap unpaged responses at 5,000 (PROD-11819) ([#36298](https://github.com/run-llama/llama-parse-cli/issues/36298)) ([725dab2](https://github.com/run-llama/llama-parse-cli/commit/725dab2ee211bb2e923a7c0ae7f845651df50999))
* **projects:** support external_id on Projects v2 API ([#36923](https://github.com/run-llama/llama-parse-cli/issues/36923)) ([3cd73fc](https://github.com/run-llama/llama-parse-cli/commit/3cd73fc14a899fce68eeed38931504736a0008ea))

## [1.11.0](https://github.com/run-llama/llama-parse-cli/compare/v1.10.0...v1.11.0) (2026-11-20)


### Features

* **extract:** expose Max effort in the public API ([#30756](https://github.com/run-llama/llama-parse-cli/issues/30756)) ([7ec24f7](https://github.com/run-llama/llama-parse-cli/commit/7ec24f72272d48980773652d8198ac26073a8b42))
* **parse:** add document page count bounds ([#34227](https://github.com/run-llama/llama-parse-cli/issues/34227)) ([069ddbf](https://github.com/run-llama/llama-parse-cli/commit/069ddbf383a64143f9f7c96b8de3b5b8d2880804))
* **parse:** Agentic and Cost Effective 2026-11-09 lead with OCRIA 1.5 ([#33718](https://github.com/run-llama/llama-parse-cli/issues/33718)) ([7c7d46c](https://github.com/run-llama/llama-parse-cli/commit/7c7d46ceedaaa0357562b7d3dafff8b177bc7bb3))
* **split:** category segment boundary in 1.3.0 ([#35081](https://github.com/run-llama/llama-parse-cli/issues/35081)) ([7ae0622](https://github.com/run-llama/llama-parse-cli/commit/7ae0622b230c39092856b5c095d0caba88586616))
* **webhooks:** keep a saved webhook's masked credentials by its id ([#32736](https://github.com/run-llama/llama-parse-cli/issues/32736)) ([6bbba66](https://github.com/run-llama/llama-parse-cli/commit/6bbba66f6e7e29e02d8aa6464b0686584318a502))


### Bug Fixes

* **api:** reject a page_size below 1 on every list route's pagination query (PROD-10603) ([#30406](https://github.com/run-llama/llama-parse-cli/issues/30406)) ([388e578](https://github.com/run-llama/llama-parse-cli/commit/388e5788e97294984b8fd8f25c9697dfc3cd6505))
* **split:** reject category names that make segment labels ambiguous (PROD-10501) ([#29963](https://github.com/run-llama/llama-parse-cli/issues/29963)) ([2782a79](https://github.com/run-llama/llama-parse-cli/commit/2782a79041e05171fc4dead7149a27c05e7f73d7))


### Documentation

* **extract:** describe Max effort pricing by the processing each document needs ([#33403](https://github.com/run-llama/llama-parse-cli/issues/33403)) ([bce1713](https://github.com/run-llama/llama-parse-cli/commit/bce1713ef4ab308ad6631eca3bbf700889eca4de))

## [1.10.0](https://github.com/run-llama/llama-parse-cli/compare/v1.9.0...v1.10.0) (2026-10-21)


### Features

* **classify:** add expand=usage to GET /api/v2/classify/{job_id} ([#29577](https://github.com/run-llama/llama-parse-cli/issues/29577)) ([5e0b39b](https://github.com/run-llama/llama-parse-cli/commit/5e0b39b5aef0fa6b4e61caa4643a3a8b13326ec8))


### Bug Fixes

* **parse:** apply watermark and wrapped-word rules to Lite fallbacks ([#30128](https://github.com/run-llama/llama-parse-cli/issues/30128)) ([12b45a5](https://github.com/run-llama/llama-parse-cli/commit/12b45a5be9f5714241683da6717c9af78b7fb83f))
* **split:** refuse to delete a non-terminal job ([#29785](https://github.com/run-llama/llama-parse-cli/issues/29785)) ([63542c3](https://github.com/run-llama/llama-parse-cli/commit/63542c3052b98b0ffa8df5402fa73bae7787710d))

## [1.9.0](https://github.com/run-llama/llama-parse-cli/compare/v1.8.0...v1.9.0) (2026-10-09)


### Features

* **sdk:** move Index v2 indexes, retrieval and chat out of beta (PROD-10331) ([0059b16](https://github.com/run-llama/llama-parse-cli/commit/0059b16f5ec5d49228df01598440a493c2ea1a8d))
* **sdk:** publish Verify as client.alpha.verify (PROD-10334) ([ee4c82d](https://github.com/run-llama/llama-parse-cli/commit/ee4c82d2863bd6b08b99acb2f34786e80a07496a))


### Bug Fixes

* **sdk:** one FormText model for the forms text node (PROD-10339) ([6a5e981](https://github.com/run-llama/llama-parse-cli/commit/6a5e981baa6acf93c5bbfc08edc1fbc39bc6574f))

## [1.8.0](https://github.com/run-llama/llama-parse-cli/compare/v1.7.0...v1.8.0) (2026-10-07)


### Features

* add redline prompt changes to new prod version ([#27635](https://github.com/run-llama/llama-parse-cli/issues/27635)) ([30df048](https://github.com/run-llama/llama-parse-cli/commit/30df048e5a4acefa85c1679d653c733c1704b175))
* **chat:** let a chat session refuse queries from its share link ([#27012](https://github.com/run-llama/llama-parse-cli/issues/27012)) ([200379d](https://github.com/run-llama/llama-parse-cli/commit/200379d50fb14e615083b7b1c573b61376bb3598))
* **parse:** add option to include hidden PPTX slides ([#27938](https://github.com/run-llama/llama-parse-cli/issues/27938)) ([11368da](https://github.com/run-llama/llama-parse-cli/commit/11368da140781fdb9c6702896ac2b8ffccc0aee1))
* **parse:** agentic 2026-09-09 — cache-stable prompt order + Flash Lite MINIMAL thinking ([#26273](https://github.com/run-llama/llama-parse-cli/issues/26273)) ([3125104](https://github.com/run-llama/llama-parse-cli/commit/3125104e30788fdd49b306ac0d47a2d3e3b04e60))
* **parse:** apply watermark_handling to text output; add watermark e2e test ([#27932](https://github.com/run-llama/llama-parse-cli/issues/27932)) ([7ac7ed7](https://github.com/run-llama/llama-parse-cli/commit/7ac7ed7baee93bce3119a384ff0b4499dbb7b671))
* **parse:** remove_watermark output option with 2026-09-28 tier versions ([#27813](https://github.com/run-llama/llama-parse-cli/issues/27813)) ([67c5f4a](https://github.com/run-llama/llama-parse-cli/commit/67c5f4affb4f5730c3b99b2c8131549e4c77358c))
* **sdk:** publish beta.attachments list and get ([0755af8](https://github.com/run-llama/llama-parse-cli/commit/0755af8219e67064d28b2c4d3e41f3c8d7ff164b))
* **split:** target_pages page selection when splitting a parse job ([#26921](https://github.com/run-llama/llama-parse-cli/issues/26921)) ([0b72df4](https://github.com/run-llama/llama-parse-cli/commit/0b72df4926afb4dc6fa4654fae0fa24e5116f13a))


### Bug Fixes

* **chat:** report every index a chat turn could not query ([#26981](https://github.com/run-llama/llama-parse-cli/issues/26981)) ([3c1645b](https://github.com/run-llama/llama-parse-cli/commit/3c1645b8e24e702eb79c1fa39c95dc7f767e0656))
* **classifier:** drop the dead classify v1 job mappings (methods were removed from the SDKs in 2.16.0 / 1.7.0) ([20bd589](https://github.com/run-llama/llama-parse-cli/commit/20bd589c618aea25d00c9f03f2d46a946ff752e2))
* **extract:** refuse to delete a non-terminal job (LI-8700) ([#23793](https://github.com/run-llama/llama-parse-cli/issues/23793)) ([c95af7f](https://github.com/run-llama/llama-parse-cli/commit/c95af7f9a57c2a8d7cd0593d2506253735453d62))
* **split:** process target_pages in the order written, matching Extract ([#28173](https://github.com/run-llama/llama-parse-cli/issues/28173)) ([efbd797](https://github.com/run-llama/llama-parse-cli/commit/efbd7975c1f470613f930f3393d4c179cf925031))


### Chores

* **deps:** bump llama-parse-go to v1.8.0 ([0d1da10](https://github.com/run-llama/llama-parse-cli/commit/0d1da106e0c30645d9c654d31b206e55c2ad4e65))
* **sync:** resolve back-sync conflicts with production ([3fcfcbd](https://github.com/run-llama/llama-parse-cli/commit/3fcfcbd0d0d6af9160583e55a206e7429bd20f9d))


### Documentation

* **changelog:** record the classify v1 job command removal in 1.7.0 (LI-9592) ([83f5280](https://github.com/run-llama/llama-parse-cli/commit/83f5280e06ac019f6894e80ee596f67ac8d506fa))
* **changelog:** record the classify v1 job command removal in 1.7.0 (LI-9592) ([7b73541](https://github.com/run-llama/llama-parse-cli/commit/7b735418531fa4fba6e5d03a9100fcebe816855d))
* update Extract versions and pricing ([#28128](https://github.com/run-llama/llama-parse-cli/issues/28128)) ([51934da](https://github.com/run-llama/llama-parse-cli/commit/51934da3a6cea8d0c60d4e8a628f921116c6e58f))

## [1.7.0](https://github.com/run-llama/llama-parse-cli/compare/v1.6.0...v1.7.0) (2026-09-08)


### ⚠ BREAKING CHANGES

* **classifier:** the `llp classifier:jobs` commands (`create`, `list`, `get`, `get-results`) are removed. The `/api/v1/classifier/jobs*` routes were unpublished from the API surface; use `llp classify` instead.


### Features

* **api:** map DELETE /api/v2/parse/{job_id} and GET /api/v2/pipelines into the SDKs (LI-9569) ([4d53048](https://github.com/run-llama/llama-parse-cli/commit/4d53048dd54094fe50fb943064b8bf71334aab76))


### Chores

* **deps:** bump llama-parse-go to v1.7.0 ([bb97772](https://github.com/run-llama/llama-parse-cli/commit/bb97772dbda5326b11ff50a49a2a455e11dbff86))

## [1.6.0](https://github.com/run-llama/llama-parse-cli/compare/v1.5.1...v1.6.0) (2026-08-28)


### Features

* **extract:** publish the turbo tier on the public API surface (LI-8873) ([#25281](https://github.com/run-llama/llama-parse-cli/issues/25281)) ([b1cd5ba](https://github.com/run-llama/llama-parse-cli/commit/b1cd5bab214238266501ed3878c99a61ce1b5d21))

## [1.5.1](https://github.com/run-llama/llama-parse-cli/compare/v1.5.0...v1.5.1) (2026-08-20)


### Features

* **parse:** expose legal-document preset in v2 ([#24192](https://github.com/run-llama/llama-parse-cli/issues/24192)) ([0907de9](https://github.com/run-llama/llama-parse-cli/commit/0907de9633a645929c42e5ae2dfff7be2d6b240b))


### Bug Fixes

* **parse:** restore inline_images on cost_effective (new version 2026-08-11) ([#23804](https://github.com/run-llama/llama-parse-cli/issues/23804)) ([d708ab4](https://github.com/run-llama/llama-parse-cli/commit/d708ab41cd3f1ba13d5efb3ee76ea21a1e15c394))


### Reverts

* expose legal-document preset in v2 ([3b7af27](https://github.com/run-llama/llama-parse-cli/commit/3b7af27a1cf4dc08995eb3e815fc444465de29ae))

## [1.4.0](https://github.com/run-llama/llama-parse-cli/compare/v1.3.0...v1.4.0) (2026-07-22)


### Features

* **sheets:** cost_effective/agentic tiers and per-region billing ([#22508](https://github.com/run-llama/llama-parse-cli/issues/22508)) ([99079c9](https://github.com/run-llama/llama-parse-cli/commit/99079c982a787a7f9b1fd78f79cbc73eff62e957))

## [1.3.0](https://github.com/run-llama/llama-parse-cli/compare/v1.2.0...v1.3.0) (2026-07-21)


### Features

* **gdrive:** reuse-first connection picker in the data-source connect modal ([#21725](https://github.com/run-llama/llama-parse-cli/issues/21725)) ([12577ba](https://github.com/run-llama/llama-parse-cli/commit/12577ba9a2864e5d6947cf7c01dd31872e0381ec))
* **llamaparse:** agentic 2026-07-15 — Markdown-pipe table body for Gemini 3.1 Flash-Lite (EU primary) ([#22208](https://github.com/run-llama/llama-parse-cli/issues/22208)) ([7f31e38](https://github.com/run-llama/llama-parse-cli/commit/7f31e38ffc39dedbe7f646fe97f26d4f033771d3))
* **parse:** rename confidence scoring option + billing event (confidence_score_effort / confidence_score_high) ([#22290](https://github.com/run-llama/llama-parse-cli/issues/22290)) ([c228ff5](https://github.com/run-llama/llama-parse-cli/commit/c228ff5bb5917bda0db22da464b99d7caf72f72a))


### Bug Fixes

* **deps:** bump llama-parse-go to v1.3.0 for llamacloud package rename ([5eed376](https://github.com/run-llama/llama-parse-cli/commit/5eed3765750723415ed5e9c51b1fec76da2355f6))

## [1.2.0](https://github.com/run-llama/llama-parse-cli/compare/v1.1.0...v1.2.0) (2026-07-09)


### Features

* **agentic-plus:** dated version 2026-07-08 — graduate decomposed-gemini (flash-lite), fallback to 2026-06-18 ([#21738](https://github.com/run-llama/llama-parse-cli/issues/21738)) ([fce988c](https://github.com/run-llama/llama-parse-cli/commit/fce988cb14957016090e8fb65874a6bf73b6c7ca))
* rename binary from 'llamacloud-prod' to 'llp' ([7f2ec4a](https://github.com/run-llama/llama-parse-cli/commit/7f2ec4a613ae8bb8038a4d85c3480419f6239bef))
* update fast tier latest version to use liteparse + markdown ([#21669](https://github.com/run-llama/llama-parse-cli/issues/21669)) ([56691cf](https://github.com/run-llama/llama-parse-cli/commit/56691cf689deb94e8e9d9aac255afeb878a5e1b8))


### Bug Fixes

* resolve conflict markers committed by the auto-resolver ([097da65](https://github.com/run-llama/llama-parse-cli/commit/097da6565493588e483a137c932bd0d79d1a9fc7))


### Chores

* set release-please manifest to 1.1.0 to match production ([6e8cea2](https://github.com/run-llama/llama-parse-cli/commit/6e8cea2858007b928d7eeb621b5171d0f6bb6619))

## [1.1.0](https://github.com/run-llama/llama-parse-cli/compare/v1.0.0...v1.1.0) (2026-06-30)


### Chores

* correct release-please manifest to 1.0.0 (the released tag) ([7b79129](https://github.com/run-llama/llama-parse-cli/commit/7b7912940d45ebd5cf8b7a34d0e7e88a772acfe5))
* release 1.1.0 ([8c0b6a6](https://github.com/run-llama/llama-parse-cli/commit/8c0b6a661b65745080c671f8f9940ae5492ad29c))
