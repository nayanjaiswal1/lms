import { describe, expect, it } from "vite-plus/test";
import { pollDelay } from "./generation-poll";

describe("pollDelay", () => {
  it("doubles from 3s and caps at 30s", () => {
    expect([0, 1, 2, 3, 4, 5, 50].map(pollDelay)).toEqual([3000, 6000, 12000, 24000, 30000, 30000, 30000]);
  });
});
