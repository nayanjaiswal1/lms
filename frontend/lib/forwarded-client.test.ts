import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { forwardedClientHeaders } from "./forwarded-client";

const request = (h: Record<string, string>) => (name: string) => h[name] ?? null;

describe("forwardedClientHeaders", () => {
  afterEach(() => vi.unstubAllEnvs());

  it("forwards the edge header's client IP and the browser user agent when configured", () => {
    vi.stubEnv("TRUSTED_CLIENT_IP_HEADER", "CF-Connecting-IP");
    expect(forwardedClientHeaders(request({ "cf-connecting-ip": "203.0.113.9", "x-forwarded-for": "10.42.0.7", "user-agent": "Firefox" })))
      .toEqual({ "X-Forwarded-For": "203.0.113.9", "User-Agent": "Firefox" });
  });

  it("ignores the edge header when it is unset or not a single IP", () => {
    expect(forwardedClientHeaders(request({ "cf-connecting-ip": "203.0.113.9", "x-forwarded-for": "10.42.0.7" })))
      .toEqual({ "X-Forwarded-For": "10.42.0.7" });
    vi.stubEnv("TRUSTED_CLIENT_IP_HEADER", "CF-Connecting-IP");
    expect(forwardedClientHeaders(request({ "cf-connecting-ip": "1.2.3.4, 10.0.0.1", "x-forwarded-for": "10.42.0.7" })))
      .toEqual({ "X-Forwarded-For": "10.42.0.7" });
  });
});
