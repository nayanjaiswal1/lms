import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";
import { apiGet } from "@/lib/server/api";
import { getCurrentOrgId } from "@/lib/server/claims";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { InviteManager } from "./invite-manager";
import { PageHeader } from "@/components/shared/page-header";

export const metadata: Metadata = { title: "Invite Members" };

interface OrgRef {
  id: string;
  name: string;
}

interface MeResponse {
  user: { id: string; name: string; email: string };
  orgs: OrgRef[];
}

interface Invite {
  id: string;
  email: string;
  role: string;
  invited_by: string;
  expires_at: string;
  accepted_at: string | null;
  revoked_at: string | null;
  created_at: string;
  email_status: "pending" | "sent" | "failed";
  email_error?: string | null;
}

interface InvitePage {
  invites: Invite[];
  next_cursor: string;
  total: number;
}

interface SearchParams { status?: string; cursor?: string }
interface Props { searchParams: Promise<SearchParams> }

export default async function OrgInvitesPage({ searchParams }: Props) {
  // The invite routes need manage_members, so that is the page's gate.
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_MEMBERS)) {
    notFound();
  }

  const orgId = await getCurrentOrgId();
  if (!orgId) redirect(ROUTES.ORG_SELECT);

  const params = await searchParams;
  const status = params.status ?? "pending";

  const me = await apiGet<MeResponse>("/api/auth/me");
  const activeOrg = me.orgs.find((o) => o.id === orgId);
  if (!activeOrg) notFound();

  const invitePage = await apiGet<InvitePage>(
    `/api/orgs/${activeOrg.id}/invites?status=${status}&limit=50`,
  );

  return (
    <main className="page-container">
      <Breadcrumb items={[{ label: "Organisation Settings", href: ROUTES.ORG_SETTINGS }, { label: "Invites" }]} />

      <PageHeader
        title="Invite Members"
        description={<p className="text-muted-foreground mt-1">
            Send invitations and manage pending, accepted, and revoked invites for{" "}
            <span className="font-medium text-foreground">{activeOrg.name}</span>.
          </p>} />

      <InviteManager
        currentStatus={status}
        initialInvites={invitePage.invites}
        initialNextCursor={invitePage.next_cursor}
        orgId={activeOrg.id}
      />
    </main>
  );
}
