import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";
import { apiGet } from "@/lib/server/api";
import { getCurrentOrgId } from "@/lib/server/claims";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { InviteManager } from "./invite-manager";

export const metadata: Metadata = { title: "Invite members" };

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

interface SearchParams { status?: string }
interface Props { searchParams: Promise<SearchParams> }

export default async function OrgInvitesPage({ searchParams }: Props) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_MEMBERS)) {
    permissionDenied();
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
    <div className="space-y-6">
      <div>
        <h2 className="subsection-title text-foreground mb-1">Invite members</h2>
        <p className="text-sm text-muted-foreground">
          Send invitations and manage pending, accepted, and revoked invites for{" "}
          <span className="font-medium text-foreground">{activeOrg.name}</span>.
        </p>
      </div>

      <InviteManager
        currentStatus={status}
        page={{ items: invitePage.invites ?? [], next_cursor: invitePage.next_cursor || undefined }}
        orgId={activeOrg.id}
      />
    </div>
  );
}
