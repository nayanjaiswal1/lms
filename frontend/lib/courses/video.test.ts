import { describe, expect, it } from "vite-plus/test";
import { createWatchTracker, needsNewUrl, resumeFrom } from "@/lib/courses/video";

describe("createWatchTracker", () => {
  it("counts only playing time and keeps the furthest point across a seek back", () => {
    const t = createWatchTracker(0);
    t.tick(0, 0, true);
    t.tick(1000, 1, true);
    t.tick(2000, 2, false);
    t.tick(60_000, 2, true);
    t.tick(61_000, 1, true);
    expect(t.take()).toEqual({ watched_seconds: 3, position_seconds: 1, furthest_seconds: 2 });
    expect(t.take()).toBeNull();
  });

  it("does not count a sleeping laptop as watched time", () => {
    const t = createWatchTracker(0);
    t.tick(0, 0, true);
    t.tick(3_600_000, 4, true);
    expect(t.take()?.watched_seconds).toBe(5);
  });

  it("does not credit a jump to the end while paused", () => {
    const t = createWatchTracker(0);
    t.tick(0, 99, false);
    expect(t.take()).toEqual({ watched_seconds: 0, position_seconds: 99, furthest_seconds: 0 });
  });

  it("sends a failed beat again with the next one", () => {
    const t = createWatchTracker(0);
    t.tick(0, 0, true);
    t.tick(2000, 2, true);
    const beat = t.take();
    if (!beat) throw new Error("expected a beat");
    t.giveBack(beat);
    expect(t.take()).toEqual(beat);
  });
});

describe("resumeFrom", () => {
  it("starts again when the saved point is at the end", () => {
    expect(resumeFrom(40, 100)).toBe(40);
    expect(resumeFrom(97, 100)).toBe(0);
    expect(resumeFrom(40, Number.NaN)).toBe(40);
  });
});

describe("needsNewUrl", () => {
  it("asks for a new link before the old one expires", () => {
    const now = Date.parse("2026-01-01T00:00:00Z");
    expect(needsNewUrl("2026-01-01T00:10:00Z", now)).toBe(false);
    expect(needsNewUrl("2026-01-01T00:01:00Z", now)).toBe(true);
  });
});
