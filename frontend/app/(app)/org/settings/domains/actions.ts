"use server";

import { revalidatePath } from "next/cache";
import { apiAction } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import { toGatedState, type GatedState } from "@/lib/change-requests";

export interface DomainActionState {
  error?: string;
}

const MISSING_FIELDS: GatedState = { outcome: "error", error: "Missing required fields." };

export async function addDomainAction(formData: FormData): Promise<GatedState> {
  const orgId = formData.get("org_id") as string | null;
  const domain = formData.get("domain") as string | null;
  const verificationMethod = formData.get("verification_method") as string | null;

  if (!orgId || !domain) return { outcome: "error", error: "Domain is required." };

  const result = await apiAction("POST", `/api/orgs/${orgId}/domains`, {
    domain,
    verification_method: verificationMethod ?? "dns_txt",
  });

  revalidatePath(ROUTES.ORG_SETTINGS_DOMAINS);
  return toGatedState(result, "Failed to add domain.");
}

// Verification stays immediate: it only checks DNS, it does not change policy.
export async function verifyDomainAction(
  prev: DomainActionState,
  formData: FormData,
): Promise<DomainActionState> {
  const orgId = formData.get("org_id") as string | null;
  const domainId = formData.get("domain_id") as string | null;

  if (!orgId || !domainId) return { error: "Missing required fields." };

  const verifyResult = await apiAction("POST", `/api/orgs/${orgId}/domains/verify`, {
    domain_id: domainId,
  });
  if (!verifyResult.ok) {
    return { error: verifyResult.error ?? "Verification failed. Ensure the DNS record is set." };
  }

  revalidatePath(ROUTES.ORG_SETTINGS_DOMAINS);
  return {};
}

export async function toggleAutoJoinAction(formData: FormData): Promise<GatedState> {
  const orgId = formData.get("org_id") as string | null;
  const domainId = formData.get("domain_id") as string | null;
  const enabled = formData.get("enabled") === "true";

  if (!orgId || !domainId) return MISSING_FIELDS;

  const result = await apiAction("POST", `/api/orgs/${orgId}/domains/${domainId}/auto-join`, { enabled });

  revalidatePath(ROUTES.ORG_SETTINGS_DOMAINS);
  return toGatedState(result, "Failed to update auto-join setting.");
}

export async function removeDomainAction(formData: FormData): Promise<GatedState> {
  const orgId = formData.get("org_id") as string | null;
  const domainId = formData.get("domain_id") as string | null;

  if (!orgId || !domainId) return MISSING_FIELDS;

  const result = await apiAction("DELETE", `/api/orgs/${orgId}/domains/${domainId}`);

  revalidatePath(ROUTES.ORG_SETTINGS_DOMAINS);
  return toGatedState(result, "Failed to remove domain.");
}
