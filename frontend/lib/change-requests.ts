import type { ActionResult } from "@/lib/server/api";
import { ssoProviderLabel } from "@/lib/orgs/sso-providers";

export type ChangeRequestKind =
  | "auth_config"
  | "ai_connector_config"
  | "domain_add"
  | "domain_auto_join"
  | "domain_remove"
  | "org_activate";

export type ChangeRequestStatus = "pending" | "approved" | "rejected" | "cancelled";

interface PersonRef {
  id: string;
  name: string;
}

/** A gated org change awaiting (or past) platform review. Mirrors the backend change-request envelope. */
export interface ChangeRequest {
  id: string;
  org_id: string;
  org_name: string;
  kind: ChangeRequestKind;
  payload: Record<string, unknown>;
  status: ChangeRequestStatus;
  requested_by: PersonRef;
  decided_by: PersonRef | null;
  decision_note: string | null;
  created_at: string;
  decided_at: string | null;
}

export const REJECT_NOTE_MAX = 500;

export const GATED_MESSAGES = {
  applied: "Saved.",
  pending: "Sent for platform approval.",
  duplicate: "Already awaiting approval.",
} as const;

export type GatedOutcome = keyof typeof GATED_MESSAGES | "error";

/** Result of a form action that may be routed through platform approval. */
export interface GatedState {
  outcome?: GatedOutcome;
  error?: string;
}

/**
 * Maps a gated backend call onto what the user should see: 200 applied the
 * change, 202 queued a change request, 409 means an identical one is already
 * waiting. Anything else is a real error.
 */
export function toGatedState(result: ActionResult<unknown>, fallbackError: string): GatedState {
  if (result.ok) {
    const pending = (result.data as { pending?: boolean } | undefined)?.pending === true;
    return { outcome: pending ? "pending" : "applied" };
  }
  if (result.status === 409) return { outcome: "duplicate" };
  return { outcome: "error", error: result.error ?? fallbackError };
}

function text(payload: Record<string, unknown>, key: string): string | null {
  const v = payload[key];
  return typeof v === "string" && v ? v : null;
}

/** One-line plain-English description of what the request would change. */
export function summarizeChangeRequest(cr: Pick<ChangeRequest, "kind" | "payload">): string {
  const { kind, payload } = cr;
  const domain = text(payload, "domain");
  switch (kind) {
    case "auth_config": {
      if (payload.sso_enabled !== true) return "Disable SSO";
      const provider = text(payload, "sso_provider");
      return provider ? `Enable SSO (${ssoProviderLabel(provider)})` : "Enable SSO";
    }
    case "ai_connector_config":
      return payload.enabled === true ? "Enable the AI connector" : "Disable the AI connector";
    case "domain_add":
      return domain ? `Add domain ${domain}` : "Add a domain";
    case "domain_auto_join":
      return `${payload.enabled === true ? "Turn on" : "Turn off"} auto-join for ${domain ?? "a domain"}`;
    case "domain_remove":
      return domain ? `Remove domain ${domain}` : "Remove a domain";
    case "org_activate":
      return "Activate the organisation";
  }
}
