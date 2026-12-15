# e2e suite (`e2e/`)

Black-box Playwright tests: setup, tags, expected failures and limits are in [e2e/README.md](../../e2e/README.md). The notes below are the why behind specific lines, keyed by file and the line they explain.

## playwright.config.ts

### `const roleProject = (name: string, testDir: string, role: Options['role']) => ({`

A browser project for one role: its own folder of specs, signed in by the setup project.

### `grepInvert: env.allowWrites ? undefined : /@writes/,`

Tests tagged @writes change data. They run only when E2E_ALLOW_WRITES=1 or through `npm run test:writes` (env.ts reads `npm_lifecycle_event`, so the script works the same on Windows and POSIX shells without cross-env).

### `expect: { timeout: 10_000 },`

The live site paints slowly (issue #593), so assertions get a little more room than the 5 s default.

### `permissions: ['camera', 'microphone'],`

Quizzes ask for camera and microphone; Chromium's fake devices answer without a real one.

### `roleProject('org-owner', './tests/org', 'owner'),`

Owner and admin saw exactly the same screens during QA, so they share one folder of specs.

### `{ name: 'mcp', testDir: './tests/mcp' },`

MCP specs talk JSON-RPC over HTTP; they never open a browser.

## src/data.ts

### `export const COURSES = [`

Fixed facts about the site, taken from the QA crawl (SITEMAP.md, FLOWS.md).

### `export const SQL_LESSON = { course: 'sql-mastery', id: '2cad97e4-5913-5521-a963-b8500d72e2`

First SQL Mastery lesson: has knowledge checks and a SQL sandbox.

### `export const COUNTED_PATHS = ['neetcode-150', 'blind-75', 'grind-169', 'leetcode-150-roadmap'] as const;`

Paths whose names promise a number of problems. Issue #606 was settled by saying on the page how many are available (NeetCode 150 has 145 here; the LeetCode roadmap adds review days), so the test compares the rows with the page's own "/ N solved" counter, not with the number in the name.

### `export const PUBLIC_LESSON = { course: 'engineering-playbook', name: /jwt/i } as const;`

A lesson of a course that is public. SQL Mastery is not public, so a signed-out visitor is sent to /login there.

### `export const TEST_MARK = 'QA-TEST';`

Prefix for anything a test writes, so test data is easy to find and remove.

## src/env.ts

### `if (existsSync('.env')) process.loadEnvFile('.env');`

Load an untracked .env file if there is one (built into Node 22; no dotenv dependency).

### `export const SIGNED_IN_ROLES = ['learner', 'staff', 'owner', 'admin', 'instructor', 'mento`

The one place that reads process.env. Everything else imports `env`. Credentials only ever come from the environment (or an untracked .env file).

### `totpSecret?: string;`

Base32 TOTP secret, for accounts that must pass 2FA.

## src/expected-failures.ts

### `export const test = base.extend<{ expectedFailures: void }>({`

The base every suite builds on. A test linked to a still-open issue is marked as an expected failure, so the run stays green until the fix lands and then flags the test as "passed unexpectedly", which is the cue to delete the number in src/issues.ts.

## src/fixtures.ts

### `role: Role;`

Who the browser is signed in as. Set per project in playwright.config.ts.

### `dismissRecapDialog: boolean;`

Close the email-recap dialog whenever it pops up, so it can't block other steps. The test of the dialog itself turns this off.

### `storageState: async ({ role }, use) => {`

Each role reuses the state its setup test saved. A role with no saved state is skipped.

### `await page.addLocatorHandler(page.getByRole('dialog', { name: /email recaps?/i }), async (`

Official way to deal with overlays that appear at unpredictable moments.

## src/issues.ts

### `export const OPEN_ISSUES: ReadonlySet<number> = new Set([560, 561, 562, 563, 564, 581, 593`

QA issues (label "qa" in nayanjaiswal1/lms) that still failed on sadhaklab.in on 14 Dec 2026 (560, 581, 593 and 642 pass there now, so they are out of the list). A test linked to one of these is expected to fail until the issue is fixed. When an issue closes, delete its number here; the test then has to pass.

### `export function issue(...numbers: number[]): TestDetails {`

Links a test to the lms issues it guards. Adds an `@issue-N` tag (so `--grep @issue-572` runs one issue's tests) and an `issue` annotation that the HTML report shows as a link.

### `export function issueNumbers(annotations: ReadonlyArray<{ type: string; description?: stri`

Extracts the issue numbers from a test's annotations.

### `export function details(...parts: TestDetails[]): TestDetails {`

Merges test details, keeping every tag and annotation (a plain spread would drop some).

## src/json.ts

### `export type Json = null | boolean | number | string | Json[] | { [key: string]: Json };`

Helpers for MCP answers whose exact shape is not documented. They look for fields by name anywhere in the answer, so a test pins down a rule ("no paused path is behind") without pinning down where the server happens to nest it.

### `export function objectsWith(value: Json, ...keys: string[]): JsonObject[] {`

Every object anywhere in `value` (including `value` itself) that has all of `keys`.

### `export const timeOf = (value: Json | undefined): number => (typeof value === 'string' ? Da`

A field's value as a time in milliseconds, or NaN when it is not a date string.

### `export function firstList(value: Json): Json[] {`

The first array in `value`: the answer itself, or the first array property of it.

## src/mcp-client.ts

### `export class McpClient {`

A minimal MCP client over Streamable HTTP: JSON-RPC requests in, a JSON body or an event stream back. Just enough to call tools; no SDK, so failures stay easy to read.

### `async callToolJson<T>(name: string, args: Record<string, unknown> = {}): Promise<T> {`

Calls a tool and parses its text answer as JSON.

### `if (!('id' in body)) return undefined;`

a notification has no answer

### `const messages = raw`

An event stream: the answer is the data line that carries our request id.

## src/mcp-fixtures.ts

### `export const test = base.extend<{ mindforge: McpClient; basicMemory: McpClient }>({`

A connected client per MCP server. A server whose token is not set is skipped, not failed.

## src/pages/app-shell.ts

### `export class AppShell {`

The parts of the app that every signed-in page shares: header nav, search, toasts, 404.

### `message(text: string | RegExp): Locator {`

A toast or inline alert with this text.

### `async expectPageAt(path: string): Promise<void> {`

Opens a route and checks the app rendered a real page for it, not its 404 page.

## src/pages/course-page.ts

### `export class CoursePage {`

A course overview, `/courses/<slug>`: enrolment, outline and the way into lessons.

### `async openLesson(name: string | RegExp): Promise<void> {`

Opens a lesson from the course outline by its visible name.

### `async openFirstLab(): Promise<void> {`

Opens the first lab module in the outline (lab names start with "Lab:").

## src/pages/lesson-page.ts

### `export class LessonPage {`

The lesson reader, `/courses/<slug>/learn/<lessonId>`.

### `this.knowledgeChecks = page.getByRole('group').filter({ has: page.getByRole('radiogroup') });`

Each multiple-choice knowledge check is a `<fieldset>` named by its prompt (`lesson-mcq-question.tsx`), holding the options, the "Check answer" button and an `<output>` with the result. Scoping to that group keeps every locator inside one question, with no document-order XPath.

### `private correct(check: Locator): Locator {`

The result reads exactly "Correct" or "You answered this correctly"; anything else ("Not quite…", a network error) means try the next option.

### `async answerCheck(check: Locator): Promise<void> {`

Answers one check without knowing the answer, the way a learner would: try each option until the page says it's correct. Black-box by design: the suite never reads answers from the app.

### `async feedbackForWrongAnswer(check: Locator): Promise<Locator | null> {`

Picks options until one is graded wrong and returns the feedback shown for it, or null if every option was graded correct.

### `async resetCompletion(): Promise<void> {`

Leaves the lesson not completed, so a test can complete it again.

## src/pages/login-page.ts

### `async signIn({ email, password, totpSecret }: Credentials): Promise<void> {`

Signs in and waits until the app has left /login. The wait is long on purpose: with a real Turnstile key a person may have to pass the check in a headed run (see README).

### `const SIGN_IN_TIMEOUT = 90_000;`

Long enough for a person to pass a Turnstile challenge in a headed run (npm run auth).

## src/pages/profile-edit-page.ts

### `export class ProfileEditPage {`

`/settings/profile/edit`: name, bio, role, handle, skills and social links.

### `async saveAndReload(button: Locator = this.saveChanges): Promise<void> {`

Saves, then reloads, so the assertions that follow read what the server stored.

### `await expect(button).toBeEnabled();`

re-enabled once the request settles

## src/totp.ts

### `export function totp(secret: string, now = Date.now()): string {`

RFC 6238 time-based one-time code (SHA-1, 30 s step, 6 digits), as authenticator apps make.

## tests/auth.setup.ts

### `const REUSE_FOR_MS = 12 * 60 * 60 * 1000;`

Saved sessions younger than this are reused instead of signing in again.

## tests/instructor/teaching.spec.ts

### `test('a draft is saved', details({ tag: '@writes' }, issue(654)), async ({ app, page }) =>`

Leaves a draft course behind, named with the test mark, for removal by hand.

## tests/learner/assessments.spec.ts

### `const SECTION_QUIZ = /^quiz: big picture/i;`

Git's first section quiz: 6 to 12 questions, seen during QA as "Quiz: Big Picture".

### `async function answerAndSubmit(page: Page): Promise<void> {`

Answers every question with its first option (the score doesn't matter here) and submits.

### `const survey = page.getByRole('dialog');`

At most one feedback survey, and it doesn't start with "1 star" focused.

## tests/learner/courses.spec.ts

### `await scratch.ensureNotEnrolled();`

Start from "not enrolled". This resets the scratch course's progress (see README).

## tests/learner/labs.spec.ts

### `const runningLab = /stop lab|end lab|open terminal/i;`

The control a running lab shows; its label was not seen during QA because no lab ever started.

### `test.slow();`

14 knowledge checks, answered by trying options

## tests/learner/lessons.spec.ts

### `await expect(feedback!).not.toHaveText(/^\s*incorrect,? try again\.?\s*$/i);`

More than the bare "Incorrect, try again".

### `test.describe.configure({ mode: 'serial', lock: 'sql-lesson' });`

Same lesson, same learner: run one after another, and never beside other tests of this lesson.

## tests/learner/settings.spec.ts

### `test.describe.configure({ mode: 'serial', lock: 'learner-profile' });`

Every test here edits the same profile.

### `await page.goto('/settings/privacy');`

Back to private, the default.

### `const zone = page.getByRole('combobox', { name: /time ?zone/i });`

The test browser runs in Asia/Kolkata (playwright.config.ts).

## tests/mcp/mindforge.spec.ts

### `test.describe('C1. Start a session with get_learning_context', () => {`

Read-only calls against the MindForge MCP server (flows C1 to C4). The token belongs to a real account, so nothing here writes.

### `expect(McpClient.text(result)).not.toMatch(/mcpconnect\.|\w+\.\w+:\s*\w+:/);`

Internal call paths such as "mcpconnect.callTool: qbank: not found" should not reach the caller.

### `expect(notebook).not.toMatch(/ \(\d+\)"/);`

The organiser left copies such as "English grammar: negation needs do/does/did (2)".

## tests/org/org.spec.ts

### `test('O1 the dashboard shows the organization', issue(652), async ({ app, page }) => {`

Runs twice: as the org owner and as the org admin (projects org-owner and org-admin).

## tests/staff/console.spec.ts

### `test.describe('S1 console overview', () => {`

Read-only by design: staff actions here (flags, pricing, maintenance mode, retries) affect every user.

### `await item.click({ trial: true });`

A trial click fails if another element (the search box) would receive it.

## tests/visitor/auth.spec.ts

### `const testKey = /\/[123]x0{20,}/;`

Cloudflare's published test sitekeys are 1x, 2x or 3x followed by zeros.

### `const enabled = page.getByRole('button', { name: /google/i, disabled: false });`

Either the button works, or it is disabled and says why.

## tests/visitor/home.spec.ts

### `const name = /^organizations$/i;`

The toggle may be built as tabs or as toggle buttons; either must report its state.

### `await expect(lastCard).toHaveCSS('opacity', '1');`

Playwright treats opacity 0 as visible, so check what a person would actually see.

## src/need.ts

### `export function need<T>(value: T | null | undefined, reason: string): T {`

Skips the test when an optional input (credentials, an MCP token, a wrong-answer feedback) is missing, and narrows the type so callers need no `!`. `test.skip(true)` already ends the test; the `throw` only tells TypeScript the function does not return there.

## src/env.ts (sessions)

### `export const authFile = (role: SignedInRole): string => `${ROOT}.auth/${siteKey}/${role}.json`;`

Saved sessions are kept per host, so a session from localhost is never replayed against sadhaklab.in (or the reverse). Paths start at the suite folder, so `npx playwright test` works from any working directory.

## .github/workflows/e2e.yml

A pull request that touches `e2e/` runs `npm run check` (types, lint, test list; no browser). Every night, and on demand, the visitor project runs against sadhaklab.in: it needs no account and writes nothing. Signed-in roles stay manual because they need real test accounts.

Both jobs install Node with `setup-node`: the self-hosted Oracle runner has no Node of its own. The visitor job always runs on `ubuntu-latest`, never the Oracle box: Chromium plus its system packages does not fit in the 500 MB CI cap on that 1 GB machine.
