import { describe, expect, it } from "vite-plus/test";
import type { RunResult } from "@/lib/assessments/types";
import { RunCache } from "./run-cache";

const result = (status: string) => ({ cases: [{ status }] }) as unknown as RunResult;

describe("RunCache", () => {
  it("answers only for the same problem, language and code", () => {
    const cache = new RunCache();
    cache.set("p", "python", "x", result("wrong_answer"));
    expect(cache.get("p", "python", "x")).toBeDefined();
    expect(cache.get("p", "python", "x ")).toBeUndefined();
    expect(cache.get("p", "javascript", "x")).toBeUndefined();
    expect(cache.get("q", "python", "x")).toBeUndefined();
  });

  it("does not keep a result a rerun could change, and stays bounded", () => {
    const cache = new RunCache();
    cache.set("p", "python", "slow", result("runtime_error"));
    expect(cache.get("p", "python", "slow")).toBeUndefined();
    for (let i = 0; i <= 20; i++) cache.set("p", "python", String(i), result("accepted"));
    expect(cache.get("p", "python", "0")).toBeUndefined();
    expect(cache.get("p", "python", "20")).toBeDefined();
  });
});
