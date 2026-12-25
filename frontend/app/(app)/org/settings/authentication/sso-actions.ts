"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import type { OrgSSO } from "@/lib/orgs/types";
import ROUTES from "@/lib/routes";

export type SSOInput = Pick<OrgSSO, "issuer_url" | "client_id" | "saml_metadata_xml" | "role_claim" | "role_map" | "require_sso"> & {
  client_secret: string;
};

export async function saveSSOAction(orgId: string, input: SSOInput): Promise<ActionResult<OrgSSO>> {
  const result = await apiAction<OrgSSO>("PUT", `/api/orgs/${orgId}/sso`, input);
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_AUTH);
  return result;
}
