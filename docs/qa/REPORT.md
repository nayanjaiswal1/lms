# SadhakLab (MindForge) — QA report

Live app: https://sadhaklab.in/ · Tested 12 Dec 2026 (UTC) · Tester: Claude, signed in as the test accounts **QA Test** (staff, then learner) and **QA learner** (`qa.learner@example.com`)
Companion file: `SITEMAP.md` (every route found, with its auth rule and what the test account saw).

## 1. Summary

| Severity | Count |
|---|---|
| Critical | 4 (C1 fixed during testing) |
| High | 16 |
| Medium | 46 |
| Low | 76 |
| **Total** | **142** |

**Verdict: not ready for real users yet.** The learning core works well: lessons load, the in-browser SQL sandbox is solid, knowledge checks grade correctly, enrolment and unenrolment work, and every input I tried (HTML, script tags, emoji, Hindi, SQL-injection strings) was shown as plain text. But these things need fixing before you invite anyone:

1. ~~The **test account is a Platform owner** on production.~~ Fixed during testing: you removed the role in the database and I confirmed staff pages now refuse QA Test.
2. The **login captcha uses Cloudflare's test key**, so it passes everyone automatically.
3. **No backup or restore drill has ever run.**

After those, the biggest problems for a learner are:

- **Labs can't be launched** ("insufficient permissions") by an enrolled learner, so lab modules can never be completed (H11).
- **Whole sections 404** for the new learner account: Learning, Diary, Paths, Captures and Labs (H1). For QA Test as a learner, Learning, Diary and Paths worked, so the gate depends on something about the account (org membership, plan or a flag).
- **No navigation menu** at all for learners (H8), **notes never save** (H4), and AI card generation has failed on every call this month (H2).

The learner pass is in section 8 and the page-by-page UI/UX feedback in section 9. The **owner account sees no org tools at all** (H12): same empty learner dashboard, and org settings 404. Admin is the same (H12), and the instructor can open the course editor but can't save a course (H13). The mentor can't publish availability and is offered a session with themselves (M32). The **MCP connector** answers every read call, but paused paths keep falling behind (M35), mastery shows 0 everywhere after an apparent re-import (M36), and errors leak internal names (M33).

## 2. Bug table

Columns: **ID**, **Sev**, **Where**, **What happens**, **Expected**. "Staff" = platform console page.

### Critical

| ID | Sev | Where | What happens | Expected |
|---|---|---|---|---|
| C1 | Critical (fixed during testing) | `/platform/users` | The test account (an `example.com` address nobody can receive mail at) is listed as **Platform owner**, the same role as the real owner. It can change pricing, turn on maintenance mode, edit flags, see every user and payment. | Test accounts get a learner role, or a scoped staff role on a non-production environment. Remove the owner role after QA. |
| C2 | Critical | `/login` | Turnstile shows "For testing only. If seen, report to site owner" and passes with no interaction. A Cloudflare **test sitekey** is live in production, so the captcha blocks no bots. | Real sitekey and secret in production. Put the test key back only on a test environment. |
| C3 | Critical | `/platform` | "Last backup: never", "Last restore drill: never". | Scheduled backups, plus at least one tested restore, before real users store data. |

### High

| ID | Sev | Where | What happens | Expected |
|---|---|---|---|---|
| H1 | High | `/paths`, `/paths/<slug>`, `/labs`, `/labs/catalog`, `/diary`, `/diary/journal`, `/captures`, `/learning` (→ `/learning/mistakes`), `/learning/highlights` | Signed in, all show "404 Page not found" (tab title still says "Paths", "Diary" etc.). Signed out, `/paths` works. **Learner retest:** for QA Test as a learner, Paths, Diary and Learning worked but Labs and Captures still 404. For the new **QA learner** account, Learning, `/learning/subjects`, Diary, Paths, Captures and Labs all 404, though Billing lists Paths and Knowledge Memory as included on Free. So the gate depends on the account (org membership, plan or a flag), not the route. | The page, or a clear "not available for your account" message. Never a 404 for a real route. |
| H2 | High | Staff `/platform/ai-usage` | 21 of 21 AI calls in 30 days failed (`gemini-3.8-flash`, feature `handleAnnotationCardGenerate`, 0 tokens). Highlight-to-card generation is fully broken. Matches the dead `llm.task` jobs. | Working calls; check the model name and API key; alert on a 100% failure rate. |
| H3 | High | Staff `/platform/jobs?status=dead` | 50+ dead jobs: `analytics.task` dying about hourly on 26 Nov to 1 Dec, `llm.task` x8 (latest 12 Dec), `presence.rollup`. Org stats say "Dead 1". | Fix the failing handlers; make the counters match the list (see M2). |
| H4 | High | Lesson → My notes | "Save note" fails every time with "Something went wrong." (plain text, special characters, single and double click). Text stays, nothing saved. Same for QA learner; the error toast also covers the Save button. | Note saves, with a success message. |
| H5 | High | `/settings/profile/edit` → Social links | Valid LinkedIn/GitHub/Portfolio URLs: "Save links" clears the fields, shows nothing, and nothing is stored. `javascript:alert(1)` passes the browser's URL check. | Links save; server accepts only `http(s)` URLs. |
| H6 | High | `/settings/profile/edit` | Full name made only of spaces is accepted and saved: heading blank, avatar initials gone. | Trim and reject blank names on the server too. |
| H7 | High | Lesson page | The whole lesson article is inside a `<button>`. Screen readers announce one huge button; nested links and inputs inside a button are invalid HTML. | Use a plain `article`/`div`; attach any click handler differently. |
| H8 | High | Every signed-in page | Staff: header shows only staff menus (People, Orgs, Content…). **Learners: the "Main navigation" list is empty**, so the only ways around are the dashboard cards, Ctrl K and typed URLs. On mobile the bottom bar has only Dashboard and Menu. | Learner nav for everyone, plus a staff menu or a switch. |
| H9 | High | Staff `/platform/users/<id>`, `/settings/security` | Every sign-in records IP `10.42.0.x` (an internal cluster address) and device "node". The real client IP and browser are lost. Audit trails are useless, and any per-IP rate limit counts all users as one. | Trust the proxy's `X-Forwarded-For`/`CF-Connecting-IP` (only from Cloudflare/ingress) and forward the real user agent from server-side rendering. |
| H10 | High | Staff `/platform/orgs/<id>` | Opening any organization (tested: MindForge, the only org) crashes to "Something went wrong" (Error ID 3555209560). The staff alert names it as React error #441. So suspending, changing the owner, deleting an org or managing its members' roles can't be done from the UI at all. Same result on direct load and on a click from the list. | Fix the React #441 crash on the org detail route (usually a hook/render-order or Suspense misuse); add a smoke test that opens one org. |
| H11 | High | Course lab module, e.g. Git "Lab: Rescue a File…" | Enrolled learner presses **Launch Lab** and gets the toast "insufficient permissions". Mark as Complete stays disabled until the lab is done, so the module (and the course) can never be finished. Billing shows "Lab hours 0 / 3 hrs" on Free, so the plan says labs are included. | Lab starts for enrolled learners within their plan's hours, or the page says plainly why not and lets them skip or complete the module. |

| H12 | High | Org owner area: `/org/settings` and the header | Signed in as **QA owner** (owner role): the header nav is empty, page search lists only Dashboard, `/org/settings` (tab title "Overview — Organisation Settings") shows "404 Page not found", its section switcher says "Nothing else here", and `/platform` sends the owner back to the dashboard. Paths also 404s, as for QA learner. **QA admin is identical**: empty nav, search lists only Dashboard, `/org/settings` 404, `/platform/users` redirects, `/learning` 404. Neither role has any way to invite members, set roles, manage batches or see the audit log that `/org` advertises. | Owners land on org settings (members, roles, batches, billing, audit log) with these pages in the nav. If the account isn't linked to an org, say so and link to Create organization. |

| H13 | High | `/courses/new` (course editor) | Signed in as **QA instructor**: the editor opens (only by typing the URL; nothing links to it), but **Create course** with a valid title, saved as a draft, fails with the toast "insufficient permissions". Nothing is saved, and the form gives no hint what's missing. Instructor nav, page search and `/org/settings` are the same as for owner and admin (H12). | Instructors can save a draft course, and the editor is linked from the nav. If the role really can't create, hide the editor and say why. |

### Medium

| ID | Sev | Where | What happens |
|---|---|---|---|
| M1 | Medium | Email recap dialog (after enrolling) | Reappears on every page load after "Not now", X or Escape. Both email switches start **ON** (opt-out by default). Only "Save choices" stops it. Reproduced on QA learner after enrolling in Git. |
| M2 | Medium | Staff `/platform`, `/platform/jobs` | Overview says "Failed jobs 7 (24h)", org stats say Failed 0 / Dead 1, `?status=failed` is empty, `?status=dead` has 50+. Counters disagree. Dead jobs have no org ("—"). |
| M3 | Medium | Profile edit | Clearing Display name, Bio or Current role and saving does nothing; old values return. Users can't remove them. |
| M4 | Medium | Profile edit | Handle accepts spaces and "!!" ("@QA-TEST bad handle!!"); no validation. |
| M5 | Medium | Profile → "View public profile" | Shown even when the profile is private; leads to a bare 404 with no hint to turn on Public profile. |
| M6 | Medium | `/settings/privacy` → Nominee | "Email or phone" accepts "not-an-email" and says "Nominee saved." |
| M7 | Medium | `/billing` | Pro marked "Current" but its button says "Coming soon"; no billing period on any price; Free and Plus list no features. |
| M8 | Medium | Staff `/platform/pricing` → landing pages | Pro badged "Most popular" with its CTA disabled; Plus, Growth and Enterprise CTAs disabled too, so "Contact us" has no way to contact. |
| M9 | Medium | Home/footer vs pricing | Footer says "personal learning project… not commercial" while the site shows paid plans, a refund policy, DPA and a billing contact. |
| M10 | Medium | Staff `/platform/whats-new` | "Published" defaults to ON in the New entry form and resets to ON after each save. One click puts an entry in every user's sidebar. |
| M11 | Medium | Staff `/platform/whats-new` | CTA link accepts `javascript:alert(1)` (tested as an unpublished draft, then deleted). |
| M12 | Medium | Staff `/platform/email` | Recipient column shows "[email protected]" on every row: Cloudflare Email Obfuscation rewrites the app's own page. |
| M13 | Medium | Staff header, 1440px | Jobs & ops, Features, Overview and Labs sit **under** the centred search box and can't be clicked. At 1920px Overview and Labs are still covered. |
| M14 | Medium | Lesson → Mark as Complete | A double click marks complete and then undoes it, silently (reproduced on QA learner: ends "In progress", 0%). After un-completing, the sidebar tick, header chip and "1 of 21 / 5%" stay stale until reload. |
| M15 | Medium | Lesson → Mark as Complete | Disabled until every knowledge check on the page is answered correctly, with no hint why (confirmed on QA learner). |
| M16 | Medium | Course → Reviews | Picking a star **pre-fills review text** ("Clear explanations so far.") with a "Suggest another" button; a learner at 0% can review. Reviews will read as fake. (Not submitted.) |
| M17 | Medium | `/courses` vs `/courses/browse` vs home | Home says 3 courses published, public catalog shows 3, signed-in catalog shows 11. |
| M18 | Medium | Signed out | Course overview `/courses/<slug>` needs sign-in, but its lessons are public (inverted). Unknown URLs and bad path slugs redirect to login instead of a 404. |
| M19 | Medium | `/demo/tour` | Demo course cards jump to real course pages; the demo banner is lost and "Back to dashboard" leads to login. |
| M20 | Medium | `/settings/preferences`, activity feed | Time zone defaults to UTC with no auto-detect; activity times show in UTC. Streaks and reminders will be 5.5 h off for Indian users. |
| M21 | Medium | `/login` after redirect | Page stays visually blank for 4–7 s while the DOM is present (slow first paint). |
| M22 | Medium | Staff `/platform/lab-economics` | Lab start time p95 is 91 s. |
| M23 | Medium | `/register` | Age confirmation checkbox has no accessible name; Google/GitHub stay disabled until it's ticked with no hint. |
| M24 | Medium | Feature flag "Multiple Accounts" | Described as "switch between them without a password". Not tested; worth a security review before turning on. |
| M25 | Medium | Staff `/platform/users`, `/platform/users/<id>` | There is no way in the UI to take the Platform owner role off an account. The staff list has no remove or role control on either owner row, and the user page says "Your own account and other platform owners cannot be changed from here." So the extra owner (the test account, C1) can't be removed by anyone without a database change. | Let the primary owner demote or remove other owners from the staff list, with a confirmation and an audit entry; keep the rule that you can't demote the last owner. |
| M26 | Medium | Course section quiz, e.g. Git "Quiz: Big Picture" | A 6-question section quiz opens in full proctoring: camera and microphone required, fullscreen, copy blocked, 3 tab switches allowed. Without a camera it warns of "additional flags". Heavy and off-putting for a practice quiz. |
| M27 | Medium | `/assessments/result/<id>` | Breadcrumb "Result" and the back arrow go to `/assessments/result`, which is a 404. "Back to assessments" doesn't return to the course the quiz came from. |
| M28 | Medium | `/assessments` | Stats say "Completed 1, Avg 17%" while the list says "No assessments assigned yet", with no link to the result. |
| M29 | Medium | Learning → Add question | Concept picker is empty for a new user with no hint that you can type a new concept. Save with no concept, or with all fields empty, does nothing and shows no error. |
| M30 | Medium | Diary to-dos, journal entries, Learning questions | No way to delete any of them. Emptying a to-do title and saving silently keeps the old title. Users can't remove their own data. |
| M31 | Medium | `/diary` | Page has no header at all: no logo, back link or user menu. With the empty nav (H8) it is a dead end. |

| M32 | Medium | `/mentors`, `/mentors/<own id>`, `/mentoring` | Signed in as **QA mentor**: the mentor sees the learner view of mentoring. "Find a mentor" lists the mentor themselves with **Message mentor**, and their own profile offers **Book a session** with themselves. There is no way to publish availability (the booking dialog says "This mentor has no availability" for every day), set skills or see mentees. `/mentoring` redirects to `/groups` (tab title "Teams"), which 404s. | Mentors get a "Mentoring" area: publish slots, see mentees and requests. Hide Message/Book on your own profile. |
| M33 | Medium | MCP `get` (MindForge connector) | Errors come back as raw internal strings: `get question` with an unknown id returns `mcpconnect.callTool: qbank: not found`; `get help` with no tool returns `no action "" on ""`; an unknown path slug returns `mcpconnect.resolvePathSlugs: … paths: not found`. The server's own instructions say `get action help` shows arguments, but bare `help` fails. | Return a plain error with a code, e.g. `{"error":"question_not_found"}`; make bare `help` list the actions and their arguments. |
| M34 | Medium | MCP `apply` op `knowledge` schema | The input schema caps `level` at 4 (`maximum: 4`), but the op description and the server instructions both say level 0-5. An assistant following the instructions sends 5 and gets a validation error. | Use one range everywhere (0-5 or 0-4) and add a test that the schema and description agree. |
| M35 | Medium | MCP `today`, `get_learning_context.today_plan` | Paused paths still show up as today's work and keep counting `days_behind`: "English speaking practice" is `paused: true` since 2026-11-13 with `days_behind: 33`, and the Full Stack path is paused since 2026-12-05 with `days_behind: 9`. Both say `day: 1` although they started weeks ago. | Stop the behind-counter while a path is paused, leave paused paths out of today's plan (or mark them clearly), and report the real day number. |
| M36 | Medium | MCP `questions_overview` | Numbers don't add up: 353 of 359 questions attempted but `mastered: 0`, `readiness: 0` and `mastery: 0` on all 66 concepts. `added_this_week: 335`, and priority items show `created_at` 2026-12-12 with `last_seen_at` in November (seen before created). Git shows `weak: 0` but `due: 5`. Looks like a re-import on Dec 12 reset mastery and dates. | Keep original created dates and mastery on re-import; compute readiness from real attempts; add a consistency check (created_at <= last_seen_at). |

### Low

| ID | Where | What happens |
|---|---|---|
| L1 | `/courses` | Course thumbnails are broken images. |
| L2 | `/courses` | Price range accepts min 500 > max 100 and just shows "No courses match"; no currency shown. |
| L3 | `/paths` | Counts don't match names: "NeetCode 150" has 145, "LeetCode 150 Roadmap" has 163, "Striver's A2Z" has 95. |
| L4 | `/paths/<slug>` | Every row checkbox is named "To do", not the problem name; topic panels show empty for 2–4 s with no loader; "Status" header wraps at 500px; "1 online" shown to visitors. |
| L5 | Lesson page signed out | Lock icon "Requires enrollment" on the lesson being read; title shown twice; "modules" label counts lessons; dangling reference "see 02-code.md, section 2.4"; "Running code is disabled" icon on plain text. |
| L6 | `/courses/interview-prep-45` | "Personal practice > 100-Day Code Comeback" inside a public course; typo "start with whichever one… and start there". |
| L7 | `/login` | GitHub button looks disabled with no explanation; placeholder `you@mindforge.test`; failed sign-in clears both fields and shows required-field errors next to the server error. |
| L8 | `/contact`, `/legal/*` | No header, nav or footer; only the back button. |
| L9 | `/legal/refund-policy` | Covers courses and credit packs, not subscriptions; "reasonable window" undefined. |
| L10 | `/org` | Role matrix cells are unlabeled images; Growth-only and planned features marketed as available. |
| L11 | Home pricing | Certificates, system design canvas listed as included though they belong to plans not on sale. |
| L12 | Home | Cards below the fold render blank until scrolled. |
| L13 | Many pages | Page titles inconsistent: "X — Platform Console", "X \| MindForge", generic "MindForge — Forge your knowledge" (jobs, settings, 404), slug "sql-mastery \| MindForge". |
| L14 | Many pages | Breadcrumbs from slugs: "Sql mastery", "Faq", "U > Qa test user", "Ai usage", "Whats new". |
| L15 | Every load | Full-app "Loading" splash, then a second "Loading" inside the page. |
| L16 | 404 page | "Back to home" points at `/last-visited/reset`; tab title still names the missing page. |
| L17 | Ctrl K search | Typing "a" with the Pages filter returns only "Dashboard". |
| L18 | Profile overview | "Solved 3/1197" counts knowledge-check answers as solved problems; "Recent AC" jargon and lists a failed item; heatmap has 365 labelled cells. |
| L19 | Footer | Shows dev build string `v0.5.0-dev.302+3389f814` in production. |
| L20 | Profile edit | Avatar initials "Q<" from a name starting with "QA-TEST <b>"; no success toast after save. |
| L21 | Skills | No suggestions while typing despite the hint; a lowercase duplicate is silently ignored. |
| L22 | `/settings/privacy` | Public profile switch flips back visually after "Save visibility" until reload. |
| L23 | `/settings/preferences` | Weekly goal shows "– h" with the slider knob at a non-zero spot; knowledge-check setting saved only on this device. |
| L24 | `/settings/integrations` | Text says "the section below" but nothing is below. |
| L25 | `/billing` | Internal feature names shown ("Lesson Compiler Bottom Dock"); no Settings sidebar. |
| L26 | Profile activity | "0 Coming soon" in lifetime stats; empty 9th grid cell; "intermediate" lowercase. |
| L27 | Course page | "0 of 3 solved" for readings; "21 Modules" vs "21 lessons" vs "20 Readings + 1 Assessment"; FAQ tab empty; duration "8.1h" in catalog vs "8h 5m" on the course. |
| L28 | `/courses/browse` | "1 reviews"; stray "1" badge on 100 Days of DevOps. |
| L29 | Lesson knowledge check | After reload says "3/3 correct" with blank radios; "Correct" shown as a disabled button. |
| L30 | Staff `/platform` | Shows raw env var name "set LABS_HOST_MONTHLY_COST_PAISE" (also on Lab economics). |
| L31 | Staff `/platform/users` | Device limit field empty with no value or placeholder; plan shown as raw enum `individual_pro`. |
| L32 | Staff `/platform/email` | Subject and category run together ("…plannedmarketing"); daily progress recap classed as marketing. |
| L33 | Staff pages | Date formats mixed: "7/10/2026", "12/12/2026", "Dec 12, 2026"; "Organisation" and "organization" both used. |
| L34 | Staff `/platform/jobs` | Org quota "0 / 0" while jobs run; active filter has no current-state marker. |
| L35 | Staff `/platform/payments` | "No purchases match" with no filters set; tab nav has no current marker. |
| L36 | Staff `/platform/site-status` | Severity select has a second, unlabeled combobox. |
| L37 | Staff `/platform/lab-economics` | "1 active learners". |
| L38 | Dashboard and course pages | `<main>` nested inside `<main>`; no skip-to-content link (focus ring itself is visible: pass). |
| L39 | Staff alerts | Production reports release `v0.5.0-dev.302+3389f814`, a dev build tag, and error alerts link users to React's minified-error page. Ship a release build with a plain version number. |
| L40 | Assessment result | Two survey dialogs back to back ("How did this assessment go?" then "Rate this assessment"). |
| L41 | Git course | Durations disagree: lab 20m in the list vs "30 min" on the lab card; quiz 6m vs 8m on the take page. The lab is tagged "Reading". Catalog says "1 of 73 lessons", elsewhere "modules"; 1% vs progress bar 1.4%. |
| L42 | Lesson knowledge check | Wrong answer shows only "Incorrect, try again" (no explanation); the message stays after picking another option until you check again. |
| L43 | Lesson at 500px | Copy-code icon sits over the end of the first line in code blocks. |
| L44 | `/courses/100-days-of-devops` | Description promises a lab every day, but "This course includes" lists 120 Readings and 20 Assessments, no labs. Curriculum is 100 flat groups instead of the 10 blocks the description names. |
| L45 | Learning question page | Mastery stays 0% after a 60% practice attempt while status says "Weak"; practice box not cleared. |
| L46 | Learning | "Back to questions" goes to `/learning/subjects`, titled Notebook; `/learning/questions` redirects there too. Pick one name. |
| L47 | `/diary` entry | Autosave shows "Saving…" and then nothing; no "Saved" confirmation. |
| L48 | `/billing` (Free) | "Upgrade to Plus/Pro" labels look like actions but aren't buttons or links; prices have no period. |
| L49 | `/org/create` | After typing a name the slug fills in ("qa-test-org") but the red "Slug must be at least 3 characters" error stays; the URL preview says `mindforge.app/<slug>` though the site is sadhaklab.in; the page has no header or back link. |
| L50 | `/courses/new` | Pressing Create course with no title shows only a toast ("Course title is required."); the title field gets no red outline or message, unlike `/org/create`. |
| L51 | MCP notebook data | Duplicates the organiser didn't catch: "English grammar: negation needs do/does/did" and "… (2)" are the same point with the same answer; subjects "Interview prep" and "Interview preparation" both exist; mistake categories mix "Concept", "concept"-style labels and free text, and some mistakes have no subject. |
| L52 | MCP `get_learning_context.patterns` | A recurring-error signature for English is the student's own instruction text ("Update all of this in MindForge."), though the server instructions say a sig must never be the student's text. |
| L53 | MCP `get courses` | The enrolled course reports `enrollment_count: 0` while the caller is enrolled in it; instructor `headline`, `bio` and `profile_slug` are all null. |
| L54 | MCP `get mistakes`, `revisions_due` | Unknown arguments are silently accepted (`limit: 3` still returned 20 rows), there is no paging, and `revisions_due` mixes two record shapes (mistake cards and path items) in one list, repeating `user_id` on every row. |

## 3. What passed

- Lesson reader, Run SQL (15 rows), clear SQL syntax errors, Reset query and database (a created `qa_test_tbl` was wiped).
- Knowledge checks: correct and wrong answers graded, retry allowed.
- Enrol with double-click guard ("Enrolling…"); unenrol with a clear warning and confirmation.
- Input safety: HTML, `<script>`, emoji, Hindi and Arabic shown as text in profile, bio, What's new, payments search; `' OR 1=1 --` and `%%` handled safely in staff searches.
- Native validation on empty name, years of experience (0–60), non-URL social links.
- Preferences autosave with "Saving… / Saved".
- Public profile works once turned on; private by default.
- Skills add/remove; nominee removal.
- 2FA required for the staff role; staff can't change their own or other owners' accounts.
- Destructive staff actions (What's new delete, unenrol) all ask for confirmation.
- Webhook page explains that Replay can't double-grant or double-refund.
- Learner retest: staff pages now redirect a learner to the dashboard; one learner can't open another learner's question (IDOR check, 404).
- Quiz flow: submit warns about blank answers, double-click Submit is safe, and the result page reviews each answer with explanations.
- Dashboard "Resume" card takes you to the next module; lesson layout at 500px is clean.

## 4. UX and trust review

- **Promises the product can't keep yet.** "Most popular" Pro with no buy button, "Current" plan that says "Coming soon", certificates and mock interviews advertised as included, Enterprise "Contact us" disabled, and a footer that says the project isn't commercial. Pick one story: either clearly label paid plans "coming soon" everywhere, or open them.
- **Consent.** Email recaps default ON and the dialog keeps coming back until you accept something. Reviews come with ready-made text. Both read as pushy and will cost trust with technical learners.
- **Dead ends.** Sign-in takes Paths away; Learning, Diary and Captures 404; legal and contact pages have no way back; demo cards leave the demo. A new user will hit at least one of these in the first five minutes.
- **Polish.** Breadcrumbs from slugs, dev build in the footer, raw config names and enum values, mixed date formats and a double loading screen make the app feel unfinished even where it works.
- **Staff console** is genuinely useful (jobs, AI usage, payments, flags), but its own numbers disagree, half its menu is hidden under the search box at common widths, and "publish to everyone" is the default in What's new.
- **Screenshots:** none were kept. The browser I used could only show them to me, and I didn't save copies, so `screens/` is empty. Each finding above lists the page and the exact text seen so it can be reproduced.

## 5. Fixes (Phase 4) and tests (Phase 5)

**No code was changed.** I asked once for the GitHub repository link and none was given, so there is no branch, no commit and nothing pushed or deployed. Below are the smallest fixes I'd make for the clear-cut bugs, and options for the risky ones.

### Low-risk fixes (ready to do once I have the repo)

| Bug | Smallest fix |
|---|---|
| C1 | Done: you removed the role in the database. M25 still needed so this can be done from the UI next time. |
| C2 | Replace the Turnstile sitekey/secret env vars in production with the real ones. |
| H5, M11 | Server-side URL validation: allow only `https?://` for social links and CTA links; fix the save handler for links. |
| H6, M3, M4 | Trim strings server-side; reject blank names; allow empty optional fields (send `null`, not "unchanged"); handle pattern `^[a-z0-9-]{3,30}$`. |
| M6 | Validate nominee contact as email or phone on client and server. |
| M10 | Default `published` to `false` in the What's new form. |
| M12 | Turn off Cloudflare Email Obfuscation for `/platform/*`, or wrap addresses in `<!--email_off-->`. |
| M13 | Let the staff nav wrap or collapse into a "More" menu; stop absolutely centring the search box over it. |
| M14 | Disable Mark as Complete while its request is pending; refresh sidebar and progress from the response. |
| M15 | Add helper text "Answer the knowledge check to finish this lesson". |
| M1 | Default both recap switches OFF; remember "Not now" for 30 days. |
| H7 | Replace the wrapping `<button>` with a non-interactive element. |
| L13, L14 | Title and breadcrumb from the course/page title, not the slug. |
| L19, L30, L31 | Hide build string in production; replace env var and enum names with friendly text. |

### Risky areas (need a decision)

| Bug | Options |
|---|---|
| H1, H8, H11 | For H11, check the lab launch permission for the learner role and plan. For the rest: (a) Give staff an org membership so learner routes work; (b) make route guards return a "not available for your account" page instead of 404; (c) show learner nav to everyone and staff menus in addition. I'd do (b) and (c). |
| H2, H3 | Check the Gemini model name and key, add alerting on failure rate; fix or retire `analytics.task`; purge or retry dead jobs after the fix. |
| H9 | Trust forwarded IP headers only from Cloudflare/ingress ranges, or the header can be spoofed. Test on staging first. |
| C3 | Turn on managed database backups and run one restore into a scratch database. |
| M16 | Remove pre-filled review text, or require some progress before reviewing. |

### Playwright tests

Superseded by the Playwright suite in [`e2e/`](../../e2e/README.md), which covers every flow in [FLOWS.md](FLOWS.md) and links each test to its issue.

## 6. Not tested, and why

| Area | Why |
|---|---|
| 390px mobile layout | The browser's minimum width is 500px. Checked at 500px only. |
| Console and network errors | The browser I used withholds console messages and has no network panel; the shell can't reach the host. |
| IDOR beyond one check | One check passed (QA learner can't open QA Test's question). Direct API calls weren't possible from this browser. |
| Org roles in depth | Owner, admin, instructor and mentor were each signed in and checked (H12, H13, M32), but none can reach an org admin, teaching or mentoring area, so batches, member invites, role changes, audit log, assessment results and publishing couldn't be exercised. Retest once H12 and H13 are fixed. |
| MCP write tools (`apply`, `delete`, `bm_write`) | The connector is signed in to Nayan's real account, so only read calls were made. |
| MCP setup page `/mcp` | robots.txt blocks fetchers from `/mcp`, so the public setup page wasn't read. |
| Payments, checkout, refunds | No real purchases on production, by the ground rules. |
| Sign-up, password reset, email verification | Would create accounts or send email to an unreachable `example.com` address. |
| Submitting a review | Public post on the live site. |
| Download my data, Delete my account, AI processing toggle | Destructive or changes account processing. |
| Staff actions: maintenance mode, site banner, pricing edits, flags, job Retry/Pause, labset import, user/org suspend or delete, email resend | Each affects every real user. |
| Archive course | Scope unclear (may archive for everyone). |
| People and Orgs details | Viewed lists only; no real users' personal data copied into notes. |
| Revision skill download | Browser download not reachable. |
| Performance | Observed timings only (no Lighthouse). |

## 7. QA-TEST data cleanup

| Item | Status |
|---|---|
| SQL Mastery enrolment and lesson progress | Removed (unenrolled; progress deleted) |
| Lesson 1 "complete" mark | Removed |
| SQL sandbox table `qa_test_tbl` | Removed (reset) |
| What's new draft "QA-TEST draft entry…" (never published) | Deleted |
| Skill "QA-TEST SQL" | Removed |
| Nominee | Removed |
| Public profile | Back to OFF |
| Email recaps | Left OFF (were ON by default) |
| Notes | None saved (save always failed) |
| Review | Never submitted |
| Profile bio "QA-TEST bio", role "QA-TEST", handle "qa-test-user" | **Still set.** The site won't clear these fields (bug M3). |
| Preferences (Intermediate, Backend, Mixed, 6 h) | Left set; harmless |
| 4 knowledge-check answers | Still recorded; there is no way to delete them in the UI |
| QA Test as learner: question with concept "QA-TEST SQL", 1 practice attempt, 1 note | **Still there.** No delete in the UI (M30). |
| QA Test as learner: diary to-do and its journal entry | To-do ticked; **can't be deleted** (M30). Diary goal and entry removed. |
| QA learner: Git enrolment, lesson 1 complete (+100 XP), 3 knowledge-check answers on lesson 2 | Still there. Unenrol from the Git course page to clear progress (needs one more QA learner sign-in). |
| QA learner: 1 quiz attempt (17%) and its survey prompts (skipped) | Still recorded; no delete in the UI |
| QA learner: email recaps | Left OFF |
| QA learner: notes | None saved (H4) |
| QA learner: first-time setup answers (goal "Build a side project", level "Intermediate") | Saved on Dec 13 when a sign-in meant for the owner landed on QA learner. Harmless; change in Preferences if needed. |
| Owner, admin, instructor, mentor: updated terms | Accepted by you on each account. |
| Org "QA-TEST Org" on `/org/create` | Typed only, **not created**. |
| Course "QA-TEST Course…" | Not created (save failed, H13). |
| Mentor booking | Dialog opened and closed; nothing booked or sent. |

So **not all QA-TEST data is gone**: three profile fields and four quiz answers remain on the test account because the app gives no way to remove them. Deleting the test account (or fixing M3) would clear them.

Also: one extra sign-in form I opened for you expired unanswered. It did nothing; the account was already signed in.

## 8. Learner pass

**Setup.** You removed QA Test's Platform owner role, so I tested it as a learner first, then signed in as **QA learner** (`qa.learner@example.com`), which you set up. You accepted the site terms yourself on first sign-in.

**What a learner can do end to end (QA learner, Git course):** browse 11 free courses, enrol (double-click safe), read lessons, answer knowledge checks, mark lessons complete (+100 XP), take a section quiz and see a reviewed result, and see progress on the dashboard and profile.

**Where a learner gets stuck:**

| Step | Result | Bug |
|---|---|---|
| Find anything after sign-in | Header navigation is empty; only the dashboard cards and Ctrl K | H8 |
| Lab module | Launch Lab: "insufficient permissions"; module can't be completed | H11 |
| Save a lesson note | "Something went wrong." every time | H4 |
| Learning, Diary, Paths, Captures, Labs | 404 for QA learner (Learning, Diary, Paths worked for QA Test) | H1 |
| Section quiz | Camera, mic and fullscreen required for a 6-question quiz | M26 |
| After the quiz | Back arrow and breadcrumb lead to a 404; two survey pop-ups; assessments list says none assigned | M27, M28, L40 |
| Email recap pop-up | Keeps returning until you accept or turn both switches off | M1 |
| Double-click Mark as Complete | Undoes itself | M14 |
| Diary and Learning (QA Test) | No delete for to-dos, journal entries or questions; concept picker gives no hint | M29, M30, M31 |

**Checks that passed:** staff pages redirect a learner to the dashboard; one learner can't open another's Learning question; quiz submit is double-click safe and warns about blank answers; the result review explains each answer; the lesson reads well at 500px.

## 9. UI/UX and usability feedback

Grouped by page, from the learner's point of view, with one suggested fix each. Staff console feedback is in section 4.

### Learner

| Page | What feels wrong | Suggested fix |
|---|---|---|
| Every page (header) | No navigation; learners can't see what the product offers. | Show Dashboard, Courses, Paths, Learning, Diary, Assessments in the header and the mobile Menu. |
| Dashboard | Only the current course; nothing about Paths, Learning or Diary. | Add small cards for "Review due", "Today's diary" and "Your path" once those pages work. |
| Course catalog | Thumbnails broken; "1 reviews"; stray "1" badge; lessons vs modules wording. | Fix images, plurals and one word ("lessons") everywhere. |
| Course page | Tab title is the slug; FAQ empty; "includes" list skips labs; 100-group curricula are hard to scan. | Use the course title; hide empty FAQ; count labs; group 100 Days into its 10 blocks. |
| Enrol → email recap pop-up | Opt-out by default and it keeps coming back. | Both switches off by default; remember "Not now" for 30 days. |
| Lesson | Mark as Complete silently disabled; double click undoes it; notes fail; whole article is one button for screen readers. | Hint "Answer the checks to finish"; disable while saving; fix notes; drop the wrapping button. |
| Knowledge check | Wrong answers get no explanation; stale "Incorrect"; after reload the score shows but answers vanish. | Show the explanation after a wrong try too; clear the message on change; restore the chosen answer. |
| Lab module | Launch refused; duration and "Reading" tag wrong. | Fix the permission; show the real lab length and a "Lab" tag; explain limits before launch. |
| Section quiz | Full proctoring for a practice quiz. | Proctor only graded exams; make section quizzes open-book, no camera. |
| Quiz result | Back leads to 404; two surveys; not linked from Assessments. | Back to the course; one optional survey; list attempts on Assessments. |
| Learning (QA Test) | Empty concept picker; silent Save; Mastery 0% after 60%; Questions vs Notebook names. | Placeholder "Type a new concept"; inline errors; explain how mastery grows; one name. |
| Diary (QA Test) | No header; no delete; no "Saved" confirmation. | Normal app header; delete with undo; show "Saved". |
| Profile | Failed quiz counted as "Solved"; "Recent AC" jargon; two page headings. | Count only passed items; say "Recent activity"; one h1. |
| Billing | Prices with no period; "Upgrade" labels that do nothing; internal feature names. | "/month", disabled buttons that say "Coming soon", plain feature names. |
| 404 page | Shown for real features. | For gated features show "Not on your plan / not enabled for your account" with a way back. |

### Owner (QA owner)

| Page | What feels wrong | Suggested fix |
|---|---|---|
| First sign-in | Terms page, then a learner onboarding ("What's your goal?") with nothing about running an org. | For owners, ask for the org name and first invites instead. |
| Dashboard and header | Same learner view: empty nav, "Pick your first course". No sign of the org. | Show the org name, member count and links to Members, Batches, Settings. |
| `/org/settings` | 404 inside a page titled "Organisation Settings". | Show the settings, or "You aren't an owner of any org yet" with Create organization. |
| `/org/create` | Stale slug error, wrong domain in the preview, no way back. | Clear errors as fields become valid; show the real URL; add the normal header. |
| Profile | Shows coding stats (Solved, streak) but not the person's role or org. | Show "Owner · <org>" under the name. |

### Admin (QA admin)

The admin sees exactly what the owner sees (H12), so the owner table applies. One more:

| Page | What feels wrong | Suggested fix |
|---|---|---|
| Header avatar | Initials read "QA" for "QA admin", the same as any "QA …" name, so you can't tell accounts apart when switching. | Use first and last initials ("QA" → "QA" only when there is one word) or show the role beside the avatar. |

### Instructor (QA instructor)

| Page | What feels wrong | Suggested fix |
|---|---|---|
| Dashboard and header | Learner view; no "Teach" or "My courses as instructor" entry. | Add "Teach" to the nav with drafts, published courses and batches. |
| `/courses/new` | Reachable only by URL; Create fails with "insufficient permissions" after filling the form. | Check the permission before showing the editor, and keep the typed work if saving fails. |
| `/courses/new` Settings tab | Clear draft/publish choice and helpful explanations. Good. | Keep; add "Preview as student". |
| Validation | Title error only as a toast. | Show it under the field and move focus there. |

### Mentor (QA mentor)

| Page | What feels wrong | Suggested fix |
|---|---|---|
| Dashboard and header | Learner view; nothing about mentees or sessions. | Add "Mentoring" to the nav with today's sessions and new requests. |
| `/mentors` | Mentor sees themselves under "Find a mentor" and "No mentor yet, enroll first". | Hide your own card; for mentors, swap this page for "Your mentees". |
| Own mentor profile | "Book a session" and "Message mentor" with yourself; no Edit profile. | Show "Edit profile" and "Set availability" instead. |
| Booking dialog | Two weeks of days, all "no availability", with no hint why. | Hide days with no slots, or say "This mentor hasn't opened any slots yet". |
| `/mentoring` | Redirects to a 404 called "Teams"/"Groups". | Point it at Conversations, or build the mentor home here. |
| Conversations | Copy speaks to learners ("message a mentor"). | Role-aware empty state: "Mentees who message you will show here". | I'll add a table for each role here once you enter each account's password in the secure form.


## 7. Course walk-through as QA learner (13 Dec)

All 11 courses in the catalogue are free, so nothing reached a checkout and nothing was paid. New findings, filed in lms as #665 to #674:

| ID | Severity | Finding | Issue |
|---|---|---|---|
| N1 | Medium | Linux lab text reveals the graded answer (RISTRETTO) | #665 |
| N2 | Medium | Outline "Mark as done" skips the knowledge-check gate | #666 |
| N3 | Low | "In progress" dialog promises a pause option that isn't there | #667 |
| N4 | Low | Unenrol shows old progress, then jumps to Browse | #668 |
| N5 | Medium | 45-day bootcamp holds what looks like a personal 100-day plan | #669 |
| N6 | Medium | Lesson points to internal file 02-code.md | #670 |
| N7 | Low | "Hinglish version" promised, picker says "Hindi (Latin)" | #671 |
| N8 | Low | Language picker options hidden from screen readers | #672 |
| N9 | Low | 100 Days of DevOps: 120 flat sections, no day numbers or blocks | #673 |
| N10 | Low | "Running code is disabled" icon on every plain code block | #674 |

Comments with new evidence added to #572 (H11 labs), #647 (L44 labs promised), #644 (L41 durations), #616 (L13 breadcrumbs) and #630 (L27 wording). The Hinglish (Hindi Latin) toggle itself works.

### Second pass: doing the exercises (13 Dec)

Filed in lms as #675 to #701. #682 and #702 were duplicates of #670 and #672 and are closed.

| ID | Severity | Finding | Issue |
|---|---|---|---|
| N39 | Critical | 100 Days of DevOps: Day 1 only completes through its lab, the lab fails ("insufficient permissions"), so 139 of 140 modules and all 20 tests stay locked | #675 |
| N16 | High | Python Coding Challenges: "Couldn't load the problems" | #676 |
| N22 | High | Kubernetes lessons can't complete because of an embedded lab learners can't launch | #677 |
| N31 | High | Interview Prep System Design case studies are empty but can be marked complete | #678 |
| N24 | Medium | Outline lab toggle gives +100 XP, repeatable | #679 |
| N29 | Medium | Lesson article inside an unnamed role="button" (a11y) | #680 |
| N32 | Medium | My notes save fails, note lost | #681 |
| N37 | Medium | Practice quizzes demand camera proctoring and fullscreen | #683 |
| N38 | Medium | Quiz review cites shuffled option numbers; hides chosen and correct answers | #684 |
| N15 | Medium | Progress ring and sidebar don't update after Mark as Complete | #685 |
| N14 | Low | "Leave site?" prompt with nothing unsaved | #686 |
| N25 | Low | Linux lab reveals Task 3 answer; labs typed as Reading | #687 |
| N28 | Low | Kubernetes Test 1 covers later topics; 42 vs 50 min | #688 |
| N11 | Low | Raw backticks in checks and quiz text | #689 |
| N12 | Low | No hint on wrong answers; no SQL expected-vs-actual | #690 |
| N17 | Low | Long readings complete instantly | #691 |
| N18 | Low | Correct quiz option is usually the longest | #692 |
| N19 | Low | Review headings truncated; no link back to course | #693 |
| N20 | Low | Two feedback dialogs; focus on 1 star | #694 |
| N21 | Low | Inconsistent durations | #695 |
| N23 | Low | Production Debugging outline duplicate heading | #696 |
| N26 | Low | XP only in toasts; /achievements is 404 | #697 |
| N30 | Low | Java scratch compiler messages and file name | #698 |
| N33 | Low | Checked answers not restored after reload | #699 |
| N34 | Low | Copy nits across courses | #700 |
| N36 | Low | Self-check lists have no answers | #701 |

**Coverage, honestly stated.** The catalogue has about 954 modules. I did not do all of them. In each of the 11 courses I read and did the first lesson (or the first one that opens), answered every knowledge check and ran every code box in it, and took one quiz or test where one was open:

| Course | What I did | Result |
|---|---|---|
| SQL Mastery | Lessons 1 to 4, all exercises | All correct, completed |
| Advanced Python | Lesson 1 (6/6 checks); Coding Challenges | Completed; challenges fail to load |
| Git | Lesson 1; section quiz | Completed; quiz 12/12; lab blocked |
| Production Debugging | Lesson 1; lab | Lab blocked |
| Linux | Lesson 1; quiz | Completed; quiz 16/16; lab blocked |
| Fast Kubernetes | Lesson 1 (14/14 checks); Test 1 | Lesson can't complete (lab); test 25/25 |
| Java Mastery | Lesson 1 (3 code boxes, 3/3 checks) | Completed |
| Interview Prep | How to Use (6/6); System Design case studies; notes | Completed; case studies empty; notes fail |
| Engineering Playbook | JWT lesson read fully, in Hindi (Latin) too | Completed |
| Docker | Lesson 1; section 1 quiz (one answer wrong on purpose) | Completed; quiz 88% passed |
| 100 Days of DevOps | Day 1 (3/3 checks); Launch Lab | Day 1 can't complete; rest of course locked |

Every lab in every course is blocked for learners (#572), so no lab task could be done anywhere. Most later modules in DevOps and Kubernetes are locked behind those labs. No payment, terms box or message to real users came up. No code was changed.

### Enrolments (kept)

QA learner (qa.learner@example.com) is enrolled in all 11 courses: sql-mastery, production-debugging, git, linux, fast-kubernetes, java-mastery, interview-prep-45, engineering-playbook, docker, advanced-python-interview, 100-days-of-devops. Production Debugging has 1 lesson marked complete. The "don't show this again" box on the in-progress dialog was ticked for this account. Nayan chose to keep all 11 enrolments on 13 Dec, so they are not being removed. No code was changed.
