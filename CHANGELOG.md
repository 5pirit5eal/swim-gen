## [3.3.1](https://github.com/5pirit5eal/swim-gen/compare/v3.3.0...v3.3.1) (2026-12-15)

## [3.3.0](https://github.com/5pirit5eal/swim-gen/compare/v3.2.0...v3.3.0) (2026-12-15)

## [3.2.0](https://github.com/5pirit5eal/swim-gen/compare/v3.1.2...v3.2.0) (2026-11-18)

## [3.1.2](https://github.com/5pirit5eal/swim-gen/compare/v3.1.1...v3.1.2) (2026-11-18)

## [3.1.1](https://github.com/5pirit5eal/swim-gen/compare/v3.1.0...v3.1.1) (2026-11-18)

## [3.1.0](https://github.com/5pirit5eal/swim-gen/compare/v3.0.1...v3.1.0) (2026-11-18)

## [3.0.1](https://github.com/5pirit5eal/swim-gen/compare/v3.0.0...v3.0.1) (2026-10-27)

## [3.0.0](https://github.com/5pirit5eal/swim-gen/compare/v2.48.1...v3.0.0) (2026-10-27)

## [2.48.1](https://github.com/5pirit5eal/swim-gen/compare/v2.48.0...v2.48.1) (2026-10-20)

## [2.48.0](https://github.com/5pirit5eal/swim-gen/compare/v2.47.1...v2.48.0) (2026-08-31)

## [2.47.1](https://github.com/5pirit5eal/swim-gen/compare/v2.47.0...v2.47.1) (2026-08-30)

## [2.47.0](https://github.com/5pirit5eal/swim-gen/compare/v2.46.4...v2.47.0) (2026-08-30)

## [2.46.4](https://github.com/5pirit5eal/swim-gen/compare/v2.46.3...v2.46.4) (2026-08-24)

## [2.46.3](https://github.com/5pirit5eal/swim-gen/compare/v2.46.2...v2.46.3) (2026-08-24)

## [2.46.2](https://github.com/5pirit5eal/swim-gen/compare/v2.46.1...v2.46.2) (2026-08-17)

## [2.46.1](https://github.com/5pirit5eal/swim-gen/compare/v2.46.0...v2.46.1) (2026-08-15)

## [2.46.0](https://github.com/5pirit5eal/swim-gen/compare/v2.45.0...v2.46.0) (2026-08-14)

## [2.45.0](https://github.com/5pirit5eal/swim-gen/compare/v2.44.1...v2.45.0) (2026-08-11)

## [2.44.1](https://github.com/5pirit5eal/swim-gen/compare/v2.44.0...v2.44.1) (2026-08-09)

## [2.44.0](https://github.com/5pirit5eal/swim-gen/compare/v2.43.0...v2.44.0) (2026-08-09)

## [2.43.0](https://github.com/5pirit5eal/swim-gen/compare/v2.42.0...v2.43.0) (2026-08-09)

## [2.42.0](https://github.com/5pirit5eal/swim-gen/compare/v2.41.0...v2.42.0) (2026-08-08)

## [2.41.0](https://github.com/5pirit5eal/swim-gen/compare/v2.40.0...v2.41.0) (2026-08-08)

## [2.40.0](https://github.com/5pirit5eal/swim-gen/compare/v2.39.0...v2.40.0) (2026-08-08)

## [2.39.0](https://github.com/5pirit5eal/swim-gen/compare/v2.38.5...v2.39.0) (2026-08-08)

## [2.38.5](https://github.com/5pirit5eal/swim-gen/compare/v2.38.4...v2.38.5) (2026-05-20)

### Bug Fixes

* **infra:** update dev storage.tf to upload webp instead of png ([9ccc6a5](https://github.com/5pirit5eal/swim-gen/commit/9ccc6a56e77c97a3702a3204b50a30449e499de6))
* **webp:** handle .webp in scraper, service mime type, and nginx.conf ([8c87ff4](https://github.com/5pirit5eal/swim-gen/commit/8c87ff4c44641a2a3b044c4cdafe6906b0ff4c75))

### Performance Improvements

* optimize drill images to webp and implement suffixless routing ([e0664b7](https://github.com/5pirit5eal/swim-gen/commit/e0664b7e06ccd64e71ca62e5a27c14cf17f847fc))
* optimize drill images to webp and implement suffixless routing ([#240](https://github.com/5pirit5eal/swim-gen/issues/240)) ([e6603f1](https://github.com/5pirit5eal/swim-gen/commit/e6603f15627f1d448bda37d4ec5b78c055058ef2))

## [2.38.4](https://github.com/5pirit5eal/swim-gen/compare/v2.38.3...v2.38.4) (2026-05-19)

### Bug Fixes

* **frontend:** add /drill/ location block to ensure SPA fallback with extensions ([6460e5e](https://github.com/5pirit5eal/swim-gen/commit/6460e5e3983b3346496744076395e29e0b0dfab3))
* **frontend:** add /drill/ location block to ensure SPA fallback with… ([#239](https://github.com/5pirit5eal/swim-gen/issues/239)) ([e9984b0](https://github.com/5pirit5eal/swim-gen/commit/e9984b0612c6000927c8082a1fad531ff31d4ceb))

## [2.38.3](https://github.com/5pirit5eal/swim-gen/compare/v2.38.2...v2.38.3) (2026-05-13)

### Bug Fixes

* **dev-telemetry:** align static asset filter comments with regex ([c0f2031](https://github.com/5pirit5eal/swim-gen/commit/c0f203195e28fb65f0f17a9d3015e09e5b39edbe))
* **observability:** filter static asset requests from BigQuery teleme… ([#237](https://github.com/5pirit5eal/swim-gen/issues/237)) ([c17344a](https://github.com/5pirit5eal/swim-gen/commit/c17344a6697cd16217af5ab04f6d93715851cad2))
* **observability:** filter static asset requests from BigQuery telemetry views ([9f100b0](https://github.com/5pirit5eal/swim-gen/commit/9f100b0b923ac2e884c4202acda59b500cd1d827))

## [2.38.2](https://github.com/5pirit5eal/swim-gen/compare/v2.38.1...v2.38.2) (2026-05-13)

### Bug Fixes

* added new migration with correct job ([49b5ad3](https://github.com/5pirit5eal/swim-gen/commit/49b5ad30e4dc83af0236cccfda9d987afd02949e))
* added new migration with correct job ([#238](https://github.com/5pirit5eal/swim-gen/issues/238)) ([4c25fd5](https://github.com/5pirit5eal/swim-gen/commit/4c25fd5e7e849ce7fcd1039c48eff0031c2905ac))

## [2.38.1](https://github.com/5pirit5eal/swim-gen/compare/v2.38.0...v2.38.1) (2026-05-11)

### Bug Fixes

* **a11y:** improve accessibility and fix canonical link typo ([d0d9b52](https://github.com/5pirit5eal/swim-gen/commit/d0d9b52b21d9b8687c97f1fbe7ea030fb01bcd35)), closes [#1a6d93](https://github.com/5pirit5eal/swim-gen/issues/1a6d93) [#145775](https://github.com/5pirit5eal/swim-gen/issues/145775)
* **a11y:** localise aria-label strings in sidebar and drill filters ([eee22a7](https://github.com/5pirit5eal/swim-gen/commit/eee22a78b28bd1c5e228891f04503b5d3cdd1df4))
* **perf:** address Copilot review issues in lazy-loading and nginx caching ([f2e1e28](https://github.com/5pirit5eal/swim-gen/commit/f2e1e28c142f8c21c26c643acadfc56996531ffe))

### Performance Improvements

* **assets:** convert background images from PNG to WebP ([70f7089](https://github.com/5pirit5eal/swim-gen/commit/70f70896e1982233885cba743cf616096c8a6e31))
* **bundle:** lazy-load Supabase and driver.js to reduce initial JS ([663208a](https://github.com/5pirit5eal/swim-gen/commit/663208a78a2b4864b6c529a4cedcc0def71c0c79))
* **nginx:** enable gzip, long-term caching, and security headers ([3d6c0b0](https://github.com/5pirit5eal/swim-gen/commit/3d6c0b04539b793c6ba6bbe09eb1e29fc461a0fc))

## [2.38.0](https://github.com/5pirit5eal/swim-gen/compare/v2.37.1...v2.38.0) (2026-05-11)

### Features

* add BigQuery telemetry infrastructure ([0ab977e](https://github.com/5pirit5eal/swim-gen/commit/0ab977e1dd3a56842e718f80748dc8cb22f1b5c9))
* add BigQuery views for Looker Studio dashboard ([ef94033](https://github.com/5pirit5eal/swim-gen/commit/ef94033abc010cd1e8d1b48b72fc27b53bc5fc62))
* add billing dataset, OTel env vars, and telemetry docs ([999791d](https://github.com/5pirit5eal/swim-gen/commit/999791d0c46dce0e9e79a3ffd2cfee7cf9dbad9a))
* add OpenTelemetry tracing and structured logging to BFF and backend ([20d3952](https://github.com/5pirit5eal/swim-gen/commit/20d3952680e1f43e2e98004fac3a424c36ea34c2))
* add per-route rollups and monthly MAU to telemetry views ([681c6f4](https://github.com/5pirit5eal/swim-gen/commit/681c6f479f798776ab56d1893e29048acd69b7c6))
* add telemetry IAM roles for backend and frontend service accounts ([8be06a2](https://github.com/5pirit5eal/swim-gen/commit/8be06a20d0a9c658697f0d5d0be982f46d5aa38c))
* rework telemetry to log bucket + linked dataset + monitoring dashboard ([cddf76b](https://github.com/5pirit5eal/swim-gen/commit/cddf76b9ddf823ec82ba561900ccd4c253eeae51))

### Bug Fixes

* add trailing backslash to docker build-arg command in deployments README ([76322c5](https://github.com/5pirit5eal/swim-gen/commit/76322c5a58b51fbd78bad1e9036ad41c111244d1))
* address Copilot review issues from PR [#235](https://github.com/5pirit5eal/swim-gen/issues/235) ([af16f5c](https://github.com/5pirit5eal/swim-gen/commit/af16f5c3098d34d0956b7c45e31c1e12546d52ab))
* correct _AllLogs schema and remove invalid sink IAM binding ([089861f](https://github.com/5pirit5eal/swim-gen/commit/089861f72dd9f85f641dbfa9933b3997b1847bdb))
* exclude frontend stdout/stderr from long-term log sink ([ee9eb9c](https://github.com/5pirit5eal/swim-gen/commit/ee9eb9c38c7a9574529274569fd54c2491a747c4))
* remove unused observability analytics IAM bindings ([36f5fd6](https://github.com/5pirit5eal/swim-gen/commit/36f5fd6ed8096bcc5ca48a660611e2dd986b98f1))
* rename plaintext_value to value in github_actions_environment_secret ([8354b67](https://github.com/5pirit5eal/swim-gen/commit/8354b6762d737980ce7cdd4171f36cb4f48799f7))
* resource.labels is JSON inside a STRUCT, not a top-level JSON ([485ba57](https://github.com/5pirit5eal/swim-gen/commit/485ba57e610b199a7fabfe7cd843f30b6502ea45))

## [2.37.1](https://github.com/5pirit5eal/swim-gen/compare/v2.37.0...v2.37.1) (2026-05-08)

### Bug Fixes

* added better formatting of multiselect ([37d202a](https://github.com/5pirit5eal/swim-gen/commit/37d202a5bc422f2ddc7c1b43849c6ff9f104f1ad))
* align test fixture names and descriptions with actual nesting depth ([e115b86](https://github.com/5pirit5eal/swim-gen/commit/e115b8620b4cb6a21b7e028a1cc96db570e8810f))
* **backend:** set explicit Docker build platform for Apple Silicon ([369d6e4](https://github.com/5pirit5eal/swim-gen/commit/369d6e4ddf448f9978f208673d8814e511126bcf))
* **backend:** use reflect.Pointer instead of deprecated reflect.Ptr ([e92ef1c](https://github.com/5pirit5eal/swim-gen/commit/e92ef1cba7683af438b48b04ebe8cee240fee37b))
* tag image explicitly ([07a41fb](https://github.com/5pirit5eal/swim-gen/commit/07a41fbc50f1ae38b283c316a9dc604b9e5b0d46))

## [2.37.0](https://github.com/5pirit5eal/swim-gen/compare/v2.36.0...v2.37.0) (2026-03-23)

### Features

* add ' x ' pattern detection for subrow candidates ([e27574d](https://github.com/5pirit5eal/swim-gen/commit/e27574d82c028560750d9907a8412d2e7f4229c9))
* add equipment column to table display and fix formatting ([c5032f3](https://github.com/5pirit5eal/swim-gen/commit/c5032f353c1f4e6dd1b3764f598061a052faf6ba))
* add equipment i18n constants and translation strings ([227fddc](https://github.com/5pirit5eal/swim-gen/commit/227fddcaab08a910502c7ed7520013f6e679e921))
* add new scraper implementation for genai ([dce0daa](https://github.com/5pirit5eal/swim-gen/commit/dce0daa75c84f97dbccd37c1e7bc1ca8f6cc722d))
* add sanitization in RAG scraper for PostgreSQL safety ([b64bed6](https://github.com/5pirit5eal/swim-gen/commit/b64bed6d9a89a505f0edbf8a5ff24ffcace9952d))
* add structured logging with slog ([bc4b3ec](https://github.com/5pirit5eal/swim-gen/commit/bc4b3ec63648b5a5466c8ccdf362b6db8947222a))
* enable Supabase connection pooler and add query snippets ([bf0fba6](https://github.com/5pirit5eal/swim-gen/commit/bf0fba64b81fc5fa654babf528e6abe7ca63d1ce))
* enhance prompt templates with equipment detection and subrow examples ([775d770](https://github.com/5pirit5eal/swim-gen/commit/775d770a47f353957106707008042b278b799c88))
* **form:** add smooth transition animation to advanced settings panel ([11373c7](https://github.com/5pirit5eal/swim-gen/commit/11373c77c32769f63e3311d733c1f6feac7e503f))
* **frontend:** add Equipment field to Row type ([4769e1e](https://github.com/5pirit5eal/swim-gen/commit/4769e1e880eafb94bfd796cc7fa8f3d9b73b0259))
* **genai:** add equipment detection instructions to prompt ([9175f2c](https://github.com/5pirit5eal/swim-gen/commit/9175f2c3642af30453a64e1a7048e115c777489c))
* **genai:** add validation after plan restructure ([ae9a654](https://github.com/5pirit5eal/swim-gen/commit/ae9a65403e87cfaa0a7f632bb4aa0004754bae4e))
* **genai:** enhance prompts for subrow handling and terminology ([1d3e4b8](https://github.com/5pirit5eal/swim-gen/commit/1d3e4b8af6d7c619761821a9b1dcf91fd13539d5))
* **genai:** implement RestructurePlan for nested structure optimization ([0a7c2d6](https://github.com/5pirit5eal/swim-gen/commit/0a7c2d6829bb54dae7643379977bf94be50b2ca3))
* **genai:** update prompts for nested structure support ([ba381ca](https://github.com/5pirit5eal/swim-gen/commit/ba381caa3ab63334396fb66665c7656a8fdb8b24))
* **models:** add Equipment field to Row struct ([ce0c54e](https://github.com/5pirit5eal/swim-gen/commit/ce0c54ec5eb447c6e4dec90f14586b4d66b1d6e7))
* **models:** add EquipmentType system with German values ([4c983c3](https://github.com/5pirit5eal/swim-gen/commit/4c983c3dcd2046770442d015fca1638ed8a6ff11))
* **models:** add nested children support for compound exercise sets ([c016926](https://github.com/5pirit5eal/swim-gen/commit/c01692643770d77b587b56ac4631c3ab94c13651))
* **pdf:** implement subrow rendering with content aggregation ([29072b7](https://github.com/5pirit5eal/swim-gen/commit/29072b73dc516a9eafd2b2cca53857c854bbefdf))
* rename Children to SubRows for nested table structures ([d529848](https://github.com/5pirit5eal/swim-gen/commit/d529848cd06d2c02947bedbf862be47be3b440f8))
* **training:** add equipment multiselect in PlanRowCard ([d6f5ce3](https://github.com/5pirit5eal/swim-gen/commit/d6f5ce36806027c1e23fe1cd0dd590f93fec0868))
* **training:** add expand/collapse animation for subrows ([415101c](https://github.com/5pirit5eal/swim-gen/commit/415101c75a651bf10daf6932538b7375fa714b67))

### Bug Fixes

* deleted sisyphus files and added the dir to gitignore ([f3809e8](https://github.com/5pirit5eal/swim-gen/commit/f3809e830c5a47c25addfcdf7e0a3ecdc3ceb924))
* **planrow:** use parseFloat for Amount and Distance fields ([242ee93](https://github.com/5pirit5eal/swim-gen/commit/242ee93c227550d588bea06cf3c1a45a7ab22a1b))
* **scraper:** add explicit jsonb cast for plan_table insert ([74862a6](https://github.com/5pirit5eal/swim-gen/commit/74862a68f565b7008ccd40b624b197ef9b7cffc5))
* **typescript:** correct type annotation in TrainingPlanDisplay ([839df9e](https://github.com/5pirit5eal/swim-gen/commit/839df9e7b952797d4aef29f98751584eacdb5b11))
* Update deployments/supabase/config.toml ([1cc3934](https://github.com/5pirit5eal/swim-gen/commit/1cc393409c91fb9febbc1b2b414881cc42f4f0eb))

## [2.36.0](https://github.com/5pirit5eal/swim-gen/compare/v2.35.0...v2.36.0) (2026-02-24)

### Features

* **workflow:** add auth step for Google Cloud credentials ([f0b4d95](https://github.com/5pirit5eal/swim-gen/commit/f0b4d953e23935d9537306c67fbed21b5ee0960f))
* **workflow:** add auth step for Google Cloud credentials ([#216](https://github.com/5pirit5eal/swim-gen/issues/216)) ([ccbcded](https://github.com/5pirit5eal/swim-gen/commit/ccbcdedfc23f2bd5377e52e0c837e38adf3442e4))
* **workflow:** add automated dependency update workflow ([a2a4fa0](https://github.com/5pirit5eal/swim-gen/commit/a2a4fa06286722743b1b4b05dd6df80cda9d0cad))
* **workflow:** add automated dependency update workflow ([#213](https://github.com/5pirit5eal/swim-gen/issues/213)) ([2c800a4](https://github.com/5pirit5eal/swim-gen/commit/2c800a485a22b05fb8746dafccde0bdfc6e56722))
* **workflow:** rename dependency update workflow file ([78c31b4](https://github.com/5pirit5eal/swim-gen/commit/78c31b437b8bbfaae95d2d720303b79c7f59e1a2))

### Bug Fixes

* **workflow:** update OpenCode model and region configuration ([e514acb](https://github.com/5pirit5eal/swim-gen/commit/e514acb803e583e299e3c2c9fa7a21045c057c8a))
* **workflow:** update OpenCode model and region configuration ([#217](https://github.com/5pirit5eal/swim-gen/issues/217)) ([4d2224d](https://github.com/5pirit5eal/swim-gen/commit/4d2224d5cf4446338e1f2d51a7f5e63b162c72a0))

### Performance Improvements

* **backend:** optimize string building in chat history formatting ([aab283f](https://github.com/5pirit5eal/swim-gen/commit/aab283fc1e57de7e87190039abaadc1742758ea8))

## [2.35.0](https://github.com/5pirit5eal/swim-gen/compare/v2.34.0...v2.35.0) (2025-12-29)

### Features

* added more communication of value ([832b522](https://github.com/5pirit5eal/swim-gen/commit/832b52292c9637f9ea1d8ef5896ca115edb71004))

## [2.34.0](https://github.com/5pirit5eal/swim-gen/compare/v2.33.0...v2.34.0) (2025-12-29)

### Features

* 143 technique drill search ([#203](https://github.com/5pirit5eal/swim-gen/issues/203)) ([d870dcd](https://github.com/5pirit5eal/swim-gen/commit/d870dcd1eca221b149630ae6cdf575fe0d06dc89))
* added drill search components and endpoint ([4b1d6eb](https://github.com/5pirit5eal/swim-gen/commit/4b1d6ebb3240484500175481c4b7cc430cb4da7f))
* added drill search to home view ([c275171](https://github.com/5pirit5eal/swim-gen/commit/c275171e00e25202ce051179ae657bce29764440))

## [2.33.0](https://github.com/5pirit5eal/swim-gen/compare/v2.32.0...v2.33.0) (2025-12-28)

### Features

* upgraded the darkmode image ([#202](https://github.com/5pirit5eal/swim-gen/issues/202)) ([6981511](https://github.com/5pirit5eal/swim-gen/commit/6981511830edbff26908a5802f7db5316ace373e))

## [2.32.0](https://github.com/5pirit5eal/swim-gen/compare/v2.31.0...v2.32.0) (2025-12-28)

### Features

* added prefetching of drill links ([d1b205c](https://github.com/5pirit5eal/swim-gen/commit/d1b205cb5f0e4fce520576fcf053d467cf19586b))

### Bug Fixes

* 197 improve spacing of multi line content ([#200](https://github.com/5pirit5eal/swim-gen/issues/200)) ([ed0e03d](https://github.com/5pirit5eal/swim-gen/commit/ed0e03d70d0159bcb95f8e271d36d0e084dae000))
* added fix for spacing issue ([90711cf](https://github.com/5pirit5eal/swim-gen/commit/90711cf6ce2f5bd29bf6db65f70f4d2d41c2b37e))
* fix player inconsistency ([edd75f9](https://github.com/5pirit5eal/swim-gen/commit/edd75f9b707ec49937eabf62a446b07b66e0c623))

## [2.31.0](https://github.com/5pirit5eal/swim-gen/compare/v2.30.0...v2.31.0) (2025-12-28)

### Features

* 198 fix and enhance markdown link display ([#199](https://github.com/5pirit5eal/swim-gen/issues/199)) ([a34784d](https://github.com/5pirit5eal/swim-gen/commit/a34784da023ba9d5c5cb2ef382e930e4f39b4af5))
* did some restyling of frontend ([84031fa](https://github.com/5pirit5eal/swim-gen/commit/84031faeef73e5ecb5e7f0fac91eda6372684939))
* redesigned darkmode ([7d60e1e](https://github.com/5pirit5eal/swim-gen/commit/7d60e1e161a27620e66d2a2a8755734f11af4146))

### Bug Fixes

* fixed failing tests ([3922584](https://github.com/5pirit5eal/swim-gen/commit/3922584c35c8b9f2c43a8f80107047f3262f0774))
* fixed url parsing ([bfbaa2d](https://github.com/5pirit5eal/swim-gen/commit/bfbaa2d679a05ff90f7ebc7bdba025fa9c1df6c7))

## [2.30.0](https://github.com/5pirit5eal/swim-gen/compare/v2.29.1...v2.30.0) (2025-12-28)

### Features

* 193 add videos and longer texts to the exercises ([#196](https://github.com/5pirit5eal/swim-gen/issues/196)) ([df00693](https://github.com/5pirit5eal/swim-gen/commit/df006939719c2be7784d493ff3030ef449cfda9b))
* added all videos for all drills where available ([6c242f9](https://github.com/5pirit5eal/swim-gen/commit/6c242f98f207a9a79c4f71b570b0bcc0cc68f6bb))
* added cicd script for maintenance ([16ed6c2](https://github.com/5pirit5eal/swim-gen/commit/16ed6c298bb16579aa1cc65bd7c4388969011081))
* added embedded videos for the first few exercises ([4c02202](https://github.com/5pirit5eal/swim-gen/commit/4c022022f99ccb17564541e6af7bd3a54dff3995))

## [2.29.1](https://github.com/5pirit5eal/swim-gen/compare/v2.29.0...v2.29.1) (2025-12-27)

### Bug Fixes

* 174 implement pdf export with grounded urls ([#195](https://github.com/5pirit5eal/swim-gen/issues/195)) ([bec7834](https://github.com/5pirit5eal/swim-gen/commit/bec783405bde3b7526e0efcd19af6e79046a782d))
* fixed cicd lfs use ([ddfa54c](https://github.com/5pirit5eal/swim-gen/commit/ddfa54ce44a87ca5584e3391356396ea7a65c0e5))
* removed hyperlinks from pdf ([ddb3c0b](https://github.com/5pirit5eal/swim-gen/commit/ddb3c0bfa2df87e744a61233bd7687ca3a264940))

## [2.29.0](https://github.com/5pirit5eal/swim-gen/compare/v2.28.0...v2.29.0) (2025-12-27)

### Features

* added looping youtube player ([98840c3](https://github.com/5pirit5eal/swim-gen/commit/98840c33bc067e48a4b22dd09ef6ac2ae5a65d94))
* added references for training plans in frontend and backend ([3db1801](https://github.com/5pirit5eal/swim-gen/commit/3db18010bce6527a706c7aede2f2fee4e571eca7))
* added restructured drill view and link cards ([349e184](https://github.com/5pirit5eal/swim-gen/commit/349e1840889012f706c7d6ab4b53fd162707b827))
* finalized drill view ([8300067](https://github.com/5pirit5eal/swim-gen/commit/83000678f183d9a557cf82e23ee5d221fa1ab998))
* finished drill card ([2f06799](https://github.com/5pirit5eal/swim-gen/commit/2f06799ae5fd681b44d96c670412a6528203b509))
* optimized drill link card ([efef115](https://github.com/5pirit5eal/swim-gen/commit/efef115e1503cc312689646c00cf85883a4bc733))

### Bug Fixes

* fixed build issues ([4ff361b](https://github.com/5pirit5eal/swim-gen/commit/4ff361baa1bb708b7fdeadf2a44790e91fe6174f))
* fixed build pipeline ([c34985f](https://github.com/5pirit5eal/swim-gen/commit/c34985fbfa10ae06aa74df7d4919cd038dc84e7e))
* fixed slag typo ([f4649cd](https://github.com/5pirit5eal/swim-gen/commit/f4649cd692c9a9fb5244d181a0c5b9b290d362d3))
* fixed unused import ([774f65b](https://github.com/5pirit5eal/swim-gen/commit/774f65b1c208b1727869879b7613f9634ae7a04f))
* Update data/drills/de.json ([a6c846a](https://github.com/5pirit5eal/swim-gen/commit/a6c846a0a4b4567c3dd35303c06615ca927efdbd))
* Update frontend/src/utils/markdownParser.ts ([5274b0a](https://github.com/5pirit5eal/swim-gen/commit/5274b0a7e2bcb810e6fff0ae3c4d81a497d8e54c))
* Update frontend/src/utils/markdownParser.ts ([7bb8126](https://github.com/5pirit5eal/swim-gen/commit/7bb81263c643320737f100e1e8349690dd3b29e3))
* Update frontend/src/utils/markdownParser.ts ([09ce1fc](https://github.com/5pirit5eal/swim-gen/commit/09ce1fcb3b89162ebaf43af6d0319fdc73d425f2))
* Update frontend/src/utils/markdownParser.ts ([6d06c15](https://github.com/5pirit5eal/swim-gen/commit/6d06c15c535ea023cc7f3aa04588d431ddf261f0))
* Update frontend/src/utils/markdownParser.ts ([33e8d40](https://github.com/5pirit5eal/swim-gen/commit/33e8d40aab2edd9dd2dc8db0d58599f9c6f85e5a))
* Update frontend/src/utils/markdownParser.ts ([3792764](https://github.com/5pirit5eal/swim-gen/commit/379276475afc6df4df366af9bda2d734b0dbf86d))
* Update frontend/src/utils/markdownParser.ts ([aeda5bc](https://github.com/5pirit5eal/swim-gen/commit/aeda5bc9954a2e3b8dc5297c0c2fe9fab91f41a2))
* Update frontend/src/utils/markdownParser.ts ([aa01fa6](https://github.com/5pirit5eal/swim-gen/commit/aa01fa6c79bd4e6ef327bf61309f07d163a416f4))
* Update frontend/src/utils/markdownParser.ts ([ddff7c8](https://github.com/5pirit5eal/swim-gen/commit/ddff7c8fbdcbf366a3a230a37b63ca2ba60a6612))
* Update frontend/src/utils/markdownParser.ts ([73a976d](https://github.com/5pirit5eal/swim-gen/commit/73a976d1658caf41fbf3f23139eb6e04e507085f))

## [2.28.0](https://github.com/5pirit5eal/swim-gen/compare/v2.27.0...v2.28.0) (2025-12-26)

### Features

* added exercise drills ([d36f722](https://github.com/5pirit5eal/swim-gen/commit/d36f722cfff48bcc267081dc8f660fb94e1bbcaa))
* added fix for race conditino ([72c228e](https://github.com/5pirit5eal/swim-gen/commit/72c228e619996c511fbde7601c92d6babc167d06))

## [2.27.0](https://github.com/5pirit5eal/swim-gen/compare/v2.26.0...v2.27.0) (2025-12-26)

### Features

* added drill store to backend ([0d4bb21](https://github.com/5pirit5eal/swim-gen/commit/0d4bb215db12f100b4e707f2cadc9fc19c8c1ca6))

### Bug Fixes

* added rls policies to new table ([b114919](https://github.com/5pirit5eal/swim-gen/commit/b11491944dc071ddc2f0eb8a90cd1fbc42270780))
* fixed slag typo ([ffee78e](https://github.com/5pirit5eal/swim-gen/commit/ffee78ef7b455eed2a5d5400069e31fcef181dde))

## [2.26.0](https://github.com/5pirit5eal/swim-gen/compare/v2.25.0...v2.26.0) (2025-12-25)

### Features

* added a public bucket to the infra and cicd ([20c5245](https://github.com/5pirit5eal/swim-gen/commit/20c5245185fd1cccb0cd4963fd08e55f79d98efa))
* added a public bucket to the infra and cicd ([#190](https://github.com/5pirit5eal/swim-gen/issues/190)) ([b333795](https://github.com/5pirit5eal/swim-gen/commit/b33379557b82d77ec98f18ce40f80e35eef65241))
* added image files to bucket ([a018591](https://github.com/5pirit5eal/swim-gen/commit/a0185913665c82629c930da49ff8dff2ad2ea3f6))

## [2.25.0](https://github.com/5pirit5eal/swim-gen/compare/v2.24.2...v2.25.0) (2025-12-25)

### Features

* added all exercise images for breaststroke ([d5cc8f7](https://github.com/5pirit5eal/swim-gen/commit/d5cc8f781c6ddb4cd6937dbeff1a423702a15cd8))
* added all images for freestyle ([c5824b0](https://github.com/5pirit5eal/swim-gen/commit/c5824b00f799855b5b11e388069baf0d64c826eb))
* added basic cli template ([645e955](https://github.com/5pirit5eal/swim-gen/commit/645e9550d3ff1a43499a8b86e27d6dbdc8cce68f))
* added drills for backstroke in german ([4be98c0](https://github.com/5pirit5eal/swim-gen/commit/4be98c03ad90b38c4fcf0acbc2e5e0354c22f6d1))
* added drills for butterfly ([1f1008c](https://github.com/5pirit5eal/swim-gen/commit/1f1008c4fed67281fd55ac3584dc9087c6ceba96))
* added freestyle in de ([3e7482a](https://github.com/5pirit5eal/swim-gen/commit/3e7482a1dc105d95cf8f88ed1f271648379e4187))
* added german breast stroke drills ([555c8e7](https://github.com/5pirit5eal/swim-gen/commit/555c8e739369cc1d8a52f39c9b3bfec313d4a2be))
* added git lfs for image files ([53c5963](https://github.com/5pirit5eal/swim-gen/commit/53c59635e3c30e49fde198e0715a51a18e80b81d))
* added images for all remaining exercises ([d83a7fa](https://github.com/5pirit5eal/swim-gen/commit/d83a7fac84aae1b6e8b56baddcd73a8f58079564))
* added images for backstroke drills ([cf37c97](https://github.com/5pirit5eal/swim-gen/commit/cf37c97b14e52fa94329010cdf661efcf95e331f))
* added most freestyle images ([9640494](https://github.com/5pirit5eal/swim-gen/commit/964049450b467c3eeec83a98a837064d95573fd9))
* added the first few images ([ebd04ea](https://github.com/5pirit5eal/swim-gen/commit/ebd04ea684bd594a0f3716d0bbe7df252f256a6b))
* translated to english ([ea8570d](https://github.com/5pirit5eal/swim-gen/commit/ea8570d6bfdec940995b17f64ad21283962bf1d7))

## [2.24.2](https://github.com/5pirit5eal/swim-gen/compare/v2.24.1...v2.24.2) (2025-12-19)

### Bug Fixes

* disable setting for anonymous users ([486ed35](https://github.com/5pirit5eal/swim-gen/commit/486ed35a19307f72cbd89213d2cf064c1a500f7d))
* disable setting for anonymous users ([#187](https://github.com/5pirit5eal/swim-gen/issues/187)) ([3b5f6e8](https://github.com/5pirit5eal/swim-gen/commit/3b5f6e8bae3f736e9a4162a586f23e8e5b2c5e5c))

## [2.24.1](https://github.com/5pirit5eal/swim-gen/compare/v2.24.0...v2.24.1) (2025-12-19)

### Bug Fixes

* added correct error code ([d5c9f20](https://github.com/5pirit5eal/swim-gen/commit/d5c9f20e95db286af8b0e63d8a5a4127288a742d))
* fixed displaying interaction for user that are not logged in ([0df6eb8](https://github.com/5pirit5eal/swim-gen/commit/0df6eb8852c4a2c99f4ea9c854daa83f10e7c4cc))

## [2.24.0](https://github.com/5pirit5eal/swim-gen/compare/v2.23.2...v2.24.0) (2025-12-19)

### Features

* made sharing and exporting single click and more prominent ([#183](https://github.com/5pirit5eal/swim-gen/issues/183)) ([c857d2f](https://github.com/5pirit5eal/swim-gen/commit/c857d2f69619796d1ac294b272fd6c68ebe056d7))
* rewrote sharing to be ios and other optimized and more prominent ([283b723](https://github.com/5pirit5eal/swim-gen/commit/283b723d8fcca85669c11f5b361d2a1276467d1c))

### Bug Fixes

* added specific fix for ios ([404ba73](https://github.com/5pirit5eal/swim-gen/commit/404ba733f98a7da4f37331688a737e6c22e38d68))

## [2.23.2](https://github.com/5pirit5eal/swim-gen/compare/v2.23.1...v2.23.2) (2025-12-19)

### Bug Fixes

* fixed wrong RLS policy for shared plans ([ee4ad87](https://github.com/5pirit5eal/swim-gen/commit/ee4ad8702d20aaf8c1dce3e0aded4ce3e7b92fb9))
* fixed wrong RLS policy for shared plans ([#182](https://github.com/5pirit5eal/swim-gen/issues/182)) ([23568f7](https://github.com/5pirit5eal/swim-gen/commit/23568f7ff1a57035528246c1604799004d59f929))

## [2.23.1](https://github.com/5pirit5eal/swim-gen/compare/v2.23.0...v2.23.1) (2025-12-17)

### Bug Fixes

* fixed plan import ([cf8f2a6](https://github.com/5pirit5eal/swim-gen/commit/cf8f2a6a8c500b3c95ad950473ee33d2ddf0c7f5))
* fixed plan import ([#178](https://github.com/5pirit5eal/swim-gen/issues/178)) ([745ade4](https://github.com/5pirit5eal/swim-gen/commit/745ade4544e8851ac31d88dd249ba4fea20c6292))
* Update frontend/src/views/HomeView.vue ([28a5e91](https://github.com/5pirit5eal/swim-gen/commit/28a5e916b15dc21c4b482004118d27fe0249a868))

## [2.23.0](https://github.com/5pirit5eal/swim-gen/compare/v2.22.0...v2.23.0) (2025-12-17)

### Features

* removed scraping endpoint and optimized bff for multipart data ([b4d501f](https://github.com/5pirit5eal/swim-gen/commit/b4d501fd864f5f721b3cd1a362023e784e091f8a))
* removed scraping endpoint and optimized bff for multipart data ([#177](https://github.com/5pirit5eal/swim-gen/issues/177)) ([e2e4daf](https://github.com/5pirit5eal/swim-gen/commit/e2e4dafa1058b18a803348b1768e5e315cd86088))

## [2.22.0](https://github.com/5pirit5eal/swim-gen/compare/v2.21.2...v2.22.0) (2025-12-14)

### Features

* 167 update images and add logo image for oauth ([#168](https://github.com/5pirit5eal/swim-gen/issues/168)) ([f26ad1f](https://github.com/5pirit5eal/swim-gen/commit/f26ad1f4769d8b1e0de14ff748600e54c339a8f2))
* added optimization of build chunks ([169d9dc](https://github.com/5pirit5eal/swim-gen/commit/169d9dc48402b8979282dee05b6293bf368a0036))
* split node modules into more granular chunks ([5056d54](https://github.com/5pirit5eal/swim-gen/commit/5056d54d99d8fdeb81081c5b4deba26a49dc8610))
* updated the light mode images ([f5c2e67](https://github.com/5pirit5eal/swim-gen/commit/f5c2e676d4ef9b4dcefdef84f0e7fc66fd0fad5a))

## [2.21.2](https://github.com/5pirit5eal/swim-gen/compare/v2.21.1...v2.21.2) (2025-12-14)

### Bug Fixes

* added privacy html to the project ([a8bc445](https://github.com/5pirit5eal/swim-gen/commit/a8bc44504834a16fa838140b99ab78cfc4c3aebc))
* added privacy html to the project ([#166](https://github.com/5pirit5eal/swim-gen/issues/166)) ([0e034af](https://github.com/5pirit5eal/swim-gen/commit/0e034af33f45f35446995f1b7527f37303fe8d62))

## [2.21.1](https://github.com/5pirit5eal/swim-gen/compare/v2.21.0...v2.21.1) (2025-12-14)

### Bug Fixes

* added a noscript section to index.html ([9ac51c2](https://github.com/5pirit5eal/swim-gen/commit/9ac51c24fe8ab7ef5f389c71d4956df00b6dc999))
* added a noscript section to index.html ([#165](https://github.com/5pirit5eal/swim-gen/issues/165)) ([fd0d306](https://github.com/5pirit5eal/swim-gen/commit/fd0d3069d77767d648b080291579a72951d51b27))

## [2.21.0](https://github.com/5pirit5eal/swim-gen/compare/v2.20.1...v2.21.0) (2025-12-14)

### Features

* added separate privacy and terms html ([a9f9297](https://github.com/5pirit5eal/swim-gen/commit/a9f9297565acc3bd56e58c234e8229ea7bf90678))
* added separate privacy and terms html ([#164](https://github.com/5pirit5eal/swim-gen/issues/164)) ([18637f3](https://github.com/5pirit5eal/swim-gen/commit/18637f3e022ea964ffd3c4374ad4985375a88e42))

## [2.20.1](https://github.com/5pirit5eal/swim-gen/compare/v2.20.0...v2.20.1) (2025-12-14)

### Bug Fixes

* fixed the missing dot ([b7a6d8b](https://github.com/5pirit5eal/swim-gen/commit/b7a6d8b5e9d091db6bcf8ab10ba5fd169afc196c))
* fixed the missing dot ([#162](https://github.com/5pirit5eal/swim-gen/issues/162)) ([2cfccbb](https://github.com/5pirit5eal/swim-gen/commit/2cfccbb1265757c618f62462953028e8a589042f))

## [2.20.0](https://github.com/5pirit5eal/swim-gen/compare/v2.19.0...v2.20.0) (2025-12-14)

### Features

* added plan title as filename ([0f01bd9](https://github.com/5pirit5eal/swim-gen/commit/0f01bd9023701dcd22ad2f989b6c3888afbd44e4))
* added plan title as filename ([#160](https://github.com/5pirit5eal/swim-gen/issues/160)) ([0e37f66](https://github.com/5pirit5eal/swim-gen/commit/0e37f66a427a220db89cdf17557f41f32f215c99))

## [2.19.0](https://github.com/5pirit5eal/swim-gen/compare/v2.18.0...v2.19.0) (2025-12-14)

### Features

* updated the terraform config for prod and added about me view ([4190944](https://github.com/5pirit5eal/swim-gen/commit/4190944f175f676906632606e3b2222c503e23f3))
* updated the terraform config for prod and added about me view ([#158](https://github.com/5pirit5eal/swim-gen/issues/158)) ([b0e5cdd](https://github.com/5pirit5eal/swim-gen/commit/b0e5cdda1e795b47a5ddb4e8be4395b56840aef1))

## [2.18.0](https://github.com/5pirit5eal/swim-gen/compare/v2.17.0...v2.18.0) (2025-12-13)

### Features

* added multilanguage emails ([3df63f7](https://github.com/5pirit5eal/swim-gen/commit/3df63f7dd79014bf3ee1fda4fc345d4d1784b8f9))
* added multilanguage emails ([#157](https://github.com/5pirit5eal/swim-gen/issues/157)) ([538ebfb](https://github.com/5pirit5eal/swim-gen/commit/538ebfb7d6b6f375e6e07f4a69e29a066cdf49e4))

### Bug Fixes

* fixed tests ([0e79dc8](https://github.com/5pirit5eal/swim-gen/commit/0e79dc8bc0965ad983e6713dcc28d05b8fc452b2))

## [2.17.0](https://github.com/5pirit5eal/swim-gen/compare/v2.16.1...v2.17.0) (2025-12-13)

### Features

* added some extra text for tutorial ([0639161](https://github.com/5pirit5eal/swim-gen/commit/063916121e07d75eb1a8e1f2c373781c03264c73))
* made formats more mobile friendly ([332773f](https://github.com/5pirit5eal/swim-gen/commit/332773fd5aec40c7dc092ef32ac6bee3e7a76ff3))

### Bug Fixes

* 154 apply feedback ([#155](https://github.com/5pirit5eal/swim-gen/issues/155)) ([9ea6130](https://github.com/5pirit5eal/swim-gen/commit/9ea61304534ed7bf99162efaaf316ade511db6e4))
* Update frontend/src/layout/AppSidebar.vue ([52d0ad9](https://github.com/5pirit5eal/swim-gen/commit/52d0ad93c2475c1f74207378e90be03b48d87d4f))
* Update frontend/src/layout/AppSidebar.vue ([e887d2a](https://github.com/5pirit5eal/swim-gen/commit/e887d2a966a7d995c129715bff680373929fd0b5))

## [2.16.1](https://github.com/5pirit5eal/swim-gen/compare/v2.16.0...v2.16.1) (2025-12-13)

### Bug Fixes

* fixed communication of registration ([2d1c981](https://github.com/5pirit5eal/swim-gen/commit/2d1c9812e7ff65570277864ee12320202be89edd))
* fixed communication of registration ([#153](https://github.com/5pirit5eal/swim-gen/issues/153)) ([be55ac3](https://github.com/5pirit5eal/swim-gen/commit/be55ac336408ac6a4a01d879683a3a54c224d3e5))
* Update frontend/src/locales/de.json ([f0b3f8f](https://github.com/5pirit5eal/swim-gen/commit/f0b3f8f15ca386e71b3c3125a84d64c2a291bfe9))
* Update frontend/src/views/LoginView.vue ([9daf206](https://github.com/5pirit5eal/swim-gen/commit/9daf2066ec99d1c7d2c8b9b541ffbbe17f516ed5))

## [2.16.0](https://github.com/5pirit5eal/swim-gen/compare/v2.15.1...v2.16.0) (2025-12-13)

### Features

* added addition of plan after login ([f4cc145](https://github.com/5pirit5eal/swim-gen/commit/f4cc145bef326e65b498c6166c63dd5a1958e346))
* added conditional formatting for tutorial ([2c40b97](https://github.com/5pirit5eal/swim-gen/commit/2c40b97106b38beb213f10b35fa3c3cc18c12c67))
* added info on deletion to tutorial ([e787296](https://github.com/5pirit5eal/swim-gen/commit/e787296a2b74019cead6e97e831b6153b39af2df))

### Bug Fixes

* fixed some issues with payload and watchers ([1db9072](https://github.com/5pirit5eal/swim-gen/commit/1db90720d4d7cbdf7e624f51c4f1b8490ac0edb0))
* fixed the total meters display for english plans ([463d744](https://github.com/5pirit5eal/swim-gen/commit/463d7440b738abb0128d44b20ef9338cbb46abea))

## [2.15.1](https://github.com/5pirit5eal/swim-gen/compare/v2.15.0...v2.15.1) (2025-12-11)

### Bug Fixes

* fixed rebase error ([f5b032a](https://github.com/5pirit5eal/swim-gen/commit/f5b032a354074021424d91094ca92db2c136f0a9))
* fixed some formatting for mobil ([acc9691](https://github.com/5pirit5eal/swim-gen/commit/acc96918d494ad6b375e10006dc68820329f312b))
* updated logging for backend ([d8ace11](https://github.com/5pirit5eal/swim-gen/commit/d8ace11030cdabb00ccfa0c55f6fccade562e7e3))
* updated logging for backend ([#148](https://github.com/5pirit5eal/swim-gen/issues/148)) ([0ee0772](https://github.com/5pirit5eal/swim-gen/commit/0ee0772647efd156eb60f36884ef5dc40bcdbbaa))

## [2.15.0](https://github.com/5pirit5eal/swim-gen/compare/v2.14.0...v2.15.0) (2025-12-10)

### Features

* cleaned up logging for frontend and bff ([720b5b8](https://github.com/5pirit5eal/swim-gen/commit/720b5b802980a6af5da8542f6736067b5cc0c402))
* cleaned up logging for frontend and bff ([#147](https://github.com/5pirit5eal/swim-gen/issues/147)) ([c4f7017](https://github.com/5pirit5eal/swim-gen/commit/c4f701703218d5aca4eeb2e93d1765e5fc81ac10))

## [2.14.0](https://github.com/5pirit5eal/swim-gen/compare/v2.13.0...v2.14.0) (2025-12-10)

### Features

* added a user tutorial after first page visit ([8816568](https://github.com/5pirit5eal/swim-gen/commit/881656804c49fd2076a262a43d73bb7f2382a774))
* added a user tutorial after first page visit ([#146](https://github.com/5pirit5eal/swim-gen/issues/146)) ([e2af96c](https://github.com/5pirit5eal/swim-gen/commit/e2af96cebb71712271bca2ff7d51a2e09b7720a8))
* removed unnecessary auth check ([c0338a4](https://github.com/5pirit5eal/swim-gen/commit/c0338a4aafc8483241786111d003cdd27df1f201))

### Bug Fixes

* added gap between buttons ([4627ce5](https://github.com/5pirit5eal/swim-gen/commit/4627ce57775b3813cdbb2ecd8bbab259d0f5bfb1))

## [2.13.0](https://github.com/5pirit5eal/swim-gen/compare/v2.12.0...v2.13.0) (2025-12-09)

### Features

* updated the privacy policy and terms of service ([5bd262c](https://github.com/5pirit5eal/swim-gen/commit/5bd262cd83db3f6c3be64bebc9180945ff99c5b0))
* updated the privacy policy and terms of service ([#145](https://github.com/5pirit5eal/swim-gen/issues/145)) ([df94639](https://github.com/5pirit5eal/swim-gen/commit/df946392ecfc2958d4ff017e2160e10832742a5d))

## [2.12.0](https://github.com/5pirit5eal/swim-gen/compare/v2.11.0...v2.12.0) (2025-12-09)

### Features

* 141 allow users to adapt their username ([#144](https://github.com/5pirit5eal/swim-gen/issues/144)) ([454ad07](https://github.com/5pirit5eal/swim-gen/commit/454ad071177ebc11e3168a637dcf243c83994064))
* added error handling to profile store ([6ef0596](https://github.com/5pirit5eal/swim-gen/commit/6ef0596a61e615b88019f7e56fadc0008fb1c66a))
* added password reset, smtp and email templates and edit of username ([2a6df5b](https://github.com/5pirit5eal/swim-gen/commit/2a6df5b68b96c979acea4eb584da7840658ae1bc))
* Apply suggestions from code review ([74523ab](https://github.com/5pirit5eal/swim-gen/commit/74523abd2683a81b8943790b97d2ea0b89f2ce21))

### Bug Fixes

* added error handling to profile ([f8f6d70](https://github.com/5pirit5eal/swim-gen/commit/f8f6d7039bc7db98a1b2871611eac28bca5939c1))
* fixed some formatting of the email templates ([966ffcb](https://github.com/5pirit5eal/swim-gen/commit/966ffcb9b404a9a0cc10c5a5d270b92e46f15f15))

## [2.11.0](https://github.com/5pirit5eal/swim-gen/compare/v2.10.0...v2.11.0) (2025-12-07)

### Features

* 102 add form for users to submit their desired auth option ([#142](https://github.com/5pirit5eal/swim-gen/issues/142)) ([ea9140b](https://github.com/5pirit5eal/swim-gen/commit/ea9140b977ffed49e1a6bfdb381d1973c814797a))
* added call to action for feedback ([1eda555](https://github.com/5pirit5eal/swim-gen/commit/1eda555af686aa4218c8a2d0e1dbdb950581ab10))
* added feature highlight in registration form ([611cf8a](https://github.com/5pirit5eal/swim-gen/commit/611cf8a034ddb578b17a6880a53632673df8b2f2))

## [2.10.0](https://github.com/5pirit5eal/swim-gen/compare/v2.9.0...v2.10.0) (2025-12-07)

### Features

* added google auth to login and registration ([06899a3](https://github.com/5pirit5eal/swim-gen/commit/06899a399e05534408d09203f8705e89fc0460e8))
* added important note to readme ([89f1067](https://github.com/5pirit5eal/swim-gen/commit/89f106700515efb985e6b78839dd055c4895e281))

## [2.9.0](https://github.com/5pirit5eal/swim-gen/compare/v2.8.0...v2.9.0) (2025-12-06)

### Features

* 114 tp history can be searched ([#139](https://github.com/5pirit5eal/swim-gen/issues/139)) ([a52e19c](https://github.com/5pirit5eal/swim-gen/commit/a52e19c42c94ad4758d1375f8437ee7dce0ad0f0))
* added info on loading ([f413de4](https://github.com/5pirit5eal/swim-gen/commit/f413de4158f92d9336c1a75a16f259e8cd1db091))
* added message for max search results hit ([e681ae6](https://github.com/5pirit5eal/swim-gen/commit/e681ae6ceffc1983a2c5b0fe563ce444493faf38))
* added search bar ([68f7306](https://github.com/5pirit5eal/swim-gen/commit/68f7306a6f17500ee86d45ea8118aa6243022608))

### Bug Fixes

* adjusted page size ([65c93fb](https://github.com/5pirit5eal/swim-gen/commit/65c93fbda46b68229d5b47b23ea0c89d366d3c00))

## [2.8.0](https://github.com/5pirit5eal/swim-gen/compare/v2.7.0...v2.8.0) (2025-12-05)

### Features

* redesign of sidebar and added usage of preferences ([914282d](https://github.com/5pirit5eal/swim-gen/commit/914282dd6e27f92a13553448de6c765020e29ccd))

## [2.7.0](https://github.com/5pirit5eal/swim-gen/compare/v2.6.0...v2.7.0) (2025-12-05)

### Features

* 92 enable deletion of user data ([#136](https://github.com/5pirit5eal/swim-gen/issues/136)) ([9f995aa](https://github.com/5pirit5eal/swim-gen/commit/9f995aa9e160b56e6ea7c6a62687ef34ae8d7888))
* added delete button to profile and preserve feedback on removal from history ([9dd4a42](https://github.com/5pirit5eal/swim-gen/commit/9dd4a42297333f8d84a85c63d1f08cf49edd3c5c))

### Bug Fixes

* all feedback flagged for a plan in backend/internal/rag/history.go ([0d9580a](https://github.com/5pirit5eal/swim-gen/commit/0d9580ac37b260dc6b9902418e916978e97126fe))
* fixed loading animation ([b962a39](https://github.com/5pirit5eal/swim-gen/commit/b962a39abcc982ed8b6d1fcbddfb7a8f6856eb6a))
* fixed test ([aa7943a](https://github.com/5pirit5eal/swim-gen/commit/aa7943a75cab4272fc0163b37b7248dea54fe132))
* forgot to add the env variable ([3634798](https://github.com/5pirit5eal/swim-gen/commit/3634798c56685fbd2b365bd795f932c778cc8f85))

## [2.6.0](https://github.com/5pirit5eal/swim-gen/compare/v2.5.0...v2.6.0) (2025-12-03)

### Features

* added loading animation to chat interaction ([2a287b5](https://github.com/5pirit5eal/swim-gen/commit/2a287b57d0d84a025c86c6be794aac29b3786885))
* added loading animation to chat interaction ([#132](https://github.com/5pirit5eal/swim-gen/issues/132)) ([6cf8ff5](https://github.com/5pirit5eal/swim-gen/commit/6cf8ff5d71adaf5889e348b1d36d1aa41bdc0ca5))

## [2.5.0](https://github.com/5pirit5eal/swim-gen/compare/v2.4.1...v2.5.0) (2025-12-03)

### Features

* 125 sidebar updates ([#131](https://github.com/5pirit5eal/swim-gen/issues/131)) ([cbbb212](https://github.com/5pirit5eal/swim-gen/commit/cbbb2123728b8ff571e07264027e4e6895099860))
* added highlighting to the sidebar ([95ac15d](https://github.com/5pirit5eal/swim-gen/commit/95ac15d8659228408c76e2993a4a1b1a0f4e4a92))
* fixed the border in the sidebar ([82c1fa9](https://github.com/5pirit5eal/swim-gen/commit/82c1fa9a7154134a47d0536197794decce5ff999))
* restyled dropdown menue ([73de096](https://github.com/5pirit5eal/swim-gen/commit/73de09664baeacb29f6173160fbbd4638e8a7146))

### Bug Fixes

* added i18n translations for delete confirmation ([9ddf11b](https://github.com/5pirit5eal/swim-gen/commit/9ddf11bc55fee4caf4c84dcdffc81267b406b4fa))
* fix mulitpart passthrough ([1e8fabd](https://github.com/5pirit5eal/swim-gen/commit/1e8fabdd7caedccf7c6fd1d7fca73a706afcc388))
* toggle only if not kept forever ([091ebf7](https://github.com/5pirit5eal/swim-gen/commit/091ebf7ba272d2099f366d3caec5a9e7c1017965))

## [2.4.1](https://github.com/5pirit5eal/swim-gen/compare/v2.4.0...v2.4.1) (2025-12-02)

### Bug Fixes

* fixed comment workflow ([448302d](https://github.com/5pirit5eal/swim-gen/commit/448302d84bdf7e3d014d98b98797f46850c4cc09))
* fixed comment workflow ([#130](https://github.com/5pirit5eal/swim-gen/issues/130)) ([89f4641](https://github.com/5pirit5eal/swim-gen/commit/89f4641ef189b7409428c2063f22b25aca6ea3a5))

## [2.4.0](https://github.com/5pirit5eal/swim-gen/compare/v2.3.0...v2.4.0) (2025-12-02)

### Features

* 88 tp can be recommended donated ([#129](https://github.com/5pirit5eal/swim-gen/issues/129)) ([2c519f7](https://github.com/5pirit5eal/swim-gen/commit/2c519f70e0fe4fb794115a3f525e962ebe60379c))
* added descriptions to sidebar buttons ([f244411](https://github.com/5pirit5eal/swim-gen/commit/f2444119acbdf78387d0eaecc913f1229a7a53da))
* added feedback option for a plan ([9820200](https://github.com/5pirit5eal/swim-gen/commit/9820200c13cdedea97df4e376bbb147b8b6dba23))
* added ocr for plan extraction ([cc26e08](https://github.com/5pirit5eal/swim-gen/commit/cc26e08366d8d959b97a0fe7f050145de66f40fe))
* added pdf and png file processin ([ebb3ccf](https://github.com/5pirit5eal/swim-gen/commit/ebb3ccfdce4e3d0c7205eafac5e58f995a40ec1a))
* added pdf preview enlarging ([e0e5092](https://github.com/5pirit5eal/swim-gen/commit/e0e50923f43f8b7c17b0668e944455f0c2af258c))
* added preview ([de8160e](https://github.com/5pirit5eal/swim-gen/commit/de8160e77d1b7499343595026e4511289fc08ea8))
* added share button to donated plans ([ac63cd2](https://github.com/5pirit5eal/swim-gen/commit/ac63cd2f1206d3a721dd72c03fa271a0947d5d73))
* added tests for new components and fixed action button flex ([e0eca81](https://github.com/5pirit5eal/swim-gen/commit/e0eca811ecf10a2f35d4a44f21d9782dd95f6587))
* fixed some final issues ([c02e76f](https://github.com/5pirit5eal/swim-gen/commit/c02e76f01b582c5ddbd44d2e7a9718631f9fd276))
* renamed donation to upload to represent a more accuracte description ([3c2539e](https://github.com/5pirit5eal/swim-gen/commit/3c2539e1948cdea9aa1641f6ae9d172b2065fadf))

### Bug Fixes

* added the plan sum for empty table ([c5f45b8](https://github.com/5pirit5eal/swim-gen/commit/c5f45b851da4cd78c62dc745f9b6a94d9ca538f5))
* fixed plan export ([624faab](https://github.com/5pirit5eal/swim-gen/commit/624faab3088fb832733b34a63bac7749601e82b8))
* fixed some layout issues and optimized queries ([c2070fc](https://github.com/5pirit5eal/swim-gen/commit/c2070fc0d09d17ced6ef5beb186af05c1c33363b))

## [2.3.0](https://github.com/5pirit5eal/swim-gen/compare/v2.2.0...v2.3.0) (2025-11-28)

### Features

* 94 add chat interaction for logged in users for adaptation of results ([#124](https://github.com/5pirit5eal/swim-gen/issues/124)) ([e810589](https://github.com/5pirit5eal/swim-gen/commit/e810589d10159b3e12661e417b5ae71cf44aef4e))
* added animations to training plan display edit ([38d8328](https://github.com/5pirit5eal/swim-gen/commit/38d832871137c02e2f896523b69b39d7b5aab8be))
* added chat endpoint and did some manual tests ([47ad03c](https://github.com/5pirit5eal/swim-gen/commit/47ad03cdb85f37c8a7132b635b5b6b016b7346ab))
* added conversation history store ([4ef8120](https://github.com/5pirit5eal/swim-gen/commit/4ef8120e97c29a44490cda2efa74be96a23897af))
* added endpoints for delete ops ([184fb43](https://github.com/5pirit5eal/swim-gen/commit/184fb43978a18c6b2a00f05f7387a0ee3f0cc0ee))
* added other operations for conversation management ([81d7e1d](https://github.com/5pirit5eal/swim-gen/commit/81d7e1d879f4ae8eb13f6c130801e404bbd39b26))
* added some fixes to backend and a basic interaction view ([b0957b8](https://github.com/5pirit5eal/swim-gen/commit/b0957b896917e9dc01a37f79142feb3498747351))
* aligned styling across new views ([37ba479](https://github.com/5pirit5eal/swim-gen/commit/37ba4793184c00a98acc7da051c902f0de6121a1))
* changed the interactive view to tab based ([290d621](https://github.com/5pirit5eal/swim-gen/commit/290d621497bac9f20f4f02120dedf01eb91f8d8d))
* renamed tabs and added a call to action in home page ([dc6b5d3](https://github.com/5pirit5eal/swim-gen/commit/dc6b5d3548eacaf20ebc1485efe78eaddbab1e83))
* setup chat interaction ([8649e13](https://github.com/5pirit5eal/swim-gen/commit/8649e13768af346123fa5f98536678d6008e1b10))
* updated the styling of the edit of title and description ([56cf215](https://github.com/5pirit5eal/swim-gen/commit/56cf21575e8878174ccc384aec19a423044ce361))

### Bug Fixes

* fixed formatting error ([64eb0e1](https://github.com/5pirit5eal/swim-gen/commit/64eb0e136c359c521cbfdbcc37b2863b3a6ce2a9))
* fixed tests that broke ([ac4f7ef](https://github.com/5pirit5eal/swim-gen/commit/ac4f7ef094c8fd26c16cd9a5820705c42712c179))
* removed planOverride from the training plan display ([6f5f7dc](https://github.com/5pirit5eal/swim-gen/commit/6f5f7dc5886fac4bab8f4f64ad04e071ecee9c28))
* removed unnecessary margin ([50188c9](https://github.com/5pirit5eal/swim-gen/commit/50188c91548429d7794a8f9af3b67d846687a957))

## [2.2.0](https://github.com/5pirit5eal/swim-gen/compare/v2.1.0...v2.2.0) (2025-11-23)

### Features

* added icons to buttons, did some styling and ensured all apis work ([006639f](https://github.com/5pirit5eal/swim-gen/commit/006639f6eff494cbacb5a31b14098402b695a729))
* added sharing options, refactored display table and added sharing view ([e6bc6b0](https://github.com/5pirit5eal/swim-gen/commit/e6bc6b08b89ee9a86925816e312836f8f5e92e94))
* load shared plans from history ([0b5993a](https://github.com/5pirit5eal/swim-gen/commit/0b5993a62486c8c950b7a8df420290d2613d019c))
* make the view scroll down ([02bd88a](https://github.com/5pirit5eal/swim-gen/commit/02bd88a7713d0957eec11e804ea891b0c4c537e2))

### Bug Fixes

* add the auth flow to the bff ([9115c86](https://github.com/5pirit5eal/swim-gen/commit/9115c869244987d5e8c8400d653f2dae1f7f67df))
* added build args to compose yml ([ae0e110](https://github.com/5pirit5eal/swim-gen/commit/ae0e1100aa5880a6c6b88fd26724828a840ce8b7))

## [2.1.0](https://github.com/5pirit5eal/swim-gen/compare/v2.0.0...v2.1.0) (2025-11-19)

### Features

* removed mcp support and did some cleanup ([ca4137d](https://github.com/5pirit5eal/swim-gen/commit/ca4137d7f59beb59c94ca0c8d86523c45615487a))
* removed mcp support and did some cleanup ([#118](https://github.com/5pirit5eal/swim-gen/issues/118)) ([d45fec5](https://github.com/5pirit5eal/swim-gen/commit/d45fec5e1cb49167d1c04ec0b680993c1503f370))

## [2.0.0](https://github.com/5pirit5eal/swim-gen/compare/v1.14.0...v2.0.0) (2025-11-19)

### ⚠ BREAKING CHANGES

* addition of user history and massive modification of backend endpoints
* The endpoints are now user specific and require plan ids and/or user ids

### Features

* 90 tp history can be viewed ([#116](https://github.com/5pirit5eal/swim-gen/issues/116)) ([69f9a64](https://github.com/5pirit5eal/swim-gen/commit/69f9a64f305156fdf57a70a4733b745a54022793))
* added better auth callbacks and basic plan history ([f4fb914](https://github.com/5pirit5eal/swim-gen/commit/f4fb914c27634eda64e66f8dcc17f7a962dd44e9))
* added database operations to existing endpoints for query and export ([569d6f6](https://github.com/5pirit5eal/swim-gen/commit/569d6f6d2ca6fc3cfe043d27be3de45e184a610c))
* added first draft of the sidebar ([9411621](https://github.com/5pirit5eal/swim-gen/commit/9411621a987474466fd33acd8679a193d3413a54))
* added history migrations sql file ([6eced62](https://github.com/5pirit5eal/swim-gen/commit/6eced628ee24dc4b916fe83ef01e1914143cb98c))
* added new database changes and updated the backend payloads ([1070266](https://github.com/5pirit5eal/swim-gen/commit/107026687857f443442b700cb1df06a034e517ff))
* added supabase user auth instead of userid in request body ([9e88352](https://github.com/5pirit5eal/swim-gen/commit/9e88352488e8ddd221d441f5d3ed99cb2be0b327))
* added tests and keep forever function ([98bd2b0](https://github.com/5pirit5eal/swim-gen/commit/98bd2b07ac5f5184bb109e6d5be7345ad28dd6c9))
* added toggle for plan permanence ([289aa54](https://github.com/5pirit5eal/swim-gen/commit/289aa54e9dede772bc7ec659ece2f221a9ff3d24))
* added typing and store operations for histoy ([0b8b76d](https://github.com/5pirit5eal/swim-gen/commit/0b8b76de250ffa86e053fe1fbcd7cd1117c01b14))
* added upsert endpoint for plan updates ([93e0b17](https://github.com/5pirit5eal/swim-gen/commit/93e0b17cd7ee389de9d24c21fb6b5f768ae409e2))
* applied updated styling to history sidebar ([e816944](https://github.com/5pirit5eal/swim-gen/commit/e8169442e344efecd0625a7ff70fb2dd34dd2b82))
* finished styling history sidebar ([99fcb7c](https://github.com/5pirit5eal/swim-gen/commit/99fcb7c84f8fbc9737d87dcb6e97c20b74426abf))
* made history sorted by creation date and added full upsert functionality ([f876a14](https://github.com/5pirit5eal/swim-gen/commit/f876a14c2c307e5d4f40d11b472ee0994abdf994))
* replaced placeholder profile values with actual values ([562f84f](https://github.com/5pirit5eal/swim-gen/commit/562f84f97c1b37d1184e440cab1ccde81902d393))
* started styling newly added elements ([7a58cec](https://github.com/5pirit5eal/swim-gen/commit/7a58cecd127925e48b3339c7e869b01f8200f339))

### Bug Fixes

* added the correct max width for profiel ([bfc15c4](https://github.com/5pirit5eal/swim-gen/commit/bfc15c4a05b50777a54949a2c0b5ba87f383e646))
* fix structured response endpoints ([626b196](https://github.com/5pirit5eal/swim-gen/commit/626b196c1a318ddb2cd4949f8430230418da081d))
* fixed migrations file and enpoint ([58da254](https://github.com/5pirit5eal/swim-gen/commit/58da25483901c3d5626c0237a5b1db91fcc146c8))
* fixed the supabase migration in cicd ([9374b68](https://github.com/5pirit5eal/swim-gen/commit/9374b6859a2e867230ae4217069bf8ab0e327e3c))
* fixed type issues and error handling ([ddb421c](https://github.com/5pirit5eal/swim-gen/commit/ddb421cf80b85980e963a25f3d873b213fa9033a))
* fixed workflow ([6df2599](https://github.com/5pirit5eal/swim-gen/commit/6df25994096fdb85215933759f1a486eb89c16d3))
* only show burger icon if logged in ([4dde94f](https://github.com/5pirit5eal/swim-gen/commit/4dde94fae212b85422a7188845b38a1aa4b8b2cb))
* renamed query ([7bbd3f4](https://github.com/5pirit5eal/swim-gen/commit/7bbd3f43044254184c443de6df9676ee20c1f539))

## [1.14.0](https://github.com/5pirit5eal/swim-gen/compare/v1.13.1...v1.14.0) (2025-11-05)

### Features

* added correct routing to for authenticated pages ([413cd37](https://github.com/5pirit5eal/swim-gen/commit/413cd372377405223d0eb5d508de77c6b0fc5db3))
* added formatted profile ([f5cc376](https://github.com/5pirit5eal/swim-gen/commit/f5cc376a7fbaf1b3ddb672f192bcbf89262609a4))
* added profiles schema ([1f5a817](https://github.com/5pirit5eal/swim-gen/commit/1f5a817f4812e0b214b753dcf121e25eff6dede5))
* added translations and screen size responsiveness ([4b3fc7f](https://github.com/5pirit5eal/swim-gen/commit/4b3fc7fbb4149dd99b2f904e8e8cd3a3fede5a91))
* correct error handling ([94e3570](https://github.com/5pirit5eal/swim-gen/commit/94e35706afcd7a05a37557a099a7043950382a9e))
* finished profile ([ab83a47](https://github.com/5pirit5eal/swim-gen/commit/ab83a475c4b1bf3ecb3bb34ea364ffc5d94293a8))
* restyled buttons in header ([dbf7ab8](https://github.com/5pirit5eal/swim-gen/commit/dbf7ab8959c36082ceb06a9eb5dbff1e3c6635b2))

### Bug Fixes

* added some CSS for profile info ([829c0df](https://github.com/5pirit5eal/swim-gen/commit/829c0df5e96f806eafc6d984498bb775c6277689))
* apply template format at correct position ([1cb7e51](https://github.com/5pirit5eal/swim-gen/commit/1cb7e515484173f87db9d5bab7e0d1f3c112a515))
* fixed formatting of statistics ([2fb3cd9](https://github.com/5pirit5eal/swim-gen/commit/2fb3cd94ce03d06cddb2c613142a162b785344fa))
* fixed issues with triggers and functions ([5f466a8](https://github.com/5pirit5eal/swim-gen/commit/5f466a8f638999f8c29989a18fb0d63af3996215))
* fixed tests ([a22570c](https://github.com/5pirit5eal/swim-gen/commit/a22570c9229955355c91972fd744308f89175c1f))

## [1.13.1](https://github.com/5pirit5eal/swim-gen/compare/v1.13.0...v1.13.1) (2025-10-30)

### Bug Fixes

* rename secret to correct name ([ea5af6d](https://github.com/5pirit5eal/swim-gen/commit/ea5af6d9537b10fcba06c2b7f751a3785807762b))
* rename secret to correct name ([#103](https://github.com/5pirit5eal/swim-gen/issues/103)) ([d595547](https://github.com/5pirit5eal/swim-gen/commit/d595547a8998b9fdd39395cfb0e851adcf5b4557))

## [1.13.0](https://github.com/5pirit5eal/swim-gen/compare/v1.12.0...v1.13.0) (2025-10-30)

### Features

* added login buttons and styled them ([72609c5](https://github.com/5pirit5eal/swim-gen/commit/72609c5a186ce2e76c493333ae4ef0535575602a))
* added toasts for login and logout ([556489c](https://github.com/5pirit5eal/swim-gen/commit/556489c8c426546eaa6fcd3bcc9e0a42f101cbc8))
* centered the login and registration functions ([c741c33](https://github.com/5pirit5eal/swim-gen/commit/c741c33e409ad35d57404245b34a7a3b0f982068))

### Bug Fixes

* added Dockerfile ([0575ed9](https://github.com/5pirit5eal/swim-gen/commit/0575ed966f4dfa2857fc84120b3fadaac6694a42))
* added supabase mock for all test ([151538d](https://github.com/5pirit5eal/swim-gen/commit/151538df9966a9a11236b21cb1b45c767c5ac96e))
* corrected missnamed variable ([bc54433](https://github.com/5pirit5eal/swim-gen/commit/bc54433b37a414fd0e1cd58693f1643b858f4ff8))
* fix build and tofu config ([a360aa0](https://github.com/5pirit5eal/swim-gen/commit/a360aa04ebed65526030794b46e55338f21f855a))
* fixed how build variables are used ([ccac2da](https://github.com/5pirit5eal/swim-gen/commit/ccac2da5ee5efbed6473f847da81cc0dd4e9cb50))

## [1.12.0](https://github.com/5pirit5eal/swim-gen/compare/v1.11.0...v1.12.0) (2025-10-24)

### Features

* added export options to frontend ([213da5e](https://github.com/5pirit5eal/swim-gen/commit/213da5e6df8f72591b1cd75e9711ccd36f8230eb))
* added horizontal, large font and english export ([5acce78](https://github.com/5pirit5eal/swim-gen/commit/5acce78c18c0f1dd81b0826165d7b6148f727fec))

### Bug Fixes

* correct update of total row ([74eb012](https://github.com/5pirit5eal/swim-gen/commit/74eb0128b6955390cda59732d22cedf1bbcf6819))
* readded Gesamt marker ([bd669f8](https://github.com/5pirit5eal/swim-gen/commit/bd669f8f9a5bd916973952f2a5ee6bba3032ca2b))

## [1.11.0](https://github.com/5pirit5eal/swim-gen/compare/v1.10.0...v1.11.0) (2025-10-24)

### Features

* 70 enable the user to add rows to table ([#95](https://github.com/5pirit5eal/swim-gen/issues/95)) ([f2898fb](https://github.com/5pirit5eal/swim-gen/commit/f2898fbfef2c7f9df6a62e7eb7db730dd51176bc))
* added + and - operations to editing table ([d235a2f](https://github.com/5pirit5eal/swim-gen/commit/d235a2f258024ffaf3743bc6048498ed023c33d4))
* added correct styling for border and buttons ([5076b86](https://github.com/5pirit5eal/swim-gen/commit/5076b86c7c3737dc53593d41426692d93005fe41))
* added guard rails for adding or removing rows ([9250b73](https://github.com/5pirit5eal/swim-gen/commit/9250b73bb67e508fd3a07015216d2a9920823f46))
* added locales for new ops ([e08251b](https://github.com/5pirit5eal/swim-gen/commit/e08251b450d7508c64f50c31f14722517867d77c))
* added move up and move down on tables ([b74f002](https://github.com/5pirit5eal/swim-gen/commit/b74f002a0e4310a8ebb1f2f4403738f25447bfbc))

## [1.10.0](https://github.com/5pirit5eal/swim-gen/compare/v1.9.0...v1.10.0) (2025-10-23)

### Features

* added rls to all public tables ([03e4fd2](https://github.com/5pirit5eal/swim-gen/commit/03e4fd2dc33002f7aec0b3922f2eb7804cd22447))
* updated migration ([11fb1e2](https://github.com/5pirit5eal/swim-gen/commit/11fb1e2809bd47c524f6783dd1dd933c3b662bd1))
* updated migration ([#87](https://github.com/5pirit5eal/swim-gen/issues/87)) ([2565549](https://github.com/5pirit5eal/swim-gen/commit/2565549daa4b8a8f87fc0d654cb73a82932dc073))

### Bug Fixes

* moved pg_cron extension into the correct schema ([700fee3](https://github.com/5pirit5eal/swim-gen/commit/700fee3b9a074a64c6c9a009845f28fc84ea7b02))

## [1.9.0](https://github.com/5pirit5eal/swim-gen/compare/v1.8.1...v1.9.0) (2025-10-19)

### Features

* added basic supabase and postgres infra and migration files ([c200f26](https://github.com/5pirit5eal/swim-gen/commit/c200f26a8a6b7e4762d93174c7d040e7a853709b))
* added sql migration file ([54c0df7](https://github.com/5pirit5eal/swim-gen/commit/54c0df75a07d13bc3426e7717b8d27dabdd575f8))
* added supabase migration as their own workflow ([3b0e5e6](https://github.com/5pirit5eal/swim-gen/commit/3b0e5e6dbbd7d755e4f9d9820c515fe3239b16a8))
* added supabase project to dev infra ([fad7369](https://github.com/5pirit5eal/swim-gen/commit/fad7369a39bc99e9db4611703ecbc6003134e3b6))
* added supabase to cicd and fixed some issues with roles ([dce76a3](https://github.com/5pirit5eal/swim-gen/commit/dce76a3913a8aa4217e5d6237038ff052ccf169f))
* added supabase token to cicd and intialized the supabase dev db ([b217eca](https://github.com/5pirit5eal/swim-gen/commit/b217ecaca33a875b5550621b8fc38bba025f8135))
* added the configuration to the prod env ([fca0460](https://github.com/5pirit5eal/swim-gen/commit/fca04604958eff9a9786181da364ef5228c03587))
* added the supabase migrations to cic ([b0b3c19](https://github.com/5pirit5eal/swim-gen/commit/b0b3c193b726f612af50092c5ccad3b80744fa52))
* old embeddings are overwritten by new ones ([f1fd972](https://github.com/5pirit5eal/swim-gen/commit/f1fd9728f94fc84a17894a408d3d4db508ca7002))
* updated connection string to supabase ([1a3a487](https://github.com/5pirit5eal/swim-gen/commit/1a3a487df3117fd7a64b0f6ed21d05b8d9196e1a))
* updated the scraper to handle tables correctly ([a47e59d](https://github.com/5pirit5eal/swim-gen/commit/a47e59d1620158527b509265a7b653be4499731f))

### Bug Fixes

* 80 build and deploy to dev doesnt work on manual run ([#82](https://github.com/5pirit5eal/swim-gen/issues/82)) ([5339f46](https://github.com/5pirit5eal/swim-gen/commit/5339f46e54b8deb3dbb4bf9c1ea20d075df34739))
* added acces_token to service variables ([fe16c71](https://github.com/5pirit5eal/swim-gen/commit/fe16c718d34b21594b2d2e05316f7672fcf5da47))
* added correct extensions use. ([f73cbc3](https://github.com/5pirit5eal/swim-gen/commit/f73cbc3f0ef5b870f307a3ee44ad98791c9b9fc7))
* added correct go init ([b82ff40](https://github.com/5pirit5eal/swim-gen/commit/b82ff4035606cacd4fec25fcf0a67e9cb5c3de8b))
* added correct pwd for backend db user ([1e71601](https://github.com/5pirit5eal/swim-gen/commit/1e71601e6335102ceef937fa4b1ee4076ace2a4e))
* added gopath to PATH to make swag work again ([487d4b8](https://github.com/5pirit5eal/swim-gen/commit/487d4b8d12fb4666aa59ad9d6068c54d6c16bc96))
* added manual workflow dispatch ([4e775d6](https://github.com/5pirit5eal/swim-gen/commit/4e775d6bd3b1e898b77407fae2e12cc37623a410))
* added manual workflow dispatch ([#81](https://github.com/5pirit5eal/swim-gen/issues/81)) ([6d3e400](https://github.com/5pirit5eal/swim-gen/commit/6d3e400ee63f8b25908524360c7144f3fecbfefb))
* added needs to supabase migration ([c8638c6](https://github.com/5pirit5eal/swim-gen/commit/c8638c6fdcf6a6f08ab7ecb0b6da50d5c1296491))
* added the rest of the needs ([c80aa9d](https://github.com/5pirit5eal/swim-gen/commit/c80aa9d5b7975079fd90458aef6263ad8db36bb0))
* aligned roles and extensions ([44aca28](https://github.com/5pirit5eal/swim-gen/commit/44aca28a6681367383c8aeda6d0b26897f8663ac))
* applied the update to dev as well ([425bba8](https://github.com/5pirit5eal/swim-gen/commit/425bba85c70470e985e6e2034d5b0777b5034421))
* applied the update to dev as well ([#79](https://github.com/5pirit5eal/swim-gen/issues/79)) ([7414bbc](https://github.com/5pirit5eal/swim-gen/commit/7414bbcece6850429ab6a4223385d929d0fb6bde))
* change the connection strings to IPv4 on dev ([86f073a](https://github.com/5pirit5eal/swim-gen/commit/86f073a34165a98ecc970d4056c6614f0a41bebe))
* fixed inconsitencies ([34e4b46](https://github.com/5pirit5eal/swim-gen/commit/34e4b46949061a6cb1dcb34243bf3537da490e0d))
* issues with table use and tofu config ([4dea3c0](https://github.com/5pirit5eal/swim-gen/commit/4dea3c0aa381054c910714035d43f033222709dc))
* moved the insertion of plan_id before reference ([9bb506e](https://github.com/5pirit5eal/swim-gen/commit/9bb506e0ca0ef1d0c90c479c9c55662b227d3346))
* removed special roles and all other headache ([70e4f00](https://github.com/5pirit5eal/swim-gen/commit/70e4f00ce09688947f4a82253532fd07db14a659))
* third try ([904b27b](https://github.com/5pirit5eal/swim-gen/commit/904b27be3e22750fefb0a124a76637112fa8e51d))
* try another fix option ([cd99607](https://github.com/5pirit5eal/swim-gen/commit/cd9960736b091a872e7e50ba1154807aad70e440))
* use longterm connection for tofu ([94ba54d](https://github.com/5pirit5eal/swim-gen/commit/94ba54df0476601d6d498788e7268ac069ad757d))

## [1.8.1](https://github.com/5pirit5eal/swim-gen/compare/v1.8.0...v1.8.1) (2025-09-29)

### Bug Fixes

* added reset of exported pdf after entering edit mode ([082c7c0](https://github.com/5pirit5eal/swim-gen/commit/082c7c088c64097eb68154c46a5a7c41b6aa25cf))
* added workaround for ios ([882a85c](https://github.com/5pirit5eal/swim-gen/commit/882a85cb5e280f370b4c171b6cacc032fa693458))
* added workaround for ios ([#72](https://github.com/5pirit5eal/swim-gen/issues/72)) ([1541d8b](https://github.com/5pirit5eal/swim-gen/commit/1541d8bc84c18e60bd3c81764942cb02b2e32a80))
* async call after new window ([c22053e](https://github.com/5pirit5eal/swim-gen/commit/c22053efbbf495b4bcaf562da72d598d6f4da1d2))
* separated export and window opening for ios ([77ab451](https://github.com/5pirit5eal/swim-gen/commit/77ab451d3beba127401e2ce9a6c608c5cc37206f))

## [1.8.0](https://github.com/5pirit5eal/swim-gen/compare/v1.7.0...v1.8.0) (2025-09-26)

### Features

* added pool length as setting parameter ([f0bc8d8](https://github.com/5pirit5eal/swim-gen/commit/f0bc8d8cbca8213e544058cc77956ccd2d4ad36e))
* added pool length as setting parameter ([#69](https://github.com/5pirit5eal/swim-gen/issues/69)) ([61df5c9](https://github.com/5pirit5eal/swim-gen/commit/61df5c9d94ca13e6cc3400295379939a6bfbfc3f))

### Bug Fixes

* fixed failing test ([8e6f08b](https://github.com/5pirit5eal/swim-gen/commit/8e6f08b2eb084cd5f5e80fb853eece4a0902edb4))
* fixed the form value to germa ([8b47de2](https://github.com/5pirit5eal/swim-gen/commit/8b47de29b310c0fded3c67cf1038b3c0e7853fe3))

## [1.7.0](https://github.com/5pirit5eal/swim-gen/compare/v1.6.1...v1.7.0) (2025-09-25)

### Features

* added language usage and translation to backend ([0909d90](https://github.com/5pirit5eal/swim-gen/commit/0909d90aa80b00b8fdb95a01f041766953acb7d8))
* added multi language support (default en) ([ea6422b](https://github.com/5pirit5eal/swim-gen/commit/ea6422b7e77b419c031f7edb8b43543786453eb7))

## [1.6.1](https://github.com/5pirit5eal/swim-gen/compare/v1.6.0...v1.6.1) (2025-09-24)

### Bug Fixes

* fixed comment-based dev deployment using github actions ([0c92cd5](https://github.com/5pirit5eal/swim-gen/commit/0c92cd5c2cf013bf35571eaa2cecb1c17d57c6c1))

## [1.6.0](https://github.com/5pirit5eal/swim-gen/compare/v1.5.0...v1.6.0) (2025-09-20)

### Features

* added comment to trace progress ([2c34e8c](https://github.com/5pirit5eal/swim-gen/commit/2c34e8ca592098f16258120784165dc4a7a316fe))

### Bug Fixes

* added the correct token permissions ([c54213e](https://github.com/5pirit5eal/swim-gen/commit/c54213e9ef831e07f89b12b74fa9a35a079032d9))
* refactor condition ([6b95f07](https://github.com/5pirit5eal/swim-gen/commit/6b95f07d5020333a737a04a6c852a0c008212dc6))
* removed unused success condition ([d5a7245](https://github.com/5pirit5eal/swim-gen/commit/d5a7245c578be6719642c2be5f08e4d2b7a30f6f))
* removed unused success condition ([#66](https://github.com/5pirit5eal/swim-gen/issues/66)) ([4b0b577](https://github.com/5pirit5eal/swim-gen/commit/4b0b577f0bc25c6e219912412e13e798e4142056))

## [1.5.0](https://github.com/5pirit5eal/swim-gen/compare/v1.4.0...v1.5.0) (2025-09-19)

### Features

* added comment via cicd to communicate to user ([74201a9](https://github.com/5pirit5eal/swim-gen/commit/74201a9a9ef152f855ff1218a08f8153b87581c8))
* change cicd to comment based dev deploy ([3ee7242](https://github.com/5pirit5eal/swim-gen/commit/3ee7242de0c87ea70c0e1d20bed81fedac5dcebd))
* change cicd to comment based dev deploy ([#63](https://github.com/5pirit5eal/swim-gen/issues/63)) ([1a85fe0](https://github.com/5pirit5eal/swim-gen/commit/1a85fe09623afe07cdca35affd6c5938ba496ee7))

## [1.4.0](https://github.com/5pirit5eal/swim-gen/compare/v1.3.1...v1.4.0) (2025-08-31)

### Features

* 47 add preview for mobile sharing and search engines ([#53](https://github.com/5pirit5eal/swim-gen/issues/53)) ([4d44dba](https://github.com/5pirit5eal/swim-gen/commit/4d44dbab3ad073d55816aeb586bf69ecb79b57f8))
* added open meta tags ([bf42fe6](https://github.com/5pirit5eal/swim-gen/commit/bf42fe681fd6836f1a02188d948056272226e51c))
* added preview for social media with open graph and twitter meta tags ([#54](https://github.com/5pirit5eal/swim-gen/issues/54)) ([7bc5d85](https://github.com/5pirit5eal/swim-gen/commit/7bc5d85e98e6457aae544a1465524ea27cc39018))
* added smaller image for whatsapp ([dff345f](https://github.com/5pirit5eal/swim-gen/commit/dff345f15f5f63f096f0317d7ae3ecdc14ba0338))

### Bug Fixes

* corrected vars in workflow ([86164df](https://github.com/5pirit5eal/swim-gen/commit/86164dfd72038613dec44b5413dab52dab830e43))
* reverted unwanted changes ([c0f4a63](https://github.com/5pirit5eal/swim-gen/commit/c0f4a63bbcd6efda4af3dc890c52900816b53b62))

## [1.3.1](https://github.com/5pirit5eal/swim-gen/compare/v1.3.0...v1.3.1) (2025-08-30)

### Bug Fixes

* moved the env secrets to build ([2688a8b](https://github.com/5pirit5eal/swim-gen/commit/2688a8bf2a2eda6e4c83ce33a3e97d6765251b28))
* moved the env secrets to build ([#49](https://github.com/5pirit5eal/swim-gen/issues/49)) ([a5caa13](https://github.com/5pirit5eal/swim-gen/commit/a5caa13421d43d4f4156717399ab4a16911213a3))

## [1.3.0](https://github.com/5pirit5eal/swim-gen/compare/v1.2.0...v1.3.0) (2025-08-30)

### Features

* added impressum config via env variables ([61697db](https://github.com/5pirit5eal/swim-gen/commit/61697db4a8c8fb6691be59828a7047b2adac81fb))
* configured max instances ([532e4b4](https://github.com/5pirit5eal/swim-gen/commit/532e4b49a1f2480e77ca8dad4de5ccd3d3115650))
* Fixes and improvements to configuration and workflows ([#48](https://github.com/5pirit5eal/swim-gen/issues/48)) ([215c2a6](https://github.com/5pirit5eal/swim-gen/commit/215c2a6f6191d9b4dfd4bf7007348d38e885886d))

### Bug Fixes

* removed unused version tag ([b8d97a5](https://github.com/5pirit5eal/swim-gen/commit/b8d97a57ba5d6a1b1d25dfc0427dfc408c0b0af9))

## [1.2.0](https://github.com/5pirit5eal/swim-gen/compare/v1.1.1...v1.2.0) (2025-08-30)

### Features

* added version tag as input option ([5116393](https://github.com/5pirit5eal/swim-gen/commit/5116393016dc6b060072c026ae4ce6b2f0646ed1))

### Bug Fixes

* fixed mobile view of frontend ([#45](https://github.com/5pirit5eal/swim-gen/issues/45)) ([a7c6a2c](https://github.com/5pirit5eal/swim-gen/commit/a7c6a2cbe9785400f9f97c411b64a0fe7230d060))
* fixed some layout issues on mobil ([331f1bd](https://github.com/5pirit5eal/swim-gen/commit/331f1bd30af933d8d22e76583d4e3c6f4c4c8648))
* removed broken css class ([21e18e9](https://github.com/5pirit5eal/swim-gen/commit/21e18e9f8c04b651ea4bbfb0b6e7dc2ac37c884e))

## [1.1.1](https://github.com/5pirit5eal/swim-gen/compare/v1.1.0...v1.1.1) (2025-08-29)

### Bug Fixes

* fixed manual deployment workflow ([88422c7](https://github.com/5pirit5eal/swim-gen/commit/88422c7505a7bab73ad55e5742c1a371a776442f))
* fixed manual deployment workflow ([#42](https://github.com/5pirit5eal/swim-gen/issues/42)) ([1ad0399](https://github.com/5pirit5eal/swim-gen/commit/1ad03999df333a654663abf4ec8465e033aa5695))

## [1.1.0](https://github.com/5pirit5eal/swim-gen/compare/v1.0.0...v1.1.0) (2025-08-29)

### Features

* 19 mobile optimization of frontend ([#40](https://github.com/5pirit5eal/swim-gen/issues/40)) ([0213953](https://github.com/5pirit5eal/swim-gen/commit/02139531d4bd048967f4a80a9734ec23adc6b344))
* added full support for mobile in v1 ([815c794](https://github.com/5pirit5eal/swim-gen/commit/815c79428514a077d78697f1d0a3d1d11fb26830))
* mobile optimization and some fixes ([#41](https://github.com/5pirit5eal/swim-gen/issues/41)) ([801975c](https://github.com/5pirit5eal/swim-gen/commit/801975cb2400dd9397ae28c365ea9fbce88f22f4))

### Bug Fixes

* fixed terms of service and privacy ([c7d9cc1](https://github.com/5pirit5eal/swim-gen/commit/c7d9cc19c181cb970b23822f871ad298ae62c2d5))

## 1.0.0 (2025-08-29)

### Features

* added full configuration for dev ([f70d1b3](https://github.com/5pirit5eal/swim-gen/commit/f70d1b39d78dfbeb8a8a0a05e119f64a5df3e85e))
* added pdf export and debugged choosing a plan ([#2](https://github.com/5pirit5eal/swim-gen/issues/2)) ([ff9152a](https://github.com/5pirit5eal/swim-gen/commit/ff9152abb54815817cd2ff3e7ec21c8c1dd996fd))
* added release config ([471220d](https://github.com/5pirit5eal/swim-gen/commit/471220d6916af1e488c202db11ef1d74a06bcf3a))
* added swagger docs ([#6](https://github.com/5pirit5eal/swim-gen/issues/6)) ([7010147](https://github.com/5pirit5eal/swim-gen/commit/7010147772e86cd5a19f25b730de523317aa5204))
* added tfvars rehydration to workflows ([5935065](https://github.com/5pirit5eal/swim-gen/commit/59350653829f42db2efe4f760745748b1b609c1b))
* added the full domain mapping ([dd09103](https://github.com/5pirit5eal/swim-gen/commit/dd09103dd9f3d7bc75a170a77a7e41bd0bdf43d4))
* added variable for github token ([2100776](https://github.com/5pirit5eal/swim-gen/commit/210077666139ed92f9c7a8c6eca4100190bcf59a))
* added working Dockerfile and better startup logging ([2aa2196](https://github.com/5pirit5eal/swim-gen/commit/2aa2196bbf5924e1d4a23df36898f43c13f23ed5))
* enabled the domain usage on prod ([73612b9](https://github.com/5pirit5eal/swim-gen/commit/73612b917d6ce25175ba6ef96018402ae2dc3f20))
* made secret creation dynamic ([8da73f7](https://github.com/5pirit5eal/swim-gen/commit/8da73f724533013a53fe01547f077af22a970295))
* major restructuring and very cool async scraping ([c15b3b3](https://github.com/5pirit5eal/swim-gen/commit/c15b3b310da4b9a906e7b70669ad4cd7421ce1b3))
* release v1 feature complete ([5656c1c](https://github.com/5pirit5eal/swim-gen/commit/5656c1c21515a21424b55aaaa14db89ee3c278d6)), closes [#23](https://github.com/5pirit5eal/swim-gen/issues/23)
* updated privacy policy to include exported plan saving ([9285079](https://github.com/5pirit5eal/swim-gen/commit/9285079f4ed7ba2414ec28ff324b4b9272306a00))

### Bug Fixes

* added clear write permissions ([dff9c20](https://github.com/5pirit5eal/swim-gen/commit/dff9c2016865de2cabb107f6cbb5c0c2e9226c8d))
* added clear write permissions ([7becd81](https://github.com/5pirit5eal/swim-gen/commit/7becd81286a469fd513c16dc31c22cba54bb118c))
* added clear write permissions ([06356b4](https://github.com/5pirit5eal/swim-gen/commit/06356b4a81001b068d26a7abb5a6d7b1403cbae1))
* added correct platform ([6c13466](https://github.com/5pirit5eal/swim-gen/commit/6c13466c739a36c041e391f37a8689588879f175))
* added domain mapping and some fixes ([#39](https://github.com/5pirit5eal/swim-gen/issues/39)) ([20725fb](https://github.com/5pirit5eal/swim-gen/commit/20725fbaccff7fce0c4cbf9ddc933679db22f74d))
* added if condition to ensure job execution ([a7e1a62](https://github.com/5pirit5eal/swim-gen/commit/a7e1a624a5849713478ef84217de8bd25918e6a6))
* added missing cloudsql iam ([b77d369](https://github.com/5pirit5eal/swim-gen/commit/b77d3698f19aa2ba7f09212468a5308e9de3c3d3))
* added missing dependencies ([0dfa9bf](https://github.com/5pirit5eal/swim-gen/commit/0dfa9bf458d5a9c856ae28c59175dcddaa6c8ef2))
* added missing dependency ([aa86896](https://github.com/5pirit5eal/swim-gen/commit/aa86896b7c2f42d38814ccde8782fa9480ef6b2e))
* added running all builds on manual trigger ([341117e](https://github.com/5pirit5eal/swim-gen/commit/341117ecd13fc226bf00ce8b453587be00357ed2))
* added running all builds on manual trigger ([ef4caea](https://github.com/5pirit5eal/swim-gen/commit/ef4caeaed60b26228122aa90559f67d447219661))
* added the correct env variable ([a93b1a4](https://github.com/5pirit5eal/swim-gen/commit/a93b1a42ab27396726ba5345bc3a7ec2d8a56fb0))
* correctly configured path to infra json ([2f79f80](https://github.com/5pirit5eal/swim-gen/commit/2f79f800930cefe79562415f4f7ec5cd88d0f9c0))
* fix build workflows ([28fc3c6](https://github.com/5pirit5eal/swim-gen/commit/28fc3c6899bc75f26b4e370caf94f4e3bae824c9))
* fix manual deploy ([e766763](https://github.com/5pirit5eal/swim-gen/commit/e76676354245f018bdaf36944267458f02cfc57f))
* fix tf apply command ([6a99e50](https://github.com/5pirit5eal/swim-gen/commit/6a99e5071a1bac8b5a1fa025ad31035ca197e701))
* fix tf outputs creation ([1dddecc](https://github.com/5pirit5eal/swim-gen/commit/1dddecce009ad15d341eb6d555ab6ea0c304d7b5))
* fix unused import ([d51de1e](https://github.com/5pirit5eal/swim-gen/commit/d51de1e3c135ec3bc16488475bd99f746cf340cb))
* fixed bad concurrency config ([91f48c6](https://github.com/5pirit5eal/swim-gen/commit/91f48c67a47ccb685cd1915828c9108949d11fc9))
* fixed build workflow ([83f4408](https://github.com/5pirit5eal/swim-gen/commit/83f44087dd35ea1ae152ab8b89de40aba91acf16))
* fixed circular import ([aae0db2](https://github.com/5pirit5eal/swim-gen/commit/aae0db2ab47f1fdc0022563aba9021ecdf4d60dc))
* fixed if condition for apply ([8b0c77e](https://github.com/5pirit5eal/swim-gen/commit/8b0c77eade157554b9b30ac5edfb31eeb7c9216a))
* fixed issues in workflows ([92b60bb](https://github.com/5pirit5eal/swim-gen/commit/92b60bb96507a747ff6991df7ecc7b1f64d434de))
* fixed issues with tf config ([#29](https://github.com/5pirit5eal/swim-gen/issues/29)) ([2b29b3c](https://github.com/5pirit5eal/swim-gen/commit/2b29b3c08d7b6d8e7802fd4d6000c4820df8efbf))
* fixed missing cwd in summary step ([cc43ae0](https://github.com/5pirit5eal/swim-gen/commit/cc43ae0251941670b8bd2954628a1c57d0cc0539))
* fixed release version ([cc157c0](https://github.com/5pirit5eal/swim-gen/commit/cc157c05c06ec3df658d04e7d7c68322ca47f294))
* fixed step ([5e7eb71](https://github.com/5pirit5eal/swim-gen/commit/5e7eb7186cdd1241448eb216e9df0b798cdafe2d))
* fixed tf outputs ([#38](https://github.com/5pirit5eal/swim-gen/issues/38)) ([211cc0f](https://github.com/5pirit5eal/swim-gen/commit/211cc0f77357edacfbe2605e2b1e6a8403fd5073)), closes [#23](https://github.com/5pirit5eal/swim-gen/issues/23)
* fixed the command again ([770ac01](https://github.com/5pirit5eal/swim-gen/commit/770ac0125442b56eb3e40bf5306d1917976d156e))
* github actions ([30e636f](https://github.com/5pirit5eal/swim-gen/commit/30e636f0627d1686c5eed8e22237e415b601d4a9))
* rehydrated in the correct directory ([3469aeb](https://github.com/5pirit5eal/swim-gen/commit/3469aeb99bb34f00b9238ac743a4638893d84c92))
* Workflows with refresh ([#34](https://github.com/5pirit5eal/swim-gen/issues/34)) ([6ad3de0](https://github.com/5pirit5eal/swim-gen/commit/6ad3de0869dba9f9ca40d6c743ee108f8673d7a2)), closes [#23](https://github.com/5pirit5eal/swim-gen/issues/23)
