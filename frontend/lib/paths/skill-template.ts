interface SkillInput {
  name: string;
  slug: string;
  generated: boolean;
  pageUrl: string;
  publicMcpUrl: string;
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
      ? `1. Call get(action="paths") to see whether the user already tracks this path. If not, find its id with get(action="paths", public=true) and call apply with op path_subscribe (path_id, subscribed=true), then read the items with get(action="path_items", slug).`
      : `1. Ask the user to press "Start this path" on ${pageUrl} so they have their own copy. Then call get(action="paths") to find it, and get(action="path_items", slug) to read the items with their status.`;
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
2. Build the plan as above, and create the schedule with one apply call holding a calendar_event op for each study day. MindForge's own daily digest and calendar email already go to the verified account email.
   For interviews pass kind="interview", company, round and status (scheduled, done, passed, rejected, offer, cancelled) in the calendar_event op, and read the daily feed of events, due revisions and recent activity with get(action="timeline").
3. Record progress with apply op problem_progress (topic_tag, status="done", path_id, notes_markdown, revision_at), one op per item in a single apply call, and read the overall picture with get(action="mistakes", summary=true).
   Never create a second path for a topic the user already tracks: use get(action="paths") first and extend that path with apply op path_items_add or path_update. The path_create op refuses a name close to one of theirs (created=false, the existing path and similar_paths come back); pass force_new=true only if the user explicitly wants a separate path.
4. Call get_learning_context once at the start for the session plan. Before writing notes on a concept, call get_learning_context(topic=...) and read topic.sec (titles already stored). At the end save everything the student showed in one apply call (knowledge ops with only new sections); repeated ops in one call are skipped.

If the user has finished items from guest mode, tell them the page offers to import them when they ${start}.
`;
}
