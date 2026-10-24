import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";
import { SaveQueue, type SendBatch } from "@/lib/sheets/save-queue";
import type { ProgressUpdate } from "@/lib/sheets/progress-ops";
import type { SheetItem } from "@/lib/server/sheets";

const star = (starred: boolean) => ({ type: "starred", starred }) as const;
const done = { type: "status", status: "done" } as const;

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

function setup(result: { ok: boolean; error?: string } = { ok: true }) {
  const sent: ProgressUpdate[][] = [];
  const send: SendBatch = vi.fn(async (updates) => {
    sent.push(updates);
    return result;
  });
  const onError = vi.fn();
  return { queue: new SaveQueue(send, { delayMs: 500, maxWaitMs: 3000, onError }), sent, send, onError };
}

describe("SaveQueue", () => {
  it("sends a burst of clicks as one request after the quiet time, in order", async () => {
    const { queue, sent } = setup();
    queue.enqueue("a", done);
    queue.enqueue("b", star(true));
    queue.enqueue("a", { type: "review_add" });
    await vi.advanceTimersByTimeAsync(499);
    expect(sent).toHaveLength(0);
    await vi.advanceTimersByTimeAsync(1);
    expect(sent).toEqual([
      [
        { topic_tag: "a", ops: [done, { type: "review_add" }] },
        { topic_tag: "b", ops: [star(true)] },
      ],
    ]);
  });

  it("restarts the quiet time with every change, but never makes the first one wait past the maximum", async () => {
    const { queue, sent } = setup();
    for (let i = 0; i < 10; i++) {
      queue.enqueue("a", star(i % 2 === 0));
      await vi.advanceTimersByTimeAsync(400); // always inside the 500ms quiet time
    }
    expect(sent.length).toBeGreaterThanOrEqual(1); // 4s of clicking: the 3s cap fired
    expect(sent[0]).toHaveLength(1);
  });

  it("collapses repeated simple values but keeps order-dependent ones", async () => {
    const { queue, sent } = setup();
    queue.enqueue("a", star(true));
    queue.enqueue("a", star(false));
    queue.enqueue("a", done);
    queue.enqueue("a", { type: "status", status: "revisit" });
    await vi.advanceTimersByTimeAsync(500);
    expect(sent[0][0].ops).toEqual([star(false), done, { type: "status", status: "revisit" }]);
  });

  it("shows queued and in-flight changes until the server confirms them, then none", async () => {
    let release!: (r: { ok: boolean }) => void;
    const send: SendBatch = () => new Promise((resolve) => (release = resolve));
    const queue = new SaveQueue(send, { delayMs: 100 });
    queue.enqueue("a", done);
    expect(queue.opsFor("a")).toEqual([done]);
    const first = queue.opsFor("a");
    expect(queue.opsFor("a")).toBe(first); // a stable reference while nothing changes
    await vi.advanceTimersByTimeAsync(100); // sent, not yet confirmed
    expect(queue.opsFor("a")).toEqual([done]);
    queue.enqueue("a", star(true)); // clicked while the first batch is on its way
    expect(queue.opsFor("a")).toEqual([done, star(true)]);
    release({ ok: true });
    await vi.advanceTimersByTimeAsync(0);
    release({ ok: true }); // the follow-up batch
    await vi.advanceTimersByTimeAsync(600);
    expect(queue.opsFor("a")).toEqual([]);
    expect(queue.hasPending()).toBe(false);
  });

  it("sends a second batch only after the first is settled", async () => {
    const order: string[] = [];
    let release!: () => void;
    const send: SendBatch = (updates) => {
      order.push(`start:${updates[0].topic_tag}`);
      return new Promise((resolve) => {
        release = () => {
          order.push(`end:${updates[0].topic_tag}`);
          resolve({ ok: true });
        };
      });
    };
    const queue = new SaveQueue(send, { delayMs: 10 });
    queue.enqueue("a", done);
    await vi.advanceTimersByTimeAsync(10);
    queue.enqueue("b", done);
    await vi.advanceTimersByTimeAsync(10);
    expect(order).toEqual(["start:a"]);
    release();
    await vi.advanceTimersByTimeAsync(0);
    expect(order).toEqual(["start:a", "end:a", "start:b"]);
  });

  it("drops the rejected batch and everything queued on top of it, and says why", async () => {
    const { queue, onError } = setup({ ok: false, error: "Not found. (a)" });
    queue.enqueue("a", done);
    await vi.advanceTimersByTimeAsync(500);
    expect(onError).toHaveBeenCalledWith("Not found. (a)");
    expect(queue.opsFor("a")).toEqual([]);
    expect(queue.hasPending()).toBe(false);
  });

  it("treats a thrown request as a failure", async () => {
    const onError = vi.fn();
    const queue = new SaveQueue(async () => Promise.reject(new Error("offline")), { delayMs: 10, onError });
    queue.enqueue("a", done);
    await vi.advanceTimersByTimeAsync(10);
    expect(onError).toHaveBeenCalledTimes(1);
    expect(queue.hasPending()).toBe(false);
  });

  it("flush sends at once, and the last unsubscribe flushes what is left", async () => {
    const { queue, sent } = setup();
    const unsubscribe = queue.subscribe(() => {});
    queue.enqueue("a", done);
    await queue.flush();
    expect(sent).toHaveLength(1);
    queue.enqueue("b", done);
    unsubscribe();
    await vi.advanceTimersByTimeAsync(0);
    expect(sent).toHaveLength(2);
  });

  it("notifies listeners and bumps its version on every change", () => {
    const { queue } = setup();
    const listener = vi.fn();
    queue.subscribe(listener);
    const before = queue.getVersion();
    queue.enqueue("a", done);
    expect(listener).toHaveBeenCalled();
    expect(queue.getVersion()).toBeGreaterThan(before);
  });

  describe("confirmed answers (what keeps the view from flickering)", () => {
    const answer = (topic_tag: string, status: SheetItem["status"]) => ({ topic_tag, status }) as SheetItem;
    const queueWith = (items: () => SheetItem[]) =>
      new SaveQueue(async () => ({ ok: true, items: items() }), { delayMs: 10, confirmedMs: 4000 });

    it("keeps the server's answer on screen after the save, then lets it go", async () => {
      const queue = queueWith(() => [answer("a", "done")]);
      queue.enqueue("a", done);
      await vi.advanceTimersByTimeAsync(10);
      expect(queue.opsFor("a")).toEqual([]); // nothing queued any more...
      expect(queue.confirmedFor("a")?.status).toBe("done"); // ...but the view does not step back to the old values
      await vi.advanceTimersByTimeAsync(3999);
      expect(queue.confirmedFor("a")).toBeDefined();
      await vi.advanceTimersByTimeAsync(1);
      expect(queue.confirmedFor("a")).toBeUndefined();
    });

    it("lets a newer answer replace an older one without the older timer clearing it", async () => {
      let status: SheetItem["status"] = "done";
      const queue = queueWith(() => [answer("a", status)]);
      queue.enqueue("a", done);
      await vi.advanceTimersByTimeAsync(10);
      await vi.advanceTimersByTimeAsync(2000);
      status = "revisit";
      queue.enqueue("a", { type: "status", status: "revisit" });
      await vi.advanceTimersByTimeAsync(10);
      await vi.advanceTimersByTimeAsync(2500); // the first answer's timer is due now
      expect(queue.confirmedFor("a")?.status).toBe("revisit");
      await vi.advanceTimersByTimeAsync(2000);
      expect(queue.confirmedFor("a")).toBeUndefined();
    });

    it("tells listeners when an answer appears and when it goes", async () => {
      const queue = queueWith(() => [answer("a", "done")]);
      const listener = vi.fn();
      queue.subscribe(listener);
      queue.enqueue("a", done);
      await vi.advanceTimersByTimeAsync(10);
      const afterSave = listener.mock.calls.length;
      await vi.advanceTimersByTimeAsync(4000);
      expect(listener.mock.calls.length).toBeGreaterThan(afterSave);
    });

    it("forgets answers when a save is rejected", async () => {
      let ok = true;
      const queue = new SaveQueue(async () => (ok ? { ok, items: [answer("a", "done")] } : { ok, error: "no" }), { delayMs: 10 });
      queue.enqueue("a", done);
      await vi.advanceTimersByTimeAsync(10);
      expect(queue.confirmedFor("a")).toBeDefined();
      ok = false;
      queue.enqueue("b", done);
      await vi.advanceTimersByTimeAsync(10);
      expect(queue.confirmedFor("a")).toBeUndefined();
    });
  });
});
