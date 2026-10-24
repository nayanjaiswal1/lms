import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";
import { DebouncedSaver, type SendChanges } from "@/lib/debounced-saver";

interface Prefs {
  view: "list" | "table";
  group: "none" | "topic";
}

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

function setup(ok = true) {
  const sent: Partial<Prefs>[] = [];
  const send: SendChanges<Prefs> = async (changes) => {
    sent.push(changes);
    return ok ? { ok } : { ok, error: "nope" };
  };
  return { saver: new DebouncedSaver<Prefs>(send, { delayMs: 400 }), sent };
}

describe("DebouncedSaver", () => {
  it("merges quick changes into one request carrying the last value of each field", async () => {
    const { saver, sent } = setup();
    for (const view of ["table", "list", "table"] as const) saver.queue({ view });
    saver.queue({ group: "topic" });
    await vi.advanceTimersByTimeAsync(400);
    expect(sent).toEqual([{ view: "table", group: "topic" }]);
  });

  it("sends nothing for a value the server already holds, even after changing your mind", async () => {
    const { saver, sent } = setup();
    saver.queue({ view: "list" }, { view: "list" });
    saver.queue({ group: "topic" }, { group: "none" });
    saver.queue({ group: "none" }, { group: "none" });
    await vi.advanceTimersByTimeAsync(400);
    expect(sent).toHaveLength(0);
  });

  it("after a failed save the next change is sent again, whatever it is", async () => {
    const { saver, sent } = setup(false);
    saver.queue({ view: "table" }, { view: "list" });
    await vi.advanceTimersByTimeAsync(400);
    saver.queue({ view: "table" }, { view: "list" });
    await vi.advanceTimersByTimeAsync(400);
    expect(sent).toEqual([{ view: "table" }, { view: "table" }]);
  });
});
