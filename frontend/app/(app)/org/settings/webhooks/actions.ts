"use server";

import { revalidatePath } from "next/cache";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { apiAction, apiActionPage, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { WebhookDelivery, WebhookEndpoint, WebhookInput } from "@/lib/orgs/webhooks";

const path = (id: string) => `/api/org/webhooks/${encodeURIComponent(id)}`;

function refresh<T>(result: ActionResult<T>): ActionResult<T> {
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_WEBHOOKS, "layout");
  return result;
}

export async function saveWebhookAction(id: string | null, input: WebhookInput): Promise<ActionResult<WebhookEndpoint>> {
  return refresh(await apiAction<WebhookEndpoint>(id ? "PUT" : "POST", id ? path(id) : "/api/org/webhooks", input));
}

export async function deleteWebhookAction(id: string): Promise<ActionResult> {
  return refresh(await apiAction("DELETE", path(id)));
}

export async function rotateWebhookSecretAction(id: string): Promise<ActionResult<WebhookEndpoint>> {
  return apiAction<WebhookEndpoint>("POST", `${path(id)}/rotate-secret`);
}

export async function testWebhookAction(id: string): Promise<ActionResult> {
  return refresh(await apiAction("POST", `${path(id)}/test`));
}

export async function replayDeliveryAction(id: string): Promise<ActionResult> {
  return refresh(await apiAction("POST", `/api/org/webhooks/deliveries/${encodeURIComponent(id)}/replay`));
}

export async function loadDeliveriesAction(id: string, cursor: string): Promise<ActionResult<Page<WebhookDelivery>>> {
  return apiActionPage<WebhookDelivery>(`${path(id)}/deliveries`, cursor);
}
