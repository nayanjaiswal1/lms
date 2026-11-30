import { describe, expect, it } from "vite-plus/test";
import { AnswerSync } from "./answer-sync";

describe("AnswerSync", () => {
  it("retries a failed save and reports what is still unsaved", async () => {
    let online = false;
    const saved: string[] = [];
    const sync = new AnswerSync<string>(async (id, value) => {
      if (!online) throw new Error("offline");
      saved.push(`${id}=${value}`);
      return { ok: true };
    });
    await sync.save("q1", "a");
    expect(await sync.settle()).toBe(1);
    online = true;
    expect(await sync.settle()).toBe(0);
    expect(saved).toEqual(["q1=a"]);
  });

  it("ignores a late failure for a value that was replaced, and waits for saves in flight", async () => {
    let failOld: () => void = () => undefined;
    const sync = new AnswerSync<string>((_, value) =>
      value === "old"
        ? new Promise((resolve) => (failOld = () => resolve({ ok: false })))
        : Promise.resolve({ ok: true }),
    );
    void sync.save("q1", "old");
    await sync.save("q1", "new");
    const settled = sync.settle();
    failOld();
    expect(await settled).toBe(0);
  });
});
