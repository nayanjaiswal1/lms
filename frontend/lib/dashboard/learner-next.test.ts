import { describe, expect, it } from "vite-plus/test";

import { rankNextSteps, weekActivity } from "@/lib/dashboard/learner-next";
import type { NextStepInput } from "@/lib/dashboard/learner-next";

const NOW = Date.parse("2026-10-25T09:00:00Z");
const HOUR = 60 * 60 * 1000;

const empty: NextStepInput = { now: NOW, assessments: [], events: [], dueCards: 0, revisionsDue: 0, courses: [], tracks: [] };

describe("rankNextSteps", () => {
  it("puts a near deadline before reviews and courses, and a far one after them", () => {
    const steps = rankNextSteps({
      ...empty,
      assessments: [
        { id: "far", title: "Far", endsAt: NOW + 10 * 24 * HOUR, href: "/a/far" },
        { id: "near", title: "Near", endsAt: NOW + 20 * HOUR, href: "/a/near" },
        { id: "closed", title: "Closed", endsAt: NOW - HOUR, href: "/a/closed" },
      ],
      dueCards: 3,
      courses: [{ slug: "go", title: "Go", completed: 2, total: 9, href: "/c/go" }],
    });
    expect(steps.map((s) => s.key)).toEqual(["a-near", "review", "c-go", "a-far"]);
    expect(steps[0]).toMatchObject({ urgent: true, why: "Due in 20h" });
    expect(steps[2].why).toBe("Module 3 of 9");
  });

  it("surfaces only events about to start, and skips finished courses", () => {
    const steps = rankNextSteps({
      ...empty,
      events: [
        { id: "soon", title: "Live class", startsAt: NOW + 30 * 60 * 1000, href: "/e/soon" },
        { id: "tomorrow", title: "Later", startsAt: NOW + 26 * HOUR, href: "/e/tomorrow" },
      ],
      courses: [{ slug: "done", title: "Done", completed: 5, total: 5, href: "/c/done" }],
    });
    expect(steps.map((s) => s.key)).toEqual(["e-soon"]);
    expect(steps[0].why).toBe("Starts in 30 min");
  });
});

describe("weekActivity", () => {
  it("keeps the streak alive through today until the day ends", () => {
    const week = weekActivity(new Set(["2026-10-22", "2026-10-23", "2026-10-24"]), "2026-10-25");
    expect(week.streak).toBe(3);
    expect(week.activeCount).toBe(3);
    expect(week.days.map((d) => d.date)).toEqual([
      "2026-10-19", "2026-10-20", "2026-10-21", "2026-10-22", "2026-10-23", "2026-10-24", "2026-10-25",
    ]);
  });

  it("resets after a missed day", () => {
    expect(weekActivity(new Set(["2026-10-22", "2026-10-25"]), "2026-10-25").streak).toBe(1);
    expect(weekActivity(new Set(["2026-10-22"]), "2026-10-25").streak).toBe(0);
  });
});
