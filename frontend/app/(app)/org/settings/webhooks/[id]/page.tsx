import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getWebhookDeliveries, getWebhooks } from "@/lib/orgs/server";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";
import ROUTES from "@/lib/routes";
import { DeliveryLog } from "@/app/(app)/org/settings/webhooks/[id]/delivery-log";

export const metadata: Metadata = {
  title: "Webhook deliveries · Organization settings",
};

export default async function WebhookDeliveriesPage({ params }: { params: Promise<{ id: string }> }) {
  const [{ id }, myPerms] = await Promise.all([params, getMyPermissions()]);
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_SECURITY)) permissionDenied();
  const endpoint = (await getWebhooks()).items.find((e) => e.id === id);
  if (!endpoint) notFound();
  const page = await getWebhookDeliveries(id);

  return (
    <div className="space-y-6">
      <Breadcrumb items={[{ label: "Webhooks", href: ROUTES.ORG_SETTINGS_WEBHOOKS }, { label: "Deliveries" }]} />
      <div className="flex flex-col gap-1">
        <h2 className="section-title">Webhook deliveries</h2>
        <p className="break-all font-mono text-sm text-muted-foreground">{endpoint.url}</p>
      </div>
      <DeliveryLog endpointId={id} page={page} />
    </div>
  );
}
