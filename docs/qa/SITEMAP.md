# SadhakLab (MindForge) — Sitemap

Live app: https://sadhaklab.in/ · Product name shown in the UI: **MindForge**
Crawled: 12 Dec 2026, signed out, as QA Test (staff, then learner) and as QA learner (`qa.learner@example.com`). Build shown in footer: `v0.5.0-dev.302+3389f814`.

Sources: links followed in the UI, header menus, `robots.txt`, `sitemap.xml`. No source code was available, so routes the UI never links to are missing, and API endpoints were not captured (the browser used has no network inspector and the shell cannot reach the host).

Legend: **Auth** = `public`, `auth` (signed out → `/login?next=…`), `staff` (platform staff only). **Signed-in result** is what the staff account saw; the **Learner** column shows QA Test as a learner / QA learner.

Learner results (REPORT.md section 8): the header navigation is empty for learners, and several learner routes 404 depending on the account. Owner account (QA owner): same as learner; `/org/settings` 404s, `/org/create` loads, `/platform` redirects (REPORT H12). Admin (QA admin): identical to owner. Instructor: `/courses/new` editor opens but Create fails (H13). Mentor: `/mentors` and `/mentors/<id>` load, `/mentoring/conversations` loads, `/mentoring` → `/groups` 404 (M32).

## Public pages

| Route | Purpose | Auth | Signed-in result | Main actions | Notes |
|---|---|---|---|---|---|
| `/` | Marketing home | public | — | Nav anchors, Individuals/Organizations toggle, Log in, Start free, course cards, paths, FAQ, footer | |
| `/org` | Organizations landing | public | — | Pricing, role matrix | Matrix cells are unlabeled images |
| `/demo` → `/demo/tour` | Demo dashboard ("Alex") | public | — | Course cards | Cards leave the demo for real course pages |
| `/contact` | Contact | public | — | — | No header/nav/footer |
| `/register` | Sign up | public | — | Age box, terms box, Google/GitHub, email | Not submitted |
| `/login` | Sign in | public | → `/dashboard` | Google, GitHub (greyed), email+password, Turnstile, Forgot password, demo | `?next=` kept |
| `/forgot-password` | Reset request | public | — | Email | Not submitted |
| `/courses` | Public catalog | public | — | Level, Tags, Price, Price range, Duration, Show, Sort, Clear | Shows 3 courses |
| `/courses/<slug>/learn/<lessonId>` | Lesson reader | public read | works | Sidebar, search, notes, Run SQL, knowledge check, Mark as Complete | |
| `/paths` | 9 problem lists/roadmaps | public | **404 staff**; works for QA Test as learner; **404 for QA learner** | Path cards | |
| `/paths/<slug>` | One path | public | **404 signed in** | Filters, group by, per-row checkbox | Slugs: `blind-75`, `grind-169`, `leetcode-150-roadmap`, `neetcode-150`, `striver-a2z`, `learning-plan-template-7-day`, `english-speaking-practice-7-day`, `system-design-mental-models-12-week-roadmap`, `system-design-implementation-26-week-roadmap` |
| `/legal/{terms,privacy,refund-policy,grievance,security,cookies,acceptable-use,dpa}` | Legal | public | — | — | No header/nav/footer |
| `/robots.txt`, `/sitemap.xml` | Crawlers | public | — | — | robots disallows `/api/`, `/auth/`, `/oauth/`, `/mcp` |

## Learner pages (signed in)

| Route | Purpose | Auth | Staff result | Learner (QA Test / QA learner) | Main actions |
|---|---|---|---|---|---|
| `/legal/accept` | Terms gate on first sign-in | auth | — | shown to QA learner; you accepted it | Accept |
| `/dashboard` | Learner home | auth | works | works / works | Up next card, Resume, Continue learning |
| `/courses/browse` | Signed-in catalog | auth | works (11 courses) | works / works | Level, Tags, Price, Price range, Duration, Show, Sort |
| `/courses/<slug>` | Course overview, Content tab | auth | works | works / works | Enroll, Unenroll, filters |
| `/courses/<slug>/learn/<lessonId>` | Lesson | enrolled | works | works / works | Knowledge checks, Mark as Complete, My notes (save fails), Contents |
| Lab module in a course | Lab card | enrolled | — | — / **Launch Lab: "insufficient permissions"** | Launch Lab |
| `/assessments/<id>/take` | Proctored quiz | enrolled | — | — / works (camera, mic, fullscreen asked) | Start, Submit |
| `/assessments/result/<id>` | Quiz result with review | auth | — | — / works | Back to assessments |
| `/assessments/result` | (target of result breadcrumb) | auth | — | — / **404** | — |
| `/assessments` | My assessments | auth | — | — / works, but says none assigned | — |
| `/courses/<slug>/revision` | Revision plan + AI skill download | auth | works (locked until course done) | not checked | Download skill (.zip) |
| `/courses/<slug>/faq` | Course FAQ | auth | works (empty) | not checked | — |
| `/courses/<slug>/reviews` | Reviews | auth | works | not checked | Star rating, prefilled text, submit |
| `/labs`, `/labs/catalog` | Coding problems | auth | **404** | **404 / 404** | — |
| `/diary`, `/diary/journal` | Diary and journal | auth | **404** | works (no header) / **404** | Goals, entry, to-dos |
| `/captures` | Captures | auth | **404** | **404 / 404** | — |
| `/learning` → `/learning/mistakes` | Learning hub | auth | **404** | works / **404** | Add question |
| `/learning/subjects` | Notebook (questions) | auth | — | works / **404** | — |
| `/learning/questions/<id>` | One question | owner only | — | works / 404 for another learner's question (IDOR pass) | Practise, notes |
| `/learning/highlights` | Saved highlights | auth | **404** | not checked | — |
| `/settings/profile` | Profile overview, heatmap, stats | auth | works | works / works | — |
| `/settings/profile/edit` | Edit profile, skills, social links | auth | works (bugs) | not rechecked | Save changes, Add/Remove skill, Save links |
| `/settings/profile/activity` | Activity feed and lifetime stats | auth | works | not rechecked | — |
| `/settings/preferences` | Learning preferences, time zone | auth | works (autosave) | not rechecked | Selects, weekly-goal slider |
| `/settings/security` | 2FA, recovery codes, devices | auth | works | not rechecked | Not changed |
| `/settings/privacy` | Public profile, nominee, AI processing, export, delete account | auth | works | not rechecked | Save visibility, Save nominee |
| `/settings/integrations` | GitLab etc. | auth | works (empty) | not rechecked | — |
| `/billing` | Plans | auth | works | — / works (Free current) | Not pressed |
| `/platform/*` | Staff console | staff | works | redirects to `/dashboard` / not tried | — |
| `/u/<handle>` | Public profile | public when enabled | 404 while private, works when public | — | Copy link |
| `/last-visited/reset` | Target of 404 page "Back to home" | — | — | — | — |

## Platform console (staff)

| Route | Purpose | Actions seen (none pressed unless noted) |
|---|---|---|
| `/platform` | Overview: tickets, signups, jobs, backups | — |
| `/platform/users`, `/platform/users/<id>`, `/platform/users/erased` | People | Search (tested), account actions |
| `/platform/access-requests` | Access requests | — |
| `/platform/email` | Email log | — |
| `/platform/orgs`, `/platform/orgs/<id>/quotas` | Organizations, job quotas | Suspend/Delete (not opened). `/platform/orgs/<id>` itself crashes (React #441, H10) |
| `/platform/change-requests` | Change requests | — |
| `/platform/whats-new` | Sidebar "What's new" entries | New entry, Edit, Delete (QA-TEST draft created and deleted) |
| `/platform/site-status` | Site banner, maintenance mode | Save banner, Turn on maintenance mode (not pressed) |
| `/platform/pricing` | Landing page price tiers | Limits, Edit (not pressed) |
| `/platform/payments`, `/platform/payments/webhooks`, `/platform/payments/revenue` | Purchases, gateway events, revenue | Search (tested), Replay (none present) |
| `/platform/ai-usage`, `/platform/ai-usage/orgs` | LLM calls and budgets | Range |
| `/platform/jobs` (`?status=`, `?org_id=`) | Background jobs, workers | Retry, Pause All, Edit quota (not pressed) |
| `/platform/features`, `/platform/features/<orgId>`, `/platform/feature-groups` | Feature flags | Toggles (not touched) |
| `/platform/labs`, `/platform/lab-economics` | Lab import and unit costs | Import published labset (not pressed) |

## Unknown routes

| Route | Signed out | Signed in |
|---|---|---|
| `/this-page-does-not-exist-qa` | Redirects to `/login?next=…` | 404 page |
| `/paths/qa-test-not-a-path` | Redirects to `/login?next=…` | 404 page |

## API endpoints

Not captured. From robots.txt and pages: `/api/…`, `/auth/`, `/oauth/`, `/mcp`; one seen in a link: `/api/courses/<id>/revision-skill`.

## MCP connector (checked Dec 13, read-only)

| Server | Tools | Result |
|---|---|---|
| MindForge (`sadhaklab`) | `get_learning_context`, `get` (24 read actions), `apply`, `delete` | Read calls tried: get_learning_context, courses, paths, today, questions_overview, revisions_due, mistakes, help, plus bad ids. All answered; issues M33-M36, L51-L54. `apply`/`delete` not called (real account). |
| Basic Memory (`Sadhaklab_MCP`) | `bm_*` notes tools | `bm_project_list` works: one project, "main". Writes not tried. |
| `/mcp` page | — | Blocked to fetchers by robots.txt; not read. |
