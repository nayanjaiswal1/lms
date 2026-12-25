import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getWebhookDeliveries, getWebhooks } from "@/lib/orgs/server";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";
import ROUTES from "@/lib/routes";
import { DeliveryLog } from "@/app/(app)/org/settings/webhooks/[id]/delivery-log";

export const metadata: Metadata = {
  title: "Webhook deliveries · Organization Settings",
};

export default async function WebhookDeliveriesPage({ params }: { params: Promise<{ id: string }> }) {
  const [{ id }, myPerms] = await Promise.all([params, getMyPermissions()]);
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_SECURITY)) notFound();
  const endpoint = (await getWebhooks()).items.find((e) => e.id === id);
  if (!endpoint) notFound();
  const page = await getWebhookDeliveries(id);

  return (
    <div className="space-y-6">
      <Breadcrumb items={[{ label: "Webhooks", href: ROUTES.ORG_SETTINGS_WEBHOOKS }, { label: "Deliveries" }]} />
      <h1 className="break-all font-mono text-sm font-medium">{endpoint.url}</h1>
      <DeliveryLog endpointId={id} page={page} />
    </div>
  );
}
