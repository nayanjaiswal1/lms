# sadhaklab.in end-to-end tests

Black-box Playwright tests for [sadhaklab.in](https://sadhaklab.in), written from the QA pass of 13 Dec 2026 ([docs/qa/FLOWS.md](../docs/qa/FLOWS.md)). They drive the site the way a person does and never look at the source.

## Setup

```sh
npm ci
npx playwright install chromium
cp .env.example .env      # then fill in the accounts you have
npm run check             # type check, lint, list the tests
```

Credentials only ever come from environment variables or the untracked `.env` file. Each role needs its own `E2E_<ROLE>_EMAIL` and `E2E_<ROLE>_PASSWORD`; a role with no credentials is skipped, not failed.

| Variable | Used for |
| --- | --- |
| `BASE_URL` | Site under test. Defaults to `https://sadhaklab.in`; point it at staging when you can. |
| `E2E_LEARNER_*`, `E2E_STAFF_*`, `E2E_OWNER_*`, `E2E_ADMIN_*`, `E2E_INSTRUCTOR_*`, `E2E_MENTOR_*` | One account per role. `E2E_STAFF_TOTP_SECRET` signs the staff account through 2FA. |
| `E2E_ALLOW_WRITES=1` | Also runs tests tagged `@writes` (they enrol, answer checks, save notes, edit the profile). Off by default. |
| `E2E_SCRATCH_COURSE` | The course the enrol test may unenrol from and enrol in again. Defaults to `docker`. |
| `MCP_URL`, `MCP_TOKEN` | MindForge MCP server. Read-only tests. |
| `BM_MCP_URL`, `BM_MCP_TOKEN` | Basic Memory MCP server. |

## Running

```sh
npm run auth                          # sign every role in once, in a visible browser
npm test                              # everything that does not write
npm run test:smoke                    # the @smoke tests: is the site up?
npx playwright test --project=learner # one role
npx playwright test --grep @issue-572 # the tests for one lms issue
npm run test:writes                   # include @writes (any OS); use a test account
npm run report                        # open the last HTML report
```

**Sign-in and Turnstile.** The `setup` project signs each role in and saves the session to `.auth/<host>/<role>.json` (gitignored; one folder per site, so a localhost session never reaches production). A session younger than 12 hours is reused, so the sign-in page is hit rarely. With the real Turnstile key, run `npm run auth` and pass the check by hand; the sign-in waits up to 90 seconds for you.

**Production.** Without `E2E_ALLOW_WRITES` the suite only reads. With it, tests change the signed-in account's data; anything they create is marked `QA-TEST`. Run write tests against staging or a dedicated QA account, never a real learner.

## Tags

- `@smoke`: a few fast checks that the main pages work.
- `@writes`: changes data. Skipped unless `E2E_ALLOW_WRITES=1`.
- `@slow`: waits on labs or answers many checks.
- `@issue-N`: guards issue N in nayanjaiswal1/lms. The HTML report links each test to its issue.
- `@production`: checks production-only config (such as the real Turnstile key). The PR stack job skips it.

## Known bugs as expected failures

`src/issues.ts` lists the QA issues still open when the suite was written (560, 561, 562, 563, 564, 581, 593, 594, 642, 661). A test linked to one of them asserts the **correct** behaviour and is marked as an expected failure, so the run stays green. When a fix lands, that test "passes unexpectedly" and the run goes red: delete the number from `OPEN_ISSUES` and the test becomes a normal guard against the bug coming back.

An issue that is only partly fixed, such as #794 (the 22 Dec retest), keeps its fixed parts as normal guards with `issue(794)`. Each part still broken uses `stillOpen(794, 'what is broken')`: it asserts the correct behaviour and is an expected failure on its own. When that part is fixed, the test passes unexpectedly; change `stillOpen(...)` to `issue(794)`.

## How it is built

- **One project per role** (`playwright.config.ts`). Each signed-in project depends on `setup` and reuses its saved session.
- **Fixtures hand tests small page objects** (`src/fixtures.ts`, `src/pages/`). Each page object owns one page's locators and the multi-step actions on it; tests read as the flow they check and hold the assertions. Locators use roles and labels, as a screen reader would see the page.
- **Web-first assertions only.** No fixed waits and no `isVisible()` checks in tests; `expect` retries until the page settles.
- **Overlays** such as the email-recap dialog are closed by `page.addLocatorHandler`, so they cannot block a step at a random moment.
- **Shared-account safety.** Write tests that touch the same lesson or settings share a `lock`, so parallel workers never run them at the same time.
- **MCP tests** (`tests/mcp/`) use a small Streamable HTTP client (`src/mcp-client.ts`) on Playwright's request API, with no browser. Their checks look fields up by name (`src/json.ts`), so they pin a rule ("a paused path is not behind") rather than the nesting of the answer.
- **GitHub Actions** (`.github/workflows/e2e.yml`): pull requests that touch `e2e/`, `backend/`, `frontend/` or `content/bundles/` run `npm run check` and the `stack` job, which builds the PR's backend and frontend, publishes the lab-free bundles and runs the visitor project against it (Turnstile with Cloudflare's test keys, learner `student@sadhaklab.in` from the dev seed). The visitor project also runs against sadhaklab.in every night and on demand.
- **CI**: `retries: 2`, `failOnFlakyTests`, traces on the first retry, blob reports. Split a big run with `--shard=1/4` and combine with `npx playwright merge-reports`.

## Coverage

All 58 flows in [docs/qa/FLOWS.md](../docs/qa/FLOWS.md) have tests. The checks from the 22 and 23 Dec retests (#794) are listed in [docs/qa/RETEST-2026-12-23.md](../docs/qa/RETEST-2026-12-23.md).

| Flows | Spec |
| --- | --- |
| V1 to V3 home, organizations landing, demo | `tests/visitor/home.spec.ts` |
| V4, V5 catalog, lesson preview, paths | `tests/visitor/catalog.spec.ts` |
| V6 to V8 sign in, sign up, forgot password, legal pages | `tests/visitor/auth.spec.ts` |
| V9, V10 sitemap, logo text, page titles, legal commitments | `tests/visitor/site.spec.ts` |
| L1, L2, L19 dashboard, navigation, search, sections | `tests/learner/navigation.spec.ts` |
| L3, L12, L18 catalog, enrol, 100 Days of DevOps, Interview Prep | `tests/learner/courses.spec.ts` |
| L4 to L9, L17 lessons, checks, completion, SQL, Java, Python, notes | `tests/learner/lessons.spec.ts` |
| L10, L11, L13 labs | `tests/learner/labs.spec.ts` |
| L14 to L16 quizzes and assessments | `tests/learner/assessments.spec.ts` |
| L20 to L24 profile, privacy, preferences, billing, reviews | `tests/learner/settings.spec.ts` |
| L25 to L28 notebook, revision, recap, signed-in catalog and search, retired routes, path progress | `tests/learner/notebook.spec.ts`, `tests/learner/catalog.spec.ts` |
| L29, L30 habits and focus tools, phone search and menu drawer | `tests/learner/tools.spec.ts` |
| L31 a learner is refused staff pages | `tests/learner/access.spec.ts` |
| S1 to S10 staff console | `tests/staff/console.spec.ts` |
| S11 to S13 overview tiles, jobs, AI usage, email log | `tests/staff/platform.spec.ts` |
| O1 to O4 organization owner and admin | `tests/org/org.spec.ts` (runs as both) |
| O5 to O12 people and roles search, course editor, enrolment notices, switched-off features, settings, titles, tickets, planning, assessments, labs | `tests/org/admin.spec.ts` (runs as both) |
| I1, I2 instructor | `tests/instructor/teaching.spec.ts` |
| M1 to M5 mentor | `tests/mentor/mentoring.spec.ts` |
| C1 to C4 MindForge MCP | `tests/mcp/mindforge.spec.ts` |
| C5, C6 Basic Memory MCP | `tests/mcp/basic-memory.spec.ts` |

## Limits

- **Never run against the live site yet.** The machine these tests were written on could not reach sadhaklab.in. Type check, lint and `--list` pass; the MCP client was checked against a local stand-in server. Expect a first run to turn up locators that need adjusting.
- **Retest data.** The notebook and path-progress checks skip when the signed-in account has no notebook pages or doesn't follow the LeetCode 150 Roadmap.
- **Labels that were never seen.** No lab ever started during QA, so the running-lab control (`/stop lab|end lab|open terminal/`) is a guess, as are the 2FA code field and some staff-console labels.
- **MCP answer shapes.** The MindForge server returned Bad Gateway while these tests were written, so its answers were not re-checked. The checks are written from the QA notes.
- **Issues with no test.** 119 of the 144 QA issues have a test. The rest are left out because a browser test can't judge them fairly (overlapping icons, quiz answer lengths, copy nits, course content and timing), need data a test can't set up (a lab that runs to the end, job and mastery figures), or were fixed before testing started: #559, #574, #596, #601, #602, #603, #614, #618, #624, #646, #648, #649, #650, #662, #666, #667, #668, #675, #688, #691, #692, #695, #696, #700, #701. MindForge `apply` and `delete` are not called (real account), and the `/mcp` setup page is blocked by robots.txt.
- **Destructive staff and org actions** (demoting users, creating organizations, sending email) are checked up to the step before submit and never submitted.
