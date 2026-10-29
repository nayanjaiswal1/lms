import { describe, expect, it } from "vite-plus/test";
import { summarizeChangeRequest, toGatedState } from "@/lib/change-requests";

describe("toGatedState", () => {
  it("treats a plain success as applied", () => {
    expect(toGatedState({ ok: true }, "x")).toEqual({ outcome: "applied" });
  });
  it("treats a pending envelope (HTTP 202) as sent for approval, not applied", () => {
    expect(toGatedState({ ok: true, data: { pending: true } }, "x")).toEqual({ outcome: "pending" });
  });
  it("maps 409 to duplicate and other failures to an error", () => {
    expect(toGatedState({ error: "dup", status: 409 }, "x")).toEqual({ outcome: "duplicate" });
    expect(toGatedState({ error: "boom", status: 500 }, "x")).toEqual({ outcome: "error", error: "boom" });
    expect(toGatedState({}, "fallback")).toEqual({ outcome: "error", error: "fallback" });
  });
});

describe("summarizeChangeRequest", () => {
  it("describes each kind", () => {
    expect(summarizeChangeRequest({ kind: "auth_config", payload: { sso_enabled: true, sso_provider: "oidc" } })).toBe("Enable SSO (OpenID Connect)");
    expect(summarizeChangeRequest({ kind: "auth_config", payload: { sso_enabled: false } })).toBe("Disable SSO");
    expect(summarizeChangeRequest({ kind: "domain_add", payload: { domain: "acme.com" } })).toBe("Add domain acme.com");
    expect(summarizeChangeRequest({ kind: "domain_auto_join", payload: { domain: "acme.com", enabled: false } })).toBe("Turn off auto-join for acme.com");
    expect(summarizeChangeRequest({ kind: "domain_remove", payload: {} })).toBe("Remove a domain");
    expect(summarizeChangeRequest({ kind: "ai_connector_config", payload: { enabled: true } })).toBe("Enable the AI connector");
    expect(summarizeChangeRequest({ kind: "org_activate", payload: {} })).toBe("Activate the organisation");
  });
});
