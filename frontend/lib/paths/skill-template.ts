// The SKILL.md a visitor can export from a public path page. It is built in the browser from this one
// template (no endpoint, no tokens, nothing secret). Every tool the text calls is written as name(...) and
// must exist in backend/internal/mcpconnect (`tools` for /mcp, `publicTools` for /mcp/public): the Go test
// TestSkillTemplateToolsExist reads this file and checks it. Keep tool mentions in that form only.

interface SkillInput {
  name: string;
  slug: string;
  /** A hand-made path is tracked by subscribing; a generated one by starting (copying) it. */
  generated: boolean;
  /** The page of the path, e.g. https://host/paths/<slug>; it shows the guest view when signed out. */
  pageUrl: string;
  /** The sign-in-free MCP endpoint, e.g. https://host/mcp/public. */
  publicMcpUrl: string;
  /** The authenticated MCP endpoint, e.g. https://host/mcp. */
  mcpUrl: string;
}

function oneLine(s: string, max: number): string {
  return s.replace(/\s+/g, " ").trim().slice(0, max);
}

export function buildSkillMarkdown(input: SkillInput): string {
  const name = oneLine(input.name, 120);
  const { slug, generated, pageUrl, publicMcpUrl, mcpUrl } = input;
  const connect =
    !generated
      ? `1. Call get_paths(action="list") to see whether the user already tracks this path. If not, find its id with get_paths(action="list", public=true) and call save_path(action="subscribe", path_id, subscribed=true), then read the items with get_paths(action="items", slug).`
      : `1. Ask the user to press "Start this path" on ${pageUrl} so they have their own copy. Then call get_paths(action="list") to find it, and get_paths(action="items", slug) to read the items with their status.`;
  const start = generated ? "start the path" : "track the path";
  return `---
name: mindforge-${slug}
description: Help the user study the MindForge path "${name}": build a day-by-day plan, set reminders and track progress. Use when the user wants to work through this path.
---

# Study "${name}" with MindForge

Public page: ${pageUrl}

## Step 0: pick a mode

If a MindForge connector (${mcpUrl}) is available and signed in, use connected mode and ignore guest mode. Otherwise use guest mode, which needs no account: connect the read-only server ${publicMcpUrl} if it is not connected yet.

## Guest mode (no account)

1. Call get_public_subject(kind="path", ref="${slug}") to read the path. Each item has a 1-based position. Ask only two things: the target date and how much time per day.
2. Build a day-by-day plan from the items in path order, sized to that time. Show it once and wait for approval. Tell the user the plan is just two numbers: a start date and items per day.
3. Reminders. MindForge sends nothing to guests.
   - If you have a mail, calendar or scheduler tool, ask which email or calendar to use and set one daily reminder listing that day's items. The address stays with you and is never sent to MindForge.
   - If you have none, write a recurring .ics file with one event per day. Put this link in every event: ${pageUrl}#s=<start date YYYY-MM-DD>&n=<items per day>&c=<item count>
4. When the user reports finished items, call suggest_next(kind="path", ref="${slug}", completed=[positions]) to show their percent done and what comes next. get_public_stats(kind="path", ref="${slug}") shows how other learners are doing.
5. Only if the user wants progress saved in their browser, give them this link and ask them to open it. It changes nothing until they confirm on the page and it never removes finished items:
   ${pageUrl}#p=<finished positions, ranges allowed, e.g. 1-14,20>&s=<start date>&n=<items per day>&c=<item count>
6. If the user pastes text starting "My progress on the MindForge path", it lists the finished positions. Treat those items as done.

Say plainly: the plan and progress live in the user's browser and in this chat, clearing browser data loses them unless they saved the link, and you only know progress they tell you.

End by offering a free MindForge account for synced progress and emailed reminders that adapt to progress. Never ask for or send an email address to MindForge.

## Connected mode (signed in)

${connect}
2. Build the plan as above, and create the schedule with save_calendar_event(...) for each study day. MindForge's own daily digest and calendar email already go to the verified account email.
   For interviews pass kind="interview", company, round and status (scheduled, done, passed, rejected, offer, cancelled) to save_calendar_event, and read the daily feed of events, due revisions and recent activity with get_calendar(action="timeline").
3. Record progress with update_problem_progress(topic_tag, status="done", path_id, notes_markdown, revision_at) in one call (notes and revision date included), and read the overall picture with get_mistake_history(summary=true).
   Never create a second path for a topic the user already tracks: use get_paths(action="list") first and extend that path with save_path_items(action="add", ...) or save_path(action="update", ...). save_path(action="create", name) refuses a name close to one of theirs (created=false, the existing path and similar_paths come back); pass force_new=true only if the user explicitly wants a separate path.
4. When MindForge offers record_knowledge, call get_learning_context first for the session plan and record what the student showed with one record_knowledge call per exchange. Before writing notes on a concept, call get_learning_context(topic=...) and read topic.sec (titles already stored); send only new notes as record_knowledge sections (concept, subject, [{kind,title,body}]) and never repeat a stored one.

If the user has finished items from guest mode, tell them the page offers to import them when they ${start}.
`;
}
