import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Webhook } from "lucide-react";
import { SectionHeader } from "@nayanjaiswal1/kit/ui/section-header";
import { getWebhooks } from "@/lib/orgs/server";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";
import { WebhookCard } from "@/app/(app)/org/settings/webhooks/webhook-card";
import { WebhookForm } from "@/app/(app)/org/settings/webhooks/webhook-form";

export const metadata: Metadata = {
  title: "Webhooks · Organization Settings",
};

export default async function WebhooksPage() {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_SECURITY)) notFound();

  const { items, events } = await getWebhooks();

  return (
    <div className="space-y-6">
      <div className="card-base p-6">
        <SectionHeader
          description="Send enrollments, completions, certificates and payments to your CRM, Zapier or your own server as they happen. Events include the learner's name and email, and every request is signed."
          icon={Webhook}
          title="Add a webhook"
        />
        <div className="mt-6">
          <WebhookForm key={items.length} endpoint={null} events={events} />
        </div>
      </div>
      {items.length === 0 ? (
        <p className="text-sm text-muted-foreground">No webhooks yet.</p>
      ) : (
        items.map((e) => <WebhookCard endpoint={e} events={events} key={e.id} />)
      )}
    </div>
  );
}
