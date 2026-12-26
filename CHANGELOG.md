# Changelog

## [0.11.0](https://github.com/nayanjaiswal1/lms/compare/v0.10.0...v0.11.0) (2026-12-26)


### Features

* **assessments:** results grouped by course, path or group ([#818](https://github.com/nayanjaiswal1/lms/issues/818)) ([eead745](https://github.com/nayanjaiswal1/lms/commit/eead7453cc74bc7870d4ea71a891e40473d75610))
* **courses:** predict-the-output practice in the Revision tab ([#792](https://github.com/nayanjaiswal1/lms/issues/792)) ([64caab3](https://github.com/nayanjaiswal1/lms/commit/64caab387f1eb6241b9f8ccef3482bc1129b4b9f))
* **db:** drop the pre-merge topic tables and notes columns (paths-notebook merge phase 5) ([#791](https://github.com/nayanjaiswal1/lms/issues/791)) ([41daaa7](https://github.com/nayanjaiswal1/lms/commit/41daaa78a087f82762b34b87e9a90937fc20ea4b))
* **learning:** VS Code-style notebook shell, one search, editor tabs ([#790](https://github.com/nayanjaiswal1/lms/issues/790)) ([2754b89](https://github.com/nayanjaiswal1/lms/commit/2754b8989401cfd20cf8f0c1d6fac7220bf9bc67))
* merge paths and notebook into one topic model ([#789](https://github.com/nayanjaiswal1/lms/issues/789)) ([fafe94f](https://github.com/nayanjaiswal1/lms/commit/fafe94f912ccd6660140a180d950961fab478498))
* open feature tickets in one branch ([#820](https://github.com/nayanjaiswal1/lms/issues/820)) ([07e2cb7](https://github.com/nayanjaiswal1/lms/commit/07e2cb74a4fdf6483712b1d2fef131abfa8842b1))
* **ops:** refuse unencrypted database and cache connections on the live site ([#835](https://github.com/nayanjaiswal1/lms/issues/835)) ([a0e4b65](https://github.com/nayanjaiswal1/lms/commit/a0e4b65953c500a6d7fe2102ad3a7f9b2b82ffe6))
* **ops:** serve uploaded files from RustFS on the live site ([#833](https://github.com/nayanjaiswal1/lms/issues/833)) ([e9a4eee](https://github.com/nayanjaiswal1/lms/commit/e9a4eee0c055019109ac22642759074bc73842e8))
* **ops:** staging copy, encrypted data stores, organization data lock, faster lab starts ([#831](https://github.com/nayanjaiswal1/lms/issues/831)) ([76d2023](https://github.com/nayanjaiswal1/lms/commit/76d2023c35f4c2a04e70172a83f0eef9f02eb34c))
* private teacher mode, subscriptions, lab sharing, videos, meeting links and Hindi ([#827](https://github.com/nayanjaiswal1/lms/issues/827)) ([a07a2c4](https://github.com/nayanjaiswal1/lms/commit/a07a2c479be7d1396b6a2f66526bf39437581e6f))
* **rbac:** switch to acting as one of your roles (role_switch flag) ([#783](https://github.com/nayanjaiswal1/lms/issues/783)) ([f6adca1](https://github.com/nayanjaiswal1/lms/commit/f6adca16ae6259fed0f6d2bf5a2afee344e1a06a))
* reports, visualizer panels, monitoring and hand deploy ([#821](https://github.com/nayanjaiswal1/lms/issues/821)) ([d05a102](https://github.com/nayanjaiswal1/lms/commit/d05a10266f740f94602d7461be043ba9ddf36de7))


### Bug Fixes

* **backup:** compress the database dump inside the pod ([#828](https://github.com/nayanjaiswal1/lms/issues/828)) ([fe0eb5e](https://github.com/nayanjaiswal1/lms/commit/fe0eb5edb4a35893e69c6e841c018af199185222))
* **ci:** prune images with the built-in token ([#826](https://github.com/nayanjaiswal1/lms/issues/826)) ([e52e441](https://github.com/nayanjaiswal1/lms/commit/e52e44153e788a94dfe336e8e6b9455b112dce90))
* **deploy:** treat the Meet and Zoom keys as optional ([#829](https://github.com/nayanjaiswal1/lms/issues/829)) ([7d1e240](https://github.com/nayanjaiswal1/lms/commit/7d1e240b2aacd3fef5c123ae36553329b456cdb2))
* **frontend:** restore [@modal](https://github.com/modal) routes moved by mistake in [#782](https://github.com/nayanjaiswal1/lms/issues/782) ([#784](https://github.com/nayanjaiswal1/lms/issues/784)) ([f46e1cd](https://github.com/nayanjaiswal1/lms/commit/f46e1cd857d73823b84e18a971e7419dbf2551e6))
* **frontend:** scope the [@modal](https://github.com/modal) slot to learning so auth and public pages resolve ([#788](https://github.com/nayanjaiswal1/lms/issues/788)) ([b8f8cdb](https://github.com/nayanjaiswal1/lms/commit/b8f8cdbfcc4d600926142d4427b9b1afd6ab962e))
* **ops:** keep lab image builds and the staging check from crowding the live site ([#836](https://github.com/nayanjaiswal1/lms/issues/836)) ([febec13](https://github.com/nayanjaiswal1/lms/commit/febec13962a2d676761a6eba8d8d09ddb8ff56d6))
* **qa-794:** close the remaining retest findings and raise the code runner's time limit ([#837](https://github.com/nayanjaiswal1/lms/issues/837)) ([0fe5c53](https://github.com/nayanjaiswal1/lms/commit/0fe5c532228993a52c30835eb30e6db5fc1db022))
* **qa-794:** QA retest findings, all areas ([#813](https://github.com/nayanjaiswal1/lms/issues/813)) ([0aa9384](https://github.com/nayanjaiswal1/lms/commit/0aa9384a5b3f506decf6ca551020bb5f0013f909))
* **qa-816:** every finding from the QA pass ([#817](https://github.com/nayanjaiswal1/lms/issues/817)) ([9c7e6d7](https://github.com/nayanjaiswal1/lms/commit/9c7e6d73a98a10c4714677d973bf9b934eed8eff))
* **qa-840:** close the QA findings across courses, sessions, roles, reports and the UI ([#842](https://github.com/nayanjaiswal1/lms/issues/842)) ([364eeb8](https://github.com/nayanjaiswal1/lms/commit/364eeb88a6a80eef0f621d6490a6fc82cb2eedc1))
* **question-bank:** group published quiz questions under their course ([#839](https://github.com/nayanjaiswal1/lms/issues/839)) ([3c10437](https://github.com/nayanjaiswal1/lms/commit/3c1043761e64b62a831dd1f084adfeec6730b302))
* **ui:** one type scale, heading set and palette across the app ([#830](https://github.com/nayanjaiswal1/lms/issues/830)) ([085da49](https://github.com/nayanjaiswal1/lms/commit/085da49aef7d3e795558336bbd7d9258f804a2d6))
* **ui:** use kit 0.5.2 and show the worker name on phones ([#832](https://github.com/nayanjaiswal1/lms/issues/832)) ([ee6f55c](https://github.com/nayanjaiswal1/lms/commit/ee6f55c685624aa67c1ab8e25659b819e95c65f7))

## [0.10.0](https://github.com/nayanjaiswal1/lms/compare/v0.9.0...v0.10.0) (2026-12-18)


### Features

* **analytics:** CSV export of per-course analytics ([#779](https://github.com/nayanjaiswal1/lms/issues/779)) ([145d3d7](https://github.com/nayanjaiswal1/lms/commit/145d3d726314a44fa5e2c58cfe814027d1bbf62a))
* **analytics:** per-course revenue with refunds and net ([#777](https://github.com/nayanjaiswal1/lms/issues/777)) ([973ca57](https://github.com/nayanjaiswal1/lms/commit/973ca57cb999ad2aa081201bba48b65169e7f1c9))
* **courses:** course wishlist ([#775](https://github.com/nayanjaiswal1/lms/issues/775)) ([91ff831](https://github.com/nayanjaiswal1/lms/commit/91ff8311b4cfd653299ceadf44f1bfcd2d1bf143))
* **courses:** wishlist page ([#776](https://github.com/nayanjaiswal1/lms/issues/776)) ([3401244](https://github.com/nayanjaiswal1/lms/commit/3401244d1a73aeb5255bfe59b56093efeeb86921))
* **labs:** per-learner lab score CSV export ([#780](https://github.com/nayanjaiswal1/lms/issues/780)) ([b30d9e2](https://github.com/nayanjaiswal1/lms/commit/b30d9e224ce155640d8de15217783a7f771b38de))
* **learning:** notebook import hygiene, VS Code-style explorer and [#765](https://github.com/nayanjaiswal1/lms/issues/765) UI fixes ([#764](https://github.com/nayanjaiswal1/lms/issues/764)) ([976d93d](https://github.com/nayanjaiswal1/lms/commit/976d93d2080587de4ad6260d926d33b68211b71e))
* **platform:** daily active users on the overview ([#778](https://github.com/nayanjaiswal1/lms/issues/778)) ([b618fe4](https://github.com/nayanjaiswal1/lms/commit/b618fe493feb92d8153156b7653f5ee1fd9b4e49))
* **rewards:** week/month period filter on leaderboards ([#773](https://github.com/nayanjaiswal1/lms/issues/773)) ([d113f27](https://github.com/nayanjaiswal1/lms/commit/d113f27900aa715956f5f3def4e331e1485841fc))
* **ui:** keyboard shortcut help dialog ([#774](https://github.com/nayanjaiswal1/lms/issues/774)) ([dd469ab](https://github.com/nayanjaiswal1/lms/commit/dd469ab638305e09f708e5c1cce3faf63d0d59ce))


### Bug Fixes

* **learning:** protect review schedules from over-delete and double writes ([#769](https://github.com/nayanjaiswal1/lms/issues/769)) ([5d1bef9](https://github.com/nayanjaiswal1/lms/commit/5d1bef9ee912dc178b09e62714d8680d83c545d3))
* **sessions:** limit each free credit pack to one claim per user ([#772](https://github.com/nayanjaiswal1/lms/issues/772)) ([7ff9390](https://github.com/nayanjaiswal1/lms/commit/7ff9390116a2221eeee4c48c60cff53278d8447e))

## [0.9.0](https://github.com/nayanjaiswal1/lms/compare/v0.8.0...v0.9.0) (2026-12-16)


### Features

* **learning:** focused revision page, questions in By day, leaner MCP saves ([#761](https://github.com/nayanjaiswal1/lms/issues/761)) ([63f377e](https://github.com/nayanjaiswal1/lms/commit/63f377e51b946d71ac70a064df72c9ca406923a4))


### Bug Fixes

* **courses:** logged-out visitor opening a non-public lesson link gets a sign-in prompt, not a 404 ([#735](https://github.com/nayanjaiswal1/lms/issues/735)) ([0fcf208](https://github.com/nayanjaiswal1/lms/commit/0fcf208bf19471bd2c96aefac7c67bd7c797adaf))
* **deploy:** bind local registry to 127.0.0.1 ([#757](https://github.com/nayanjaiswal1/lms/issues/757)) ([b3dab07](https://github.com/nayanjaiswal1/lms/commit/b3dab07c2b88ea2e16431e1afd2fbdd3028bc677))

## [0.8.0](https://github.com/nayanjaiswal1/lms/compare/v0.7.2...v0.8.0) (2026-12-15)


### Features

* **k8s:** HPA, PodDisruptionBudget and default-deny NetworkPolicy (opt-in) ([#755](https://github.com/nayanjaiswal1/lms/issues/755)) ([7bee418](https://github.com/nayanjaiswal1/lms/commit/7bee4188035745c4e524a900d0209479f5cdbb64))
* **monitoring:** alert rules with runbook links and Alertmanager routing ([#754](https://github.com/nayanjaiswal1/lms/issues/754)) ([3327366](https://github.com/nayanjaiswal1/lms/commit/33273660337064adeb9516c88e972df213f0d78e))


### Bug Fixes

* billing CTA/copy on /billing, search autofill over modal ([#751](https://github.com/nayanjaiswal1/lms/issues/751)) ([dbcaf1b](https://github.com/nayanjaiswal1/lms/commit/dbcaf1bd759c4c97a6ac3ca90f9b52b54102f318))
* **ci:** release workflow dispatches the deploy build with --repo (no checkout in that job) ([#747](https://github.com/nayanjaiswal1/lms/issues/747)) ([0a004d6](https://github.com/nayanjaiswal1/lms/commit/0a004d63e29548b9bb56b485e05e68e5fadf9112))
* **deploy:** accept a complete pg_dump when kubectl exec resets its stream afterwards ([#753](https://github.com/nayanjaiswal1/lms/issues/753)) ([bab185b](https://github.com/nayanjaiswal1/lms/commit/bab185b848445f2eb488e0eea01475bf94007705))

## [0.7.2](https://github.com/nayanjaiswal1/lms/compare/v0.7.1...v0.7.2) (2026-12-15)


### Bug Fixes

* **deploy:** smoke test reads the cluster with sudo kubectl, so a healthy rollout is not rolled back ([#748](https://github.com/nayanjaiswal1/lms/issues/748)) ([352bf3c](https://github.com/nayanjaiswal1/lms/commit/352bf3c6e8d4f0ad3de153709c4d753a2f1f25cf))

## [0.7.1](https://github.com/nayanjaiswal1/lms/compare/v0.7.0...v0.7.1) (2026-12-15)


### Bug Fixes

* **ci:** image preflight must not put the ghcr token on a command line ([#745](https://github.com/nayanjaiswal1/lms/issues/745)) ([06613c6](https://github.com/nayanjaiswal1/lms/commit/06613c6ef2eff549006082b859057ccbe25d01c3))

## [0.7.0](https://github.com/nayanjaiswal1/lms/compare/v0.6.0...v0.7.0) (2026-12-15)


### Features

* move course content, lab blocks, lab images and graders to a private repo ([#742](https://github.com/nayanjaiswal1/lms/issues/742)) ([32a0aa4](https://github.com/nayanjaiswal1/lms/commit/32a0aa45cd8a33c70812a005263b85cab4f9fc05))


### Bug Fixes

* **ci:** image preflight pulls ghcr images with the cluster's ghcr-pull secret ([#741](https://github.com/nayanjaiswal1/lms/issues/741)) ([e2efa34](https://github.com/nayanjaiswal1/lms/commit/e2efa34ef631c13c75b157ca4371683e2045432a))

## [0.6.0](https://github.com/nayanjaiswal1/lms/compare/v0.5.0...v0.6.0) (2026-12-15)


### Features

* **content:** add Database Scaling (Postgres) section to engineering-playbook ([#548](https://github.com/nayanjaiswal1/lms/issues/548)) ([3b528ae](https://github.com/nayanjaiswal1/lms/commit/3b528aeb068dfaca284cdec7039c08acc9f2d427))
* **content:** AI Security course (LLM apps) with hands-on labs ([#542](https://github.com/nayanjaiswal1/lms/issues/542)) ([6b61567](https://github.com/nayanjaiswal1/lms/commit/6b6156768345238859467ee01aeddf2c906ee14a))
* **content:** Blue Team course (SOC, detection, IR) with hands-on labs ([#545](https://github.com/nayanjaiswal1/lms/issues/545)) ([304c9ed](https://github.com/nayanjaiswal1/lms/commit/304c9ed18ea31e8bcf9e401199ea028aa86c4612))
* **content:** merge study notes into interview-prep-45 as new-material lessons ([#549](https://github.com/nayanjaiswal1/lms/issues/549)) ([6e4b417](https://github.com/nayanjaiswal1/lms/commit/6e4b417e49406dca8b39e71faaf91aa0ff66682c))
* **content:** networking-hands-on course ([#541](https://github.com/nayanjaiswal1/lms/issues/541)) ([ea573c7](https://github.com/nayanjaiswal1/lms/commit/ea573c782e3ac68450c9d993460879e72fe34346))
* **content:** white-hat-hacking course ([#546](https://github.com/nayanjaiswal1/lms/issues/546)) ([548a72c](https://github.com/nayanjaiswal1/lms/commit/548a72c8742844c93e31face55d76f4c7d983c3f))
* **features:** Interview hub is off by default ([#724](https://github.com/nayanjaiswal1/lms/issues/724)) ([e18147a](https://github.com/nayanjaiswal1/lms/commit/e18147acea94fe6acce5cf2b67584e3f75443a3d))
* **labs:** add lab-netsec image for networking and security courses ([#539](https://github.com/nayanjaiswal1/lms/issues/539)) ([916e21d](https://github.com/nayanjaiswal1/lms/commit/916e21d04d4ad30d692c592cfd637c8fac2b86a6))
* **learning:** Days and Timeline share one feed; Timeline behind a flag; nav cleanups ([#717](https://github.com/nayanjaiswal1/lms/issues/717)) ([836b579](https://github.com/nayanjaiswal1/lms/commit/836b579247eece9ed6513c046d94918df93fff8f))
* **learning:** keep the notebook tidy as the AI writes, and filter the list from the sidebar ([#537](https://github.com/nayanjaiswal1/lms/issues/537)) ([61a066e](https://github.com/nayanjaiswal1/lms/commit/61a066ecb446ad0b5e239ee98ead8ec2e45849ff))
* **learning:** learner profile and path resume over the AI connector ([#538](https://github.com/nayanjaiswal1/lms/issues/538)) ([55e8bc4](https://github.com/nayanjaiswal1/lms/commit/55e8bc45f0b27730963919f6785d865babdfdda2))
* **learning:** merge journal, diary UI and paths into the notebook ([#557](https://github.com/nayanjaiswal1/lms/issues/557)) ([7ee847b](https://github.com/nayanjaiswal1/lms/commit/7ee847b4d0f824c6cc1586ac3ecd0e2c7885650c))
* **learning:** questions and JD prep merged into My learning ([#529](https://github.com/nayanjaiswal1/lms/issues/529)) ([a2044c4](https://github.com/nayanjaiswal1/lms/commit/a2044c4ea36cbb64265eea34a93580cace6b920c))
* **learning:** read and reorganise the whole notebook over the AI connector ([#536](https://github.com/nayanjaiswal1/lms/issues/536)) ([f0bc8fb](https://github.com/nayanjaiswal1/lms/commit/f0bc8fba059439dfce4eda25757d57c4bd4817d5))
* **mcpconnect:** resource indicator, token revocation, strict PKCE ([#712](https://github.com/nayanjaiswal1/lms/issues/712)) ([f0a3ade](https://github.com/nayanjaiswal1/lms/commit/f0a3ade3b57cae8f16c51d10db29dcc7172e60c8))


### Bug Fixes

* **ci:** bind kit deploy key on the laptop agent and add stage skip flags ([#531](https://github.com/nayanjaiswal1/lms/issues/531)) ([ce532b2](https://github.com/nayanjaiswal1/lms/commit/ce532b2f490faec1a178fa02e5660a0836829781))
* **ci:** drop stale tsbuildinfo before the frontend type-check ([#533](https://github.com/nayanjaiswal1/lms/issues/533)) ([2b383aa](https://github.com/nayanjaiswal1/lms/commit/2b383aa07d54dd3557594b8505ffb1d3945a12c4))
* **ci:** give ssh a passwd entry in the frontend check container ([#532](https://github.com/nayanjaiswal1/lms/issues/532)) ([d1411ef](https://github.com/nayanjaiswal1/lms/commit/d1411efc948cfd58b92a71eaf2b65fa959d240f6))
* **coursegen:** retry a failed lab recipe once before failing verification ([#550](https://github.com/nayanjaiswal1/lms/issues/550)) ([01905c2](https://github.com/nayanjaiswal1/lms/commit/01905c2299555085afbb4218434bdf798bb6be3b))
* **courses:** lesson page crashes on minReadSecondsFor ([#716](https://github.com/nayanjaiswal1/lms/issues/716)) ([fd670a5](https://github.com/nayanjaiswal1/lms/commit/fd670a50d270cdd02f148c68a65cf59af87e56a0))
* **deps:** bump Go/x/net for govulncheck and allow lab-netsec in the dev org ([#547](https://github.com/nayanjaiswal1/lms/issues/547)) ([9426750](https://github.com/nayanjaiswal1/lms/commit/9426750fed7e0ca070da32d37f4ba516a3ba96a1))
* **jobs:** stamp a new job's run_at with the database clock ([#705](https://github.com/nayanjaiswal1/lms/issues/705)) ([c2e1be6](https://github.com/nayanjaiswal1/lms/commit/c2e1be6c6fcfdbd1329cb5baffe56dd909da06a0))
* **knowledge:** reject path-like topic names such as frontend/react-hooks-rules ([#715](https://github.com/nayanjaiswal1/lms/issues/715)) ([e13b9c9](https://github.com/nayanjaiswal1/lms/commit/e13b9c9ade6dc8a36c600ec02251a77fd4a7b374))
* **learning:** AI can see and move note-only topics; notes timeline moves into the notebook ([#713](https://github.com/nayanjaiswal1/lms/issues/713)) ([eaa34c2](https://github.com/nayanjaiswal1/lms/commit/eaa34c22e8a88c74c46d95cfe4f4aa5e7f33ca3c))
* **learning:** file mistakes under their subject instead of as new subjects ([#534](https://github.com/nayanjaiswal1/lms/issues/534)) ([e159a37](https://github.com/nayanjaiswal1/lms/commit/e159a373ac20acf623388471e56545d28c888191))
* **ops:** prune every Go cache on the k3s box and stale /tmp go-build dirs ([#526](https://github.com/nayanjaiswal1/lms/issues/526)) ([8f2f886](https://github.com/nayanjaiswal1/lms/commit/8f2f8861d8e8359506b42e944991282ec94bdf94))
* **org:** keep the device and refresh cookies when creating an org ([#707](https://github.com/nayanjaiswal1/lms/issues/707)) ([48ec6fc](https://github.com/nayanjaiswal1/lms/commit/48ec6fcbff7ac6d6c136b0d75d63d6bdb7f02c7d))
* QA pass issues from 12 and 13 Dec ([#703](https://github.com/nayanjaiswal1/lms/issues/703)) ([4b93465](https://github.com/nayanjaiswal1/lms/commit/4b9346561ee8c19fbf15221f7e9ce51fb4bf7c67))
* QA retest findings, 403 page, Terms wording, loading skeletons, code index ([#725](https://github.com/nayanjaiswal1/lms/issues/725)) ([adf695d](https://github.com/nayanjaiswal1/lms/commit/adf695dedde1eea35870f50224ba21b2174f7fcb))
* ticket sweep - cross-org platform labs, atomic reset tokens, lab session races, pod deadline ([#558](https://github.com/nayanjaiswal1/lms/issues/558)) ([dfd5c0a](https://github.com/nayanjaiswal1/lms/commit/dfd5c0acaaac93a692c60f717c92db1479ebda1a))
* validate pricing CTA links, check role in platform job actions, quiz fixes ([#706](https://github.com/nayanjaiswal1/lms/issues/706)) ([c02c295](https://github.com/nayanjaiswal1/lms/commit/c02c29563812f7e05f704dbb1c935b3e73eea35c))

## [0.5.0](https://github.com/nayanjaiswal1/lms/compare/v0.4.0...v0.5.0) (2026-12-04)


### ⚠ BREAKING CHANGES

* **mcp:** grouped operations can no longer be called by their old names; the system_design:manage and wiki:write scopes are ignored in authorization requests.

### Features

* **auth:** plan-based sign-in session limit with per-user override ([#453](https://github.com/nayanjaiswal1/lms/issues/453)) ([a8e0d22](https://github.com/nayanjaiswal1/lms/commit/a8e0d224b9bea3bf656bdbd4d4f33bcb68182f90))
* **certificates:** revocation + revoked status on verify page ([#327](https://github.com/nayanjaiswal1/lms/issues/327), first slice) ([#399](https://github.com/nayanjaiswal1/lms/issues/399)) ([3b40929](https://github.com/nayanjaiswal1/lms/commit/3b40929cbd6ea4419e4c39ea1b1b531ee4f3880f))
* **checkpoints:** late-submission policy and grade guardrails ([#401](https://github.com/nayanjaiswal1/lms/issues/401)) ([36a27fd](https://github.com/nayanjaiswal1/lms/commit/36a27fd1c31e834f5b25533ad49264411cea894b))
* **content:** add tuple and dict key traps note ([#456](https://github.com/nayanjaiswal1/lms/issues/456)) ([0a68792](https://github.com/nayanjaiswal1/lms/commit/0a687924d609ac498d47f0bb3f1970220dd24d9f))
* **content:** per-tenant approval gate, mf lint, security fixes and verify hardening ([#413](https://github.com/nayanjaiswal1/lms/issues/413)) ([1653658](https://github.com/nayanjaiswal1/lms/commit/1653658cce438a2bdac797ba06e7c061f3b7b1dd))
* **content:** verified immutable content bundles, release pipeline and bundle-only publishing ([#410](https://github.com/nayanjaiswal1/lms/issues/410)) ([32501d4](https://github.com/nayanjaiswal1/lms/commit/32501d4217390f2b07c9a2e71eaaa37c8a0f8b24))
* **courses:** catalog tag, price-range and duration filters; popularity and price sorts ([#400](https://github.com/nayanjaiswal1/lms/issues/400)) ([e1f5d30](https://github.com/nayanjaiswal1/lms/commit/e1f5d3031ea22bc459b66dab09e4f76d890ad45e))
* **courses:** LeetCode-style practice page for coding lessons ([#445](https://github.com/nayanjaiswal1/lms/issues/445)) ([bb5635c](https://github.com/nayanjaiswal1/lms/commit/bb5635cd06eb5bd0ec218bd6ea06c57efd54927f))
* **errors:** client error reporting + X-Request-Id ([#295](https://github.com/nayanjaiswal1/lms/issues/295)) ([#503](https://github.com/nayanjaiswal1/lms/issues/503)) ([a34cb7b](https://github.com/nayanjaiswal1/lms/commit/a34cb7bdc6dd6d6c1f96e660f08896939cd8cc43))
* feature groups to preview features with chosen members ([#449](https://github.com/nayanjaiswal1/lms/issues/449)) ([073dae5](https://github.com/nayanjaiswal1/lms/commit/073dae518e6d946bade64ee5a402e4ccdd4a3ebf))
* **frontend:** calmer full-page loader with an orbiting ring ([#446](https://github.com/nayanjaiswal1/lms/issues/446)) ([2dc30ee](https://github.com/nayanjaiswal1/lms/commit/2dc30ee9d6657c7658c77d65ba698d6ce8670792))
* **infra:** host disk hardening, local registry mirror, disk alerts ([#417](https://github.com/nayanjaiswal1/lms/issues/417)) ([bd9bc62](https://github.com/nayanjaiswal1/lms/commit/bd9bc621f742951b3e193e1460246ac67fbecbc6))
* **knowledge:** concept links and link_concept tool ([#443](https://github.com/nayanjaiswal1/lms/issues/443)) ([4dfb5c8](https://github.com/nayanjaiswal1/lms/commit/4dfb5c81ce81e68beac817c25aafff8c3df7a8eb))
* **knowledge:** no-repeat adaptive learning memory ([#422](https://github.com/nayanjaiswal1/lms/issues/422)) ([fcd2899](https://github.com/nayanjaiswal1/lms/commit/fcd2899d08eaf0f5ac15f791e67b2544e228b37d))
* **labproxy:** redact secrets from terminal history ([#333](https://github.com/nayanjaiswal1/lms/issues/333)) ([#398](https://github.com/nayanjaiswal1/lms/issues/398)) ([224d972](https://github.com/nayanjaiswal1/lms/commit/224d972e978b5252025ca096a422d1e7c2bbb218))
* **learning:** weak spots page grouping mistakes by kind ([#394](https://github.com/nayanjaiswal1/lms/issues/394)) ([1981814](https://github.com/nayanjaiswal1/lms/commit/1981814ebf16b5d3af3c97659e613573850b32a8))
* **mcp:** apply tool saves a study session in one call ([#442](https://github.com/nayanjaiswal1/lms/issues/442)) ([91c43b9](https://github.com/nayanjaiswal1/lms/commit/91c43b91ed85ef36dd42a68e52adf471d8eff0ad))
* **notebook:** concept notebook, merge-on-write sections, duplicate-path guard, interview timeline ([#423](https://github.com/nayanjaiswal1/lms/issues/423)) ([e894d04](https://github.com/nayanjaiswal1/lms/commit/e894d040b92a60fa39648fe7774765e8e6d28a4e))
* **ops:** backup monitoring, restore drills, erasure replay, DR runbook ([#290](https://github.com/nayanjaiswal1/lms/issues/290)) ([#405](https://github.com/nayanjaiswal1/lms/issues/405)) ([06a98b6](https://github.com/nayanjaiswal1/lms/commit/06a98b66c3be3a2ee4718b697bf1ed65341ac9ef))
* **org:** assign courses and paths to groups or people with due dates ([#515](https://github.com/nayanjaiswal1/lms/issues/515)) ([6f630f0](https://github.com/nayanjaiswal1/lms/commit/6f630f0d41120757fa7f1e12e622c10e10f5064a))
* **org:** course-file storage quota, usage view and 80% upgrade banner ([#512](https://github.com/nayanjaiswal1/lms/issues/512)) ([f8eb06b](https://github.com/nayanjaiswal1/lms/commit/f8eb06bff597022de7213b4027caa22eafa64bce))
* **org:** learner progress reports with CSV export and course funnel ([#513](https://github.com/nayanjaiswal1/lms/issues/513)) ([7d7ba6e](https://github.com/nayanjaiswal1/lms/commit/7d7ba6eca3155439ce2f47045c0d3a6eeb6b4df6))
* **org:** org data export and history retention ([#517](https://github.com/nayanjaiswal1/lms/issues/517)) ([1646cfa](https://github.com/nayanjaiswal1/lms/commit/1646cfa160f08e13a6b3b992f9d8850d9b85e2da))
* **org:** SCIM 2.0 provisioning for enterprise orgs ([#518](https://github.com/nayanjaiswal1/lms/issues/518)) ([1faae41](https://github.com/nayanjaiswal1/lms/commit/1faae41fdee01fe702511cc69c7c4297a4ce7dcc))
* **org:** security policies — required MFA, session limits, IP allowlist ([#516](https://github.com/nayanjaiswal1/lms/issues/516)) ([626e932](https://github.com/nayanjaiswal1/lms/commit/626e93285df6519df021f010586f7bb257a06183))
* **platform:** AI usage and cost tracking with per-org monthly budgets ([#511](https://github.com/nayanjaiswal1/lms/issues/511)) ([e1d3a7a](https://github.com/nayanjaiswal1/lms/commit/e1d3a7a33af7c976831b571135485fa22f5f1dfd))
* **platform:** audit every staff mutation + owner audit-log viewer ([#501](https://github.com/nayanjaiswal1/lms/issues/501)) ([daaca92](https://github.com/nayanjaiswal1/lms/commit/daaca928e210c9015a2f495c29b939e3b74fdc03))
* **platform:** email delivery log, bounce suppression and resend ([#510](https://github.com/nayanjaiswal1/lms/issues/510)) ([e3d6849](https://github.com/nayanjaiswal1/lms/commit/e3d6849a5ba5bf8ecbaa0a926d6422c3c83812f0))
* **platform:** overview page, grouped sidebar, platform labs under /platform ([#502](https://github.com/nayanjaiswal1/lms/issues/502)) ([48f26d0](https://github.com/nayanjaiswal1/lms/commit/48f26d02b165f972b5945851022c6264383ef4b1))
* **platform:** payments console (purchases, webhooks, refunds, revenue) ([#509](https://github.com/nayanjaiswal1/lms/issues/509)) ([4db82fb](https://github.com/nayanjaiswal1/lms/commit/4db82fbaabc9cf2bf1968f349f1e40b785fe39be))
* **recap:** weekly recap page and week-over-week change in the email ([#402](https://github.com/nayanjaiswal1/lms/issues/402)) ([e858097](https://github.com/nayanjaiswal1/lms/commit/e858097c4707148a418a0d5880d8386378be7044))
* **skillgap:** skill-gap report with recommended resources ([#403](https://github.com/nayanjaiswal1/lms/issues/403)) ([3a51264](https://github.com/nayanjaiswal1/lms/commit/3a51264baffa0e2c1f0264ba963654915a495877))
* **ui:** animated brand loader (generic) ([#397](https://github.com/nayanjaiswal1/lms/issues/397)) ([8ebb53c](https://github.com/nayanjaiswal1/lms/commit/8ebb53c69adc5496d9ce766c2deb338ad02ad15c))
* **ui:** ink-blue accent, quiet code chips and dark code blocks ([#484](https://github.com/nayanjaiswal1/lms/issues/484)) ([5739db6](https://github.com/nayanjaiswal1/lms/commit/5739db6670ab0216ccf14ebfb900d5f0422ee1a7))


### Bug Fixes

* **activity:** render annotation and unknown activity kinds instead of crashing ([#525](https://github.com/nayanjaiswal1/lms/issues/525)) ([d32df9e](https://github.com/nayanjaiswal1/lms/commit/d32df9ea7ec134036dd920191d02a1997d3a3cdf))
* **assessments:** hide candidate session tokens and stop losing answers ([#461](https://github.com/nayanjaiswal1/lms/issues/461)) ([2443023](https://github.com/nayanjaiswal1/lms/commit/2443023d9b53abb047b271477d73ee33b0265976))
* **assessments:** hide public test scores when show_results is off ([#477](https://github.com/nayanjaiswal1/lms/issues/477)) ([4656ff5](https://github.com/nayanjaiswal1/lms/commit/4656ff5ba607944d536477aa446d80e761e3159f))
* **assessments:** make the public hiring test work and page its candidates ([#473](https://github.com/nayanjaiswal1/lms/issues/473)) ([44b7be6](https://github.com/nayanjaiswal1/lms/commit/44b7be6a6a0c5075cf57bc5391d733438684be57))
* **auth:** email a 6-digit verification code alongside the link ([#481](https://github.com/nayanjaiswal1/lms/issues/481)) ([8ce7f2e](https://github.com/nayanjaiswal1/lms/commit/8ce7f2e8203d1931ecaee9ee043fca7b37631263))
* **auth:** make session revocation race-free and immediate ([#454](https://github.com/nayanjaiswal1/lms/issues/454)) ([bc7f0ec](https://github.com/nayanjaiswal1/lms/commit/bc7f0eca9fa7f6e231db5221689665fb57fb92e0))
* **auth:** one CAPTCHA switch, so the widget and the token check cannot disagree ([#480](https://github.com/nayanjaiswal1/lms/issues/480)) ([dab2043](https://github.com/nayanjaiswal1/lms/commit/dab204383f03eb52b0f1ed9e0cbdba6bdfbfcf39))
* **captures:** cap the pdftotext output kept in memory ([#433](https://github.com/nayanjaiswal1/lms/issues/433) SEC-16) ([#478](https://github.com/nayanjaiswal1/lms/issues/478)) ([3d1bb2e](https://github.com/nayanjaiswal1/lms/commit/3d1bb2e8037c45cd74979ad5efec286b0c3ced6b))
* **ci:** clear a corrupt bun cache before the frontend check ([#411](https://github.com/nayanjaiswal1/lms/issues/411)) ([c308231](https://github.com/nayanjaiswal1/lms/commit/c3082314763627f93696cee1122348622b08a268))
* **ci:** pruners keep lab images, verify caches and the Go toolchain ([#451](https://github.com/nayanjaiswal1/lms/issues/451)) ([60b0fb8](https://github.com/nayanjaiswal1/lms/commit/60b0fb8826bcdd3363df9db6d39ad88f950353f2))
* **ci:** re-import app images the kubelet removed before deploying ([#471](https://github.com/nayanjaiswal1/lms/issues/471)) ([8e5430a](https://github.com/nayanjaiswal1/lms/commit/8e5430ae6b519945af0a58503766f24653fb9ebc))
* **ci:** run bundle verify on the k3s host, where sysbox is installed ([#419](https://github.com/nayanjaiswal1/lms/issues/419)) ([651e3a3](https://github.com/nayanjaiswal1/lms/commit/651e3a39fc5d5ce49c47414cdf1826677e952aeb))
* **ci:** stop a stuck lab smoke-test pod from hanging the deploy ([#470](https://github.com/nayanjaiswal1/lms/issues/470)) ([aa2df47](https://github.com/nayanjaiswal1/lms/commit/aa2df478dfdaacc4d540f14d5d3e5c04d3b0e046))
* **ci:** stop stale lab passes and unverified images from shipping ([#450](https://github.com/nayanjaiswal1/lms/issues/450) phase 0) ([#452](https://github.com/nayanjaiswal1/lms/issues/452)) ([f68fec5](https://github.com/nayanjaiswal1/lms/commit/f68fec5576962f866ce92845d3e58a396fcff172))
* **courses:** practice page layouts, run verdicts and lint cleanup ([#447](https://github.com/nayanjaiswal1/lms/issues/447)) ([0a286c4](https://github.com/nayanjaiswal1/lms/commit/0a286c4c2865495891b488b8439767a1c596c038))
* **dates:** cut streaks, reviews and journal days in the user's timezone ([#463](https://github.com/nayanjaiswal1/lms/issues/463)) ([e05790c](https://github.com/nayanjaiswal1/lms/commit/e05790c7cab171f323fb9b05b5ff9e9c1b355b9e))
* **db:** add a statement timeout and let the URL size the pool ([#468](https://github.com/nayanjaiswal1/lms/issues/468)) ([e351ad9](https://github.com/nayanjaiswal1/lms/commit/e351ad97874ee8308d2f450938d62b1797183bd2))
* **db:** keep a bundle course's authored title when applying durations ([#420](https://github.com/nayanjaiswal1/lms/issues/420)) ([03b9aa3](https://github.com/nayanjaiswal1/lms/commit/03b9aa3e9ba2bdb4761f5c268519eca665628b90))
* **deploy:** serve minio and piston from the local registry, disk guard, sandbox volume cleanup ([#416](https://github.com/nayanjaiswal1/lms/issues/416)) ([8183aa5](https://github.com/nayanjaiswal1/lms/commit/8183aa5a49235a4f97a9ff8382ed057303fd78a6))
* dev seed role grants, /api/health route, frontend gateway timeout ([#440](https://github.com/nayanjaiswal1/lms/issues/440)) ([df3babe](https://github.com/nayanjaiswal1/lms/commit/df3babeecafc674eeea008ac8d984e54225c354c))
* **frontend:** retry the image build once when a Google font download times out ([#418](https://github.com/nayanjaiswal1/lms/issues/418)) ([4982e65](https://github.com/nayanjaiswal1/lms/commit/4982e65816c3f0f4ab1417673926ad76b7500139))
* **habits:** restore failed deletes and undo only the failed check-off ([#469](https://github.com/nayanjaiswal1/lms/issues/469)) ([37a471e](https://github.com/nayanjaiswal1/lms/commit/37a471e43aee01885f19dbf0aad05d609f84952e))
* **jobs:** stop background jobs dying on throttled AI, rollouts and stale cron rows ([#474](https://github.com/nayanjaiswal1/lms/issues/474)) ([cb03760](https://github.com/nayanjaiswal1/lms/commit/cb037603cbe5b4f1eb5ec60ba036a3574358da2d))
* **jobs:** stop duplicate cron runs, stuck jobs and unbounded queue growth ([#462](https://github.com/nayanjaiswal1/lms/issues/462)) ([f1fd716](https://github.com/nayanjaiswal1/lms/commit/f1fd716a1331254a643e14609df78504cf1c65e3))
* **labs:** close a lab's terminal in every tab once its session ends ([#483](https://github.com/nayanjaiswal1/lms/issues/483)) ([320346a](https://github.com/nayanjaiswal1/lms/commit/320346a7b3ab78649a2253400313106e8a3081f9))
* **mcp:** make undo work; drop whiteboard and wiki-write tools (27 -&gt; 25) ([#458](https://github.com/nayanjaiswal1/lms/issues/458)) ([810efd0](https://github.com/nayanjaiswal1/lms/commit/810efd0a415ac79a9fd4744414d7e149050176f0))
* **ops:** add a readiness probe and bound migration lock waits ([#466](https://github.com/nayanjaiswal1/lms/issues/466)) ([0a6c8ab](https://github.com/nayanjaiswal1/lms/commit/0a6c8ab16e62378c4f3e5bab954a13401f8e20bf))
* **orgs:** make the SAML SSO setting honest ([#490](https://github.com/nayanjaiswal1/lms/issues/490)) ([#505](https://github.com/nayanjaiswal1/lms/issues/505)) ([8cdcb88](https://github.com/nayanjaiswal1/lms/commit/8cdcb886dc8f8e187a463407388c262372004e74))
* **payments:** enroll buyers whose retry succeeds after a failed attempt ([#460](https://github.com/nayanjaiswal1/lms/issues/460)) ([f7e4eba](https://github.com/nayanjaiswal1/lms/commit/f7e4ebac1f562224d2325e00db66fdab79600ff5))
* **platform:** features admin — search, preview badge, tier-aware defaults, audit ([#485](https://github.com/nayanjaiswal1/lms/issues/485)) ([0cc6018](https://github.com/nayanjaiswal1/lms/commit/0cc601815250ef23f365a22f868224f1e80bc78c))
* **security:** meter MCP AI calls, fence lab egress and disk, erase avatars ([#464](https://github.com/nayanjaiswal1/lms/issues/464)) ([4b90da1](https://github.com/nayanjaiswal1/lms/commit/4b90da197fb694199192cc7166bd8ab65c788072))
* **test:** stop flaky testredis connection-refused failures ([#406](https://github.com/nayanjaiswal1/lms/issues/406)) ([0b4e5a8](https://github.com/nayanjaiswal1/lms/commit/0b4e5a8898ee5e92fa718f79ceeb8046003c40aa))
* tidy page search, group study pages under My learning, drop lesson revision badge ([#448](https://github.com/nayanjaiswal1/lms/issues/448)) ([ceead2b](https://github.com/nayanjaiswal1/lms/commit/ceead2bc2a61f9b7c5b59b7bceb97499bd3c2173))
* **web:** coupons in rupees, keep app shell on errors, don't show outages as 404 ([#465](https://github.com/nayanjaiswal1/lms/issues/465)) ([e7a8303](https://github.com/nayanjaiswal1/lms/commit/e7a830356620173326f3771451366de92cd5008f))
* **web:** mark the app error boundary as a client component and build in CI ([#472](https://github.com/nayanjaiswal1/lms/issues/472)) ([9c79bd7](https://github.com/nayanjaiswal1/lms/commit/9c79bd76945500cf1cadef4d21443fed2263dec8))
* **web:** page the assessment, question bank and user lists ([#467](https://github.com/nayanjaiswal1/lms/issues/467)) ([8b9766f](https://github.com/nayanjaiswal1/lms/commit/8b9766ffce01a3d5507c2635c6bdb314ab5aca38))
* **web:** probe a cheap /healthz route instead of the rendered home page ([#378](https://github.com/nayanjaiswal1/lms/issues/378)) ([#479](https://github.com/nayanjaiswal1/lms/issues/479)) ([e1e75cb](https://github.com/nayanjaiswal1/lms/commit/e1e75cbddec9607f21335e46d3f08b3142730166))

## [0.4.0](https://github.com/nayanjaiswal1/lms/compare/v0.3.0...v0.4.0) (2026-11-19)


### Features

* **frontend:** infinite scroll for cursor lists ([#392](https://github.com/nayanjaiswal1/lms/issues/392)) ([bcfdfe0](https://github.com/nayanjaiswal1/lms/commit/bcfdfe0e7e987885fd6fbf24cc80c75d3450aa70))


### Bug Fixes

* **assessment:** read question content from question_versions ([#388](https://github.com/nayanjaiswal1/lms/issues/388)) ([eefc204](https://github.com/nayanjaiswal1/lms/commit/eefc204fd411ee3eaf86f820ab8145f3da822645))
* **mcpconnect:** cast activity log cursor id to bigint ([#393](https://github.com/nayanjaiswal1/lms/issues/393)) ([2471ecc](https://github.com/nayanjaiswal1/lms/commit/2471ecc0b2262a063c7d8455945abc6cda50c512))

## [0.3.0](https://github.com/nayanjaiswal1/lms/compare/v0.2.0...v0.3.0) (2026-11-14)


### Features

* **algo-visualizer:** single-viewport dashboard, custom code, Python classes and type hints ([#245](https://github.com/nayanjaiswal1/lms/issues/245)) ([e08139b](https://github.com/nayanjaiswal1/lms/commit/e08139b33a8cdd6039e98f602847e3e1e5f4fe21))
* **auth:** multi-account switcher (add, switch, remove) ([#206](https://github.com/nayanjaiswal1/lms/issues/206)) ([f57f0b3](https://github.com/nayanjaiswal1/lms/commit/f57f0b303a9b235960559cd711221bfcf18da339))
* capture device time zone and ask for recap emails after first enrollment ([#170](https://github.com/nayanjaiswal1/lms/issues/170)) ([a6643db](https://github.com/nayanjaiswal1/lms/commit/a6643db27eddcb94c7e705f3b4beb0803e4cb115))
* **ci:** restore the lab image and verify cache from private GHCR when the host was wiped ([#241](https://github.com/nayanjaiswal1/lms/issues/241)) ([b753063](https://github.com/nayanjaiswal1/lms/commit/b753063d31ddeccdbc40b3161404d7e54c8b95c0))
* **content:** fold backend notes into interview-prep-45 and advanced-python-interview ([#372](https://github.com/nayanjaiswal1/lms/issues/372)) ([b97bf50](https://github.com/nayanjaiswal1/lms/commit/b97bf501e1f7d2b4037e78de789d32864fb39a89))
* **courses:** author-written revision content with images, tables and PDFs ([#231](https://github.com/nayanjaiswal1/lms/issues/231)) ([fce9d0e](https://github.com/nayanjaiswal1/lms/commit/fce9d0e0d7d8c0c6d60a259b7a9f1ff3c2175565))
* **labs:** Django missing-index perf lab ([#361](https://github.com/nayanjaiswal1/lms/issues/361)) ([dca59d8](https://github.com/nayanjaiswal1/lms/commit/dca59d8f68123156380ba08839b0501b99f50d5b))
* **mcp:** batch progress updates, look-alike and duplicate detection ([#367](https://github.com/nayanjaiswal1/lms/issues/367)) ([7f9616e](https://github.com/nayanjaiswal1/lms/commit/7f9616e5d117541890500f7c1ff0560b86dbace5))
* **mcp:** bulk path item tools replace the single-item ones ([#243](https://github.com/nayanjaiswal1/lms/issues/243)) ([365d635](https://github.com/nayanjaiswal1/lms/commit/365d6352dfb440af9a854243103993ec9061a701))
* **mcp:** one update_problem_progress tool, batch log_mistake ([#362](https://github.com/nayanjaiswal1/lms/issues/362)) ([d5f5a40](https://github.com/nayanjaiswal1/lms/commit/d5f5a4035485c0a17ad9bd65be206e58823debae))
* **paths,digest:** progress-gated path day with pauses; digest recall/done-today ([#359](https://github.com/nayanjaiswal1/lms/issues/359)) ([cd70329](https://github.com/nayanjaiswal1/lms/commit/cd70329850d09a9a656b58de1568ee4a29243bb4))
* **paths:** day-by-day learning plans with study buddy, daily emails and AI tools ([#225](https://github.com/nayanjaiswal1/lms/issues/225)) ([9b21287](https://github.com/nayanjaiswal1/lms/commit/9b21287cff98bc40db36f3c59d4d51deac004435))
* **paths:** filter problems by the date they were solved ([#357](https://github.com/nayanjaiswal1/lms/issues/357)) ([888171b](https://github.com/nayanjaiswal1/lms/commit/888171b48c19f54e41648b746726305eaa3c0224))
* **paths:** highlight and scroll to the item you left from ([#208](https://github.com/nayanjaiswal1/lms/issues/208)) ([a2eb95d](https://github.com/nayanjaiswal1/lms/commit/a2eb95d904dc6d5c42e3b8974bd2e34c96e20b27))
* **paths:** inline notes, notes/insights views, 3-state checkbox, revision schedule redesign ([#322](https://github.com/nayanjaiswal1/lms/issues/322)) ([8bdb8d6](https://github.com/nayanjaiswal1/lms/commit/8bdb8d6cb5aaf971f358cbebc2dc7ba1d4415de0))
* **paths:** make the solved-date custom range explicit ([#358](https://github.com/nayanjaiswal1/lms/issues/358)) ([e70047f](https://github.com/nayanjaiswal1/lms/commit/e70047f8a0d61f1e3bec8c3baaab1e50b58ef847))
* **paths:** progress import/export and last-opened path (WIP) ([#178](https://github.com/nayanjaiswal1/lms/issues/178)) ([c24ca7e](https://github.com/nayanjaiswal1/lms/commit/c24ca7e69651f8a35ee2be321220cecc5a2dea7c))
* **paths:** saved mistakes in notes view, finder jump highlight, Clear filter fixes ([#369](https://github.com/nayanjaiswal1/lms/issues/369)) ([ef42ac5](https://github.com/nayanjaiswal1/lms/commit/ef42ac5fd115c7f3cc7b3c336c198207012a5b44))
* **paths:** scroll to first unsolved item on open ([#376](https://github.com/nayanjaiswal1/lms/issues/376)) ([e54fb97](https://github.com/nayanjaiswal1/lms/commit/e54fb97494969d9dd1a1cc7f9a1ea4757d664faf))
* **paths:** user-authored paths, AI roadmap hardening, reminders ([#214](https://github.com/nayanjaiswal1/lms/issues/214)) ([6f5b769](https://github.com/nayanjaiswal1/lms/commit/6f5b769cc727d0863fbf5d7254b01ce1a65ac463))
* **platform:** change a student's pricing tier ([#193](https://github.com/nayanjaiswal1/lms/issues/193)) ([4b3d667](https://github.com/nayanjaiswal1/lms/commit/4b3d6677cb7ed328d18ed2ccb01dd047de0fc271))
* **review:** MCQ mode + stored review answers ([#375](https://github.com/nayanjaiswal1/lms/issues/375)) ([dd38901](https://github.com/nayanjaiswal1/lms/commit/dd38901fd4494b4a0ae9f6844bd55b8d7f1b01fe))
* **settings:** one-line AI setup prompt and onboarding pill for the MCP connector ([#179](https://github.com/nayanjaiswal1/lms/issues/179)) ([4d5c01c](https://github.com/nayanjaiswal1/lms/commit/4d5c01c4f68752de137dce551c6d6d7e7eebd324))
* top-bar search, Teaching hub, group Manage dialog with roles, null-list fix ([#207](https://github.com/nayanjaiswal1/lms/issues/207)) ([f110147](https://github.com/nayanjaiswal1/lms/commit/f1101477bce885b54c7aee33bd9a86f927ab7fa9))
* **ui:** dashboard course/path links, searchable lesson language picker ([#368](https://github.com/nayanjaiswal1/lms/issues/368)) ([c8a2725](https://github.com/nayanjaiswal1/lms/commit/c8a2725c39271bf8eb3b390219f82e93d0d504f3))
* **ui:** infinite scroll for cursor-paginated lists ([#204](https://github.com/nayanjaiswal1/lms/issues/204)) ([4aba129](https://github.com/nayanjaiswal1/lms/commit/4aba12939ba4b08e4c271dab06c13912e78afde3))


### Bug Fixes

* **accounts:** one loading state when switching accounts ([#347](https://github.com/nayanjaiswal1/lms/issues/347)) ([ceada77](https://github.com/nayanjaiswal1/lms/commit/ceada77bcd230688bf09024f43a0206ae03c5d93))
* **auth:** cap unauthenticated auth bodies and bound credential field lengths ([#254](https://github.com/nayanjaiswal1/lms/issues/254)) ([aae76fd](https://github.com/nayanjaiswal1/lms/commit/aae76fd7ee831bdfe9919b53cd3e82647598e686))
* **auth:** Google sign-in 'Session token missing' and stale login error ([#205](https://github.com/nayanjaiswal1/lms/issues/205)) ([aec6c6e](https://github.com/nayanjaiswal1/lms/commit/aec6c6e1ab4abd02b6d11354c148aa770117cc85))
* **auth:** harden sessions, revocation, config and headers ([#175](https://github.com/nayanjaiswal1/lms/issues/175)) ([aa712f7](https://github.com/nayanjaiswal1/lms/commit/aa712f7b3b10f63ffec8323fe8407497033bf893))
* **ci:** fall back to the k3s host when the BUILD_AGENT node is offline or has no Docker ([#239](https://github.com/nayanjaiswal1/lms/issues/239)) ([3076b9c](https://github.com/nayanjaiswal1/lms/commit/3076b9c8a577225bad674ea0a075c1e9bcc91bb1))
* **ci:** fetch openvscode-server through the GitHub API asset URL ([#319](https://github.com/nayanjaiswal1/lms/issues/319)) ([4e8822f](https://github.com/nayanjaiswal1/lms/commit/4e8822f6dda4d05828e81227e0c72a2ae3293e4d))
* **ci:** ghcr login failure no longer fails Lab artifacts ([#363](https://github.com/nayanjaiswal1/lms/issues/363)) ([a541c75](https://github.com/nayanjaiswal1/lms/commit/a541c75c9745b1523cfb82b516038a700729d40f))
* **ci:** retry a failing lab recipe once before failing Lab artifacts ([#235](https://github.com/nayanjaiswal1/lms/issues/235)) ([88484e1](https://github.com/nayanjaiswal1/lms/commit/88484e12d42e8deccefe027340dadb87e134a783))
* **ci:** retry every remaining lab-image download ([#320](https://github.com/nayanjaiswal1/lms/issues/320)) ([017fff4](https://github.com/nayanjaiswal1/lms/commit/017fff472032a0658a8317db64f8183c71949839))
* **ci:** retry GitHub release downloads in lab-docker images ([#317](https://github.com/nayanjaiswal1/lms/issues/317)) ([cd875b0](https://github.com/nayanjaiswal1/lms/commit/cd875b07cd2779f21a010d938d1223a067258f75))
* **ci:** retry the GHCR lab state push once so a transient unknown blob never skips the cache ([#244](https://github.com/nayanjaiswal1/lms/issues/244)) ([4f887a7](https://github.com/nayanjaiswal1/lms/commit/4f887a7f0c9b5b9f7502a0174f4c7c0881632be3))
* **ci:** retry the pre-deploy pg_dump when the kubectl exec stream is reset ([#365](https://github.com/nayanjaiswal1/lms/issues/365)) ([c60246d](https://github.com/nayanjaiswal1/lms/commit/c60246d22aba66cb08a4193281d72bf89521971e))
* **ci:** run lab artifacts and backend tests on the laptop agent ([#352](https://github.com/nayanjaiswal1/lms/issues/352)) ([301c3b9](https://github.com/nayanjaiswal1/lms/commit/301c3b9d6e9fe8cfcea289090259e9c047be3ed9))
* **ci:** run Lab artifacts on built-in against the shared verify cache so unchanged labs never re-verify ([#240](https://github.com/nayanjaiswal1/lms/issues/240)) ([5b6b22f](https://github.com/nayanjaiswal1/lms/commit/5b6b22f4fa942ec0ebe3afb2883ef459fd74f7a9))
* **ci:** serialise ensure-go installs; treat a toolchain without compile as missing ([#364](https://github.com/nayanjaiswal1/lms/issues/364)) ([7347fb1](https://github.com/nayanjaiswal1/lms/commit/7347fb13a451aff0d7628a94000ec1ae9314e589))
* **ci:** take hadolint from Docker Hub instead of GitHub releases ([#318](https://github.com/nayanjaiswal1/lms/issues/318)) ([601da1f](https://github.com/nayanjaiswal1/lms/commit/601da1fb1d851e85597fabd5f63ee07aba546b93))
* cursor-paginate unbounded lists and stop signed-in redirects ([#200](https://github.com/nayanjaiswal1/lms/issues/200)) ([60d733f](https://github.com/nayanjaiswal1/lms/commit/60d733fb4118e8d0f9fa8bb05f1253f9ffabcb6c))
* **dashboard:** courses-only learner view uses full width ([#377](https://github.com/nayanjaiswal1/lms/issues/377)) ([f0a65ab](https://github.com/nayanjaiswal1/lms/commit/f0a65ab837c3d5b6da6340c4a4501c897c219377))
* **deploy:** back up the database before migrating on remote k3s deploys ([#192](https://github.com/nayanjaiswal1/lms/issues/192)) ([2f7ad94](https://github.com/nayanjaiswal1/lms/commit/2f7ad94c95242005d2687aefc024767145b94be0))
* **deploy:** default optional EMBED_API_KEY to empty ([#371](https://github.com/nayanjaiswal1/lms/issues/371)) ([e7b0945](https://github.com/nayanjaiswal1/lms/commit/e7b09450e168cea11e3dd50ea61cc1278e2d87a8))
* **email:** render digest markup as styled HTML ([#351](https://github.com/nayanjaiswal1/lms/issues/351)) ([263a28a](https://github.com/nayanjaiswal1/lms/commit/263a28ad48e1b292d3f4597915f4f819c54b8e68))
* **k8s:** default SMTP_HOST to Brevo ([#189](https://github.com/nayanjaiswal1/lms/issues/189)) ([b244ee7](https://github.com/nayanjaiswal1/lms/commit/b244ee7d4d300e48adb142c67b1e5b58c701c8cc))
* **lab-debug:** pin kombu so Celery 5.4 works with redis-py 5.2.1 and drop the useless verify retry ([#236](https://github.com/nayanjaiswal1/lms/issues/236)) ([a892208](https://github.com/nayanjaiswal1/lms/commit/a8922087bc08c41daa7dacd4f198d5eaaf088cc6))
* **labs:** build lab images on ubuntu 26.04; fix opsalert test ([#278](https://github.com/nayanjaiswal1/lms/issues/278)) ([0c70d1e](https://github.com/nayanjaiswal1/lms/commit/0c70d1e3c853278af0bcacdac80efdb5449b7954))
* **labs:** bump dj.shop block to 1.0.1 so seed and lab import pass ([#356](https://github.com/nayanjaiswal1/lms/issues/356)) ([4b67e5f](https://github.com/nayanjaiswal1/lms/commit/4b67e5f67397bf5e0493dcb56c37d067493597d3))
* **labs:** bump drifted fa/re/fs lab blocks to 1.0.1 so seed passes ([#366](https://github.com/nayanjaiswal1/lms/issues/366)) ([d90073e](https://github.com/nayanjaiswal1/lms/commit/d90073e3f185876080871647b6b1f500ca1b79ce))
* **labs:** bump redis for kombu 5.7, add local lab verify script ([#321](https://github.com/nayanjaiswal1/lms/issues/321)) ([f96addc](https://github.com/nayanjaiswal1/lms/commit/f96addcaee51b24776b21eba4f502831f39b18d1))
* **labs:** harden labproxy terminal websocket lifecycle ([#355](https://github.com/nayanjaiswal1/lms/issues/355)) ([af89af0](https://github.com/nayanjaiswal1/lms/commit/af89af00db62ee03eec538ec3213226f9a9556b6))
* **labs:** make lab verify pass on python 3.14 ([#315](https://github.com/nayanjaiswal1/lms/issues/315)) ([def90da](https://github.com/nayanjaiswal1/lms/commit/def90dadeff97fa5d13274a4025869bb28595fb3))
* **labs:** session-leak block closes the session on non-HTTP errors ([#353](https://github.com/nayanjaiswal1/lms/issues/353)) ([0cf69c1](https://github.com/nayanjaiswal1/lms/commit/0cf69c1e7e9ffddd80749b9c0a596f20a8553e2b))
* **landing:** 'Go home' on error pages forgets the failed last-visited page ([#184](https://github.com/nayanjaiswal1/lms/issues/184)) ([6fb0d6e](https://github.com/nayanjaiswal1/lms/commit/6fb0d6e3135c0c8abc09a8ec63a1250e73e0ec91))
* **landing:** forget a 404 page so 'last visited' never lands on it ([#183](https://github.com/nayanjaiswal1/lms/issues/183)) ([52140a7](https://github.com/nayanjaiswal1/lms/commit/52140a797122dc00d536042d1f25dc69ab3c05cc))
* **landing:** no landing flash for signed-in visitors ([#230](https://github.com/nayanjaiswal1/lms/issues/230)) ([e849ba6](https://github.com/nayanjaiswal1/lms/commit/e849ba648e9f2109b17422ce3e4b490559185c34))
* **landing:** stop signed-in landing/last-visited redirect loop ([#238](https://github.com/nayanjaiswal1/lms/issues/238)) ([59b2338](https://github.com/nayanjaiswal1/lms/commit/59b23385b4ecd38f076b24574042780705032755))
* **mcp:** keep the Claude connection when a refresh response is lost or refreshes race ([#242](https://github.com/nayanjaiswal1/lms/issues/242)) ([b7b8650](https://github.com/nayanjaiswal1/lms/commit/b7b8650c3f869c39229f439691557898889ed93d))
* **mcp:** serve agent-setup.md as text/plain so ChatGPT can read it ([#212](https://github.com/nayanjaiswal1/lms/issues/212)) ([efc2895](https://github.com/nayanjaiswal1/lms/commit/efc2895d272f816b98d70f6c130f57c413b6545c))
* **mcp:** survive deploys, keep logs, bulk disconnect ([#381](https://github.com/nayanjaiswal1/lms/issues/381)) ([1a8f98d](https://github.com/nayanjaiswal1/lms/commit/1a8f98dd4c49b1ab1c0d0044eeff47d931b6587e))
* **mistakes:** persist sub_topic, skip non-uuid audit target_id ([#382](https://github.com/nayanjaiswal1/lms/issues/382)) ([1220470](https://github.com/nayanjaiswal1/lms/commit/12204704e4ba47eeebbc5499d81a6986215e324f))
* **nav:** back never leaves the platform ([#176](https://github.com/nayanjaiswal1/lms/issues/176)) ([dacc82e](https://github.com/nayanjaiswal1/lms/commit/dacc82ea24cd1d688cdb48cb3c677d6200aebb5d))
* **piston:** install package node, stop polling GitHub once runtimes exist ([#232](https://github.com/nayanjaiswal1/lms/issues/232)) ([cc9c77e](https://github.com/nayanjaiswal1/lms/commit/cc9c77e1486b03aa972b82ce7a16a118486bdfe2))
* **security:** XSS/CSP hardening (JSON-LD, sanitizer, API CSP, CORS) ([#385](https://github.com/nayanjaiswal1/lms/issues/385)) ([b856c6b](https://github.com/nayanjaiswal1/lms/commit/b856c6bb7523c43582d57c5169c530ed04600f85))
* **ui:** error retry, one mobile menu, captures search, public course catalog, AI failure write ([#167](https://github.com/nayanjaiswal1/lms/issues/167)) ([fea8a51](https://github.com/nayanjaiswal1/lms/commit/fea8a5157691801470bce6c7c702851bdddfef45))
* **ui:** loading skeletons mirror real page layouts ([#370](https://github.com/nayanjaiswal1/lms/issues/370)) ([ac30f64](https://github.com/nayanjaiswal1/lms/commit/ac30f64896ad1cacffa7817c241d324043e258f5))
* **ui:** Segmented passes no onClick closure unless onChange is set ([#234](https://github.com/nayanjaiswal1/lms/issues/234)) ([fbc6570](https://github.com/nayanjaiswal1/lms/commit/fbc6570d4d50371b85be14fa89571e3bf7b520ee))


### Performance Improvements

* address Lighthouse findings (bf-cache, unused JS, hydration, a11y) ([#209](https://github.com/nayanjaiswal1/lms/issues/209)) ([b8dc0fb](https://github.com/nayanjaiswal1/lms/commit/b8dc0fbaf6d2fcd84313a6b10cac1abef00d1d0f))
* **mcp:** slim save-session flow ([#386](https://github.com/nayanjaiswal1/lms/issues/386)) ([5333762](https://github.com/nayanjaiswal1/lms/commit/5333762c85bcb75a8b43987e3d7f2697ca5f63d5))

## [0.2.0](https://github.com/nayanjaiswal1/lms/compare/v0.1.0...v0.2.0) (2026-10-31)


### Features

* **release:** release-please versioning, build-stamped deploys and pre-upgrade migrations ([#153](https://github.com/nayanjaiswal1/lms/issues/153)) ([048379b](https://github.com/nayanjaiswal1/lms/commit/048379bfb4eb9c1541b73bb9212d41c037744512))


### Bug Fixes

* **deploy:** fresh next build cache mount to drop a poisoned font cache ([85f3525](https://github.com/nayanjaiswal1/lms/commit/85f352557a14a6aa314d6f8e9e6f65aec688e38c))
* **deploy:** repair frontend Dockerfile ENV line and add CAPTCHA_DISABLED for the invite-only box ([3ec58a9](https://github.com/nayanjaiswal1/lms/commit/3ec58a9db9d7098ef3f447c2f040479955ff9a87))
* **release:** fetch tags only for release commits, with the checkout credential ([920f0aa](https://github.com/nayanjaiswal1/lms/commit/920f0aaf30d0537dd55ff61753bbe08c4f0489ba))
* **release:** fetch tags only for release commits, with the checkout credential ([#163](https://github.com/nayanjaiswal1/lms/issues/163)) ([f854b17](https://github.com/nayanjaiswal1/lms/commit/f854b171d7bc03c61f223c4194ab9681e947385f))
* **release:** serve the build version at /api/version so the gateway routes it ([#161](https://github.com/nayanjaiswal1/lms/issues/161)) ([be15b9d](https://github.com/nayanjaiswal1/lms/commit/be15b9d1c79404db74135048d6ca2f335915ef91))
