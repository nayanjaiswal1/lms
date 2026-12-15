# SadhakLab (MindForge): user flows found during QA

Site: https://sadhaklab.in/ · Tested 12 and 13 Dec 2026 with QA test accounts only (all `@example.com`).
Companion files: `REPORT.md` (all findings by severity), `SITEMAP.md` (every route), issues in `nayanjaiswal1/lms` with the label `qa`.

Each flow lists its steps, a status, where it breaks and the lms issue numbers.

**Status key:** ✅ works end to end · ⚠️ works with problems · ❌ blocked (the user can't finish) · ⏸ not tested (reason given)

## Summary

| Role | Flows | ✅ | ⚠️ | ❌ | ⏸ |
|---|---|---|---|---|---|
| Visitor (signed out) | 8 | 1 | 5 | 0 | 2 |
| Learner | 24 | 2 | 14 | 7 | 1 |
| Platform staff (owner) | 10 | 1 | 7 | 1 | 1 |
| Org owner / admin | 4 | 0 | 1 | 3 | 0 |
| Instructor | 2 | 0 | 0 | 2 | 0 |
| Mentor | 4 | 0 | 2 | 2 | 0 |
| MCP connector | 6 | 1 | 4 | 0 | 1 |

The biggest blockers: labs can't be launched by any learner (#572), which locks the whole 100 Days of DevOps course (#675); org, teaching and mentoring tools aren't reachable for those roles (#652, #654, #656); and several learner sections are 404 (#562).

---

## 1. Visitor (signed out)

### V1. Land on the home page and explore ⚠️
1. Open `/`.
2. Switch Individuals / Organizations; scroll course cards, paths, FAQ.
3. Click Start free or Log in.

Breaks: course cards below the fold stay blank until scrolled (#615). Home says 3 courses, signed-in catalog has 11 (#589). Footer says "not commercial" while plans are sold (#581). Dev build string in the footer (#622, #642). Slow first paint, 4 to 7 s (#593).

### V2. Organizations landing ⚠️
1. Open `/org`. 2. Read pricing and the role matrix.

Breaks: matrix cells are unlabeled images; planned features marketed as available (#613). Pro "Most popular" with no buy button (#580); certificates and other plan features listed as included (#614).

### V3. Demo tour ⚠️
1. Log in page → Try the demo → `/demo/tour` ("Alex").
2. Click a course card.

Breaks: cards leave the demo for real course pages and the demo banner is lost (#591); account switching is described as needing no password (#596).

### V4. Public catalog and lesson preview ⚠️
1. Open `/courses`. 2. Filter by level, tags, price, duration. 3. Open a lesson.

Breaks: thumbnails broken (#604); price range accepts min > max, no currency (#605); "1 reviews" (#631); course overview needs sign-in while its lessons are public (#590).

### V5. Paths (problem lists) ⚠️
1. Open `/paths`. 2. Open a path such as `neetcode-150`. 3. Tick rows.

Breaks: counts don't match names (NeetCode 150 has 145) (#606); row checkboxes all named "To do" (#607); signed-in users get 404 (#562).

### V6. Sign in ✅ (with a security problem)
1. `/login` → email + password → Turnstile → `/dashboard`. `?next=` is kept.

Breaks: Turnstile uses Cloudflare's test key in production, so it blocks no bots (#560, Critical). GitHub button looks disabled with no reason (#610). Every sign-in records an internal IP (#570).

### V7. Sign up ⏸
`/register` → age box → terms box → Google/GitHub/email. Not submitted (would create a real account). Seen: age box has no accessible name and gates the social buttons (#595).

### V8. Forgot password ⏸
`/forgot-password` → email. Not submitted (would send mail).

Also: legal pages and `/contact` have no header or way back (#611); refund policy covers courses only (#612).

---

## 2. Learner

Tested as QA learner (and QA Test after its staff role was removed).

### L1. First sign-in and onboarding ⚠️
1. Sign in → `/legal/accept` (terms, accepted by Nayan).
2. "What's your goal?" setup → dashboard.
3. Email recap pop-up appears.

Breaks: recap switches default ON and the pop-up returns after "Not now" (#573). Double "Loading" screen (#618).

### L2. Find your way around ❌
1. After sign-in, look for navigation.

Breaks: header nav is empty for learners; only dashboard cards and Ctrl K (#569). Ctrl K search finds almost nothing (#620).

### L3. Browse and enrol ✅
1. `/courses/browse` (11 courses) → open a course → Enroll.
2. "Enrolling…" guard stops double clicks.

Minor: tab title and breadcrumbs from slugs (#616, #617); "solved" wording for readings (#630); "courses in progress" dialog promises a pause option that isn't there (#667).

### L4. Read a lesson ⚠️
1. Open a lesson from the outline or Resume.
2. Read; use the sidebar, contents and search.
3. Switch language to Hindi (Latin) (Engineering Playbook).

Breaks: whole article inside a button / unnamed role="button" (#568, #680); "Leave site?" prompt with nothing unsaved (#686); lock icon on the lesson being read (#608); internal file `02-code.md` referenced (#670); language options hidden from screen readers (#672); "Hinglish" vs "Hindi (Latin)" (#671); personal-practice text and a typo in a public course (#609); nested `<main>` and no skip link (#641); copy-code icon covers the first line (#646); "Running code is disabled" icon on plain snippets (#674). The translation itself works.

### L5. Answer knowledge checks ⚠️
1. Pick an option → Check answer → Correct + explanation, or "Incorrect, try again".

Breaks: no hint on a wrong answer (#645, #690); raw backticks (#689); answers not restored after reload (#632, #699); correct option usually the longest (#692).

### L6. Mark a lesson complete ⚠️
1. Answer all checks → Mark as Complete → Completed, +XP.

Breaks: button disabled with no hint why (#587); double click undoes it (#586); progress ring and sidebar don't update until you navigate (#685); long readings complete instantly (#691); outline lets you mark readings done without opening them (#666).

### L7. SQL sandbox ✅
1. SQL Mastery lesson → edit query → Run SQL → rows.
2. Reset query and database.

Minor: no expected-vs-actual on wrong output (#690).

### L8. Java code boxes ⚠️
1. Java Mastery lesson 1 → edit → Run → output.

Breaks: empty run prints raw "code is required."; file named `file0.code.java` (#698).

### L9. Python coding challenges ❌
1. Advanced Python → Coding Challenges.

Breaks: "Couldn't load the problems" (#676).

### L10. Launch a lab ❌
1. Any lab module → Launch Lab.

Breaks: toast "insufficient permissions" for every learner (#572, High). Lab page shows a graded answer (#665, #687). Labs labelled "Reading" and durations wrong (#644, #647, #687). Lab start p95 is 91 s (#594).

### L11. Lab-gated lessons (Kubernetes) ❌
1. Fast Kubernetes lesson 1 → all 14 checks correct → Mark as Complete.

Breaks: locked until the embedded lab is done, and the lab can't start (#677).

### L12. 100 Days of DevOps ❌
1. Enrol → Day 1 → read, 3/3 checks correct → Launch Lab.

Breaks: lab fails, so Day 1 never completes; Days 2 to 100 and all 20 tests stay locked. 1 of 140 modules is reachable (#675, Critical). Outline is 120 flat sections (#673).

### L13. Outline "Mark Lab as done" toggle ⚠️
1. Course outline → tick a lab as done.

Breaks: gives +100 XP without doing the lab, and can be repeated (#679).

### L14. Take a section quiz ⚠️
1. Start Assessment → setup page (camera, mic "Required") → Enter Fullscreen & Begin.
2. One question per page → Submit → confirm.

Breaks: full proctoring for short practice quizzes (#598, #683). Kubernetes Test 1 asks about later topics (#688). Worked: blank-answer warning, double-click-safe submit.

### L15. Quiz result and review ⚠️
1. Result page: score, XP, per-question review.
2. Two feedback dialogs.
3. Back / breadcrumb.

Breaks: explanations cite "option 1/3/4" though options were shuffled; chosen and correct answers not shown (#684); headings truncated, no link back to course (#693); two dialogs, focus on 1 star (#643, #694); back arrow and breadcrumb go to a 404 (#599).

### L16. My assessments ⚠️
1. `/assessments`.

Breaks: stats say 1 completed while the list says none assigned (#600).

### L17. Save a lesson note ❌
1. My notes → type → Save.

Breaks: "Something went wrong." every time; note lost after reload (#565, #681).

### L18. Interview Prep course ⚠️
1. "How to Use" lesson → 6/6 checks → complete.
2. System Design case studies.

Breaks: case studies say "not available yet" but can be marked complete (#678); contains what looks like a personal 100-day plan (#669); "45-Day" with 261 hours (#700).

### L19. Learning, Diary, Paths, Captures, Labs sections ❌
1. Open `/learning`, `/diary`, `/paths`, `/captures`, `/labs`.

Breaks: 404 for QA learner (#562). For QA Test as learner, Learning and Diary worked, with problems: empty concept picker (#601); no delete for questions, to-dos, entries (#602); Diary has no header (#603); mastery stays 0% after 60% (#648); naming mismatch (#649); no "Saved" confirmation (#650). The 404 page's "Back to home" goes to `/last-visited/reset` (#619).

### L20. Profile ⚠️
1. `/settings/profile` → Edit → name, bio, role, handle, skills, social links → Save.

Breaks: social links clear on save and aren't stored (#566); blank-space name accepted (#567); fields can't be cleared (#575); handle allows spaces and "!!" (#576); failed quiz counted as "Solved" (#621); initials and toast (#623); skill suggestions (#624); "0 Coming soon" in lifetime stats (#629).

### L21. Public profile and privacy ⚠️
1. `/settings/privacy` → Public profile ON → Save → `/u/<handle>`.
2. Nominee → Save.

Breaks: "View public profile" shown while private (#577); switch flips back until reload (#625); nominee accepts "not-an-email" (#578). Not tested: export, delete account, AI processing toggle.

### L22. Preferences ⚠️
1. `/settings/preferences` → selects, weekly goal → autosave.

Breaks: time zone defaults to UTC (#592); weekly goal shows "– h" (#626); "section below" with nothing below (#627).

### L23. Billing / plans ⚠️
1. `/billing`.

Breaks: "Current" plan says "Coming soon", no billing period (#579, #651); internal feature names (#628). Nothing pressed.

### L24. Write a course review ⏸
Not submitted (public post). Seen: picking a star pre-fills review text (#588).

Also: XP only in toasts, `/achievements` 404 (#697); durations disagree across pages (#695); copy nits (#700); Production Debugging outline duplicate heading (#696); self-check lists have no answers (#701); unenrol shows old progress then jumps to Browse (#668).

---

## 3. Platform staff (Platform owner role, as QA Test before demotion)

### S1. Staff console overview ⚠️
1. `/platform` → tickets, signups, jobs, backups.

Breaks: "Last backup: never", "Last restore drill: never" (#561, Critical); numbers disagree between pages (#574); menu items hidden under the search box (#585); staff see only staff menus, learner routes 404 (#569, #562); mixed date formats (#636); a second unlabeled severity combobox (#639); "1 active learners" (#640).

### S2. Find and manage a user ⚠️
1. `/platform/users` → search → open a user.

Breaks: the test account itself was Platform owner (#559, Critical, fixed by Nayan in the database); no UI way to remove the owner role (#597). Search input was safe.

### S3. Organizations ❌
1. `/platform/orgs` → open an org.

Breaks: crashes to "Something went wrong" (React #441) (#571).

### S4. What's new entries ⚠️
1. New entry → fill → Save (QA-TEST draft, then deleted).

Breaks: "Published" defaults ON (#582); CTA link accepts `javascript:` (#583).

### S5. Email log ⚠️
1. `/platform/email`.

Breaks: every recipient shows "[email protected]" (Cloudflare obfuscation) (#584); subject and category run together (#635).

### S6. Payments and webhooks ⚠️
1. `/platform/payments` → search; webhooks; revenue.

Breaks: "No purchases match" with no filter, no current tab marker (#638). Nothing replayed.

### S7. Jobs and AI usage ⚠️
1. `/platform/jobs`, `/platform/ai-usage`.

Breaks: 21 of 21 AI calls failed (#563); 50+ dead jobs (#564); org quota "0 / 0" (#637); raw env var names (#633, #634).

### S8. Security (staff) ✅
2FA required for staff; staff can't change their own or other owners' accounts.

### S9. Site status, pricing, feature flags, labset import ⏸
Not pressed: each would affect every real user.

### S10. Sign-in records ⚠️
Breaks: every sign-in logged from an internal IP and device "node" (#570).

---

## 4. Org owner and admin (QA owner, QA admin)

Owner and admin saw exactly the same thing.

### O1. First sign-in ⚠️
1. Terms (accepted by Nayan) → learner onboarding ("What's your goal?") → learner dashboard.

Breaks: nothing about running an org; header shows the learner view (#652).

### O2. Open org settings ❌
1. `/org/settings`.

Breaks: 404 inside a page titled "Organisation Settings" (#652).

### O3. Create an organization ❌ (stopped on purpose)
1. `/org/create` → name "QA-TEST Org" → slug.

Breaks: stale slug error and wrong domain in the preview (#653). Not submitted, to avoid creating a real org.

### O4. Members, batches, invites, roles, audit log ❌
No page or link reachable for owner or admin (#652). Not testable.

---

## 5. Instructor (QA instructor)

### I1. Find a way to teach ❌
Dashboard and header show the learner view; no "Teach" entry. `/courses/new` reachable only by typing the URL (#654).

### I2. Create a draft course ❌
1. `/courses/new` → title, description, settings (draft) → Create.

Breaks: "insufficient permissions" after filling the form (#654); title error only as a toast (#655). The Settings tab itself is clear.

---

## 6. Mentor (QA mentor)

### M1. Mentor home ❌
1. `/mentoring`.

Breaks: redirects to a 404 called "Teams"/"Groups" (#656).

### M2. Find a mentor / own profile ⚠️
1. `/mentors` → open own card.

Breaks: mentor appears in "Find a mentor" and is offered "Book a session" and "Message mentor" with themselves; no Edit profile (#656).

### M3. Book a session ❌
1. Book a session → pick a day.

Breaks: two weeks of days, all "no availability", with no reason; mentor can't publish availability (#656). Closed without booking.

### M4. Conversations ⚠️
1. `/mentoring/conversations`.

Loads, but the empty state speaks to learners (#656).

---

## 7. MCP connectors

Read-only calls only, because the connector is signed in to Nayan's real account.

### C1. Start a session: `get_learning_context` ⚠️
Returns targets, today's plan, learner stats. Breaks: paused paths still show as today's work (#659); a recurring-error signature is the student's own instruction (#662).

### C2. Read actions: `get` (courses, paths, today, questions_overview, revisions_due, mistakes, help) ⚠️
Breaks: errors come back as raw internal strings (#657); numbers don't add up in questions_overview (#660); enrolled course reports `enrollment_count: 0` (#663); unknown arguments silently accepted (#664).

### C3. Notebook data ⚠️
Breaks: duplicate notes the organiser didn't catch (#661).

### C4. Write schema: `apply` op `knowledge` ⚠️
Breaks (from the schema, not called): `level` capped at 4 while the description says 0 to 5 (#658).

### C5. Basic Memory: `bm_project_list` ✅
Works; one project, "main".

### C6. Writes: `apply`, `delete`, `bm_write`, and the `/mcp` setup page ⏸
Not called (real account). `/mcp` is blocked to fetchers by robots.txt.

---

## 8. What blocks the most, in fix order

1. **Labs for learners** (#572): unblocks L10, L11, L12 (#675, #677) and every lab in 11 courses.
2. **Learner navigation and 404 sections** (#569, #562): unblocks L2, L19.
3. **Notes save** (#565, #681).
4. **Org, instructor and mentor permissions** (#652, #654, #656): unblocks all of sections 4, 5 and 6.
5. **Production safety** (#560 Turnstile test key, #561 backups).

No code was changed during testing. The QA learner stays enrolled in all 11 courses.
