import type { Metadata } from "next";
import { notFound } from "next/navigation";
import Link from "next/link";

import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import type { PlatformUserDetail } from "@/lib/platform-users";
import ROUTES from "@/lib/routes";
import { apiGet, nullIfMissing } from "@/lib/server/api";
import { requirePlatformOwner } from "@/lib/server/auth";
import { formatDateTime } from "@/lib/tickets/format";
import {
  removeUserPasskeyAction,
  resendUserVerificationAction,
  resetUserMfaAction,
  revokeUserSessionsAction,
} from "./actions";
import { ConfirmActionButton } from "./confirm-action-button";
import { StatusControl } from "./status-control";
import { ViewAsButton } from "./view-as-button";
import { EmailText } from "@/components/shared/email-text";
import { humanizeKey } from "@/lib/humanize";

export const metadata: Metadata = { title: "User · Platform" };
export const dynamic = "force-dynamic";

function when(iso: string | null): string {
  return iso ? formatDateTime(iso) : "Never";
}

export default async function PlatformUserPage({ params }: { params: Promise<{ id: string }> }) {
  const viewer = await requirePlatformOwner();
  const { id } = await params;
  const user = await apiGet<PlatformUserDetail>(`/api/admin/platform/users/${id}`).catch(nullIfMissing);
  if (!user) notFound();

  const isOwnerRow = user.platform_role === "super_admin" || user.id === viewer.id;
  const suspended = user.status !== "active";

  return (
    <div className="page-container">
      <PageHeader
        badge={suspended ? <Badge variant="destructive">{user.status}</Badge> : undefined}
        description={<EmailText email={user.email} />}
        title={user.name}
      >
        <Link className="text-sm text-muted-foreground hover:underline" href={ROUTES.PLATFORM_USERS}>
          Back to users
        </Link>
      </PageHeader>

      <section className="card-base mt-6 grid gap-3 p-5 sm:grid-cols-2">
        <p className="text-sm">
          <span className="text-muted-foreground">Email: </span>
          {user.email_verified ? "verified" : "not verified"}
        </p>
        <p className="text-sm">
          <span className="text-muted-foreground">Plan: </span>
          {user.tier_name}
        </p>
        <p className="text-sm">
          <span className="text-muted-foreground">Joined: </span>
          {when(user.created_at)}
        </p>
        <p className="text-sm">
          <span className="text-muted-foreground">Last active: </span>
          {when(user.last_active_at)}
        </p>
        <p className="text-sm">
          <span className="text-muted-foreground">Signed-in devices: </span>
          {user.active_sessions}
        </p>
        {suspended && (
          <p className="break-words text-sm">
            <span className="text-muted-foreground">Status since {when(user.status_changed_at)}: </span>
            {user.status_reason ?? "no reason recorded"}
          </p>
        )}
      </section>

      <section className="mt-8">
        <h2 className="section-title">Account actions</h2>
        {isOwnerRow ? (
          <p className="mt-2 text-sm text-muted-foreground">
            Your own account and other platform owners cannot be changed from here. To remove another owner, use Remove in the Platform staff list.
          </p>
        ) : (
          <div className="mt-3 flex flex-wrap gap-2">
            {user.platform_role === "user" && <ViewAsButton name={user.name} userId={user.id} />}
            <StatusControl name={user.name} suspended={suspended} userId={user.id} />
            <ConfirmActionButton
              action={revokeUserSessionsAction.bind(null, user.id)}
              description="They are signed out on every device and need to sign in again."
              label="Sign out everywhere"
              successMessage="Signed out everywhere."
              title="Sign this user out everywhere?"
            />
            {user.mfa.enabled && (
              <ConfirmActionButton
                action={resetUserMfaAction.bind(null, user.id)}
                description="Removes their authenticator app and recovery codes, so anyone with the password can sign in without a second step until they set it up again. Passkeys stay. Check who they are first."
                destructive
                label="Reset two-factor"
                successMessage="Two-factor reset."
                title="Reset two-factor authentication?"
              />
            )}
            {!user.email_verified && user.status === "active" && (
              <ConfirmActionButton
                action={resendUserVerificationAction.bind(null, user.id)}
                description={`A new verification link is emailed to ${user.email}.`}
                label="Resend verification"
                successMessage="Verification email queued."
                title="Resend the verification email?"
              />
            )}
          </div>
        )}
      </section>

      <section className="mt-8">
        <h2 className="section-title">Sign-in security</h2>
        <p className="mt-2 text-sm text-muted-foreground">
          Authenticator app:{" "}
          {user.mfa.enabled ? `on, ${user.mfa.recovery_codes_remaining} recovery codes left` : "not set up"}
        </p>
        {user.passkeys.length === 0 ? (
          <p className="mt-2 text-sm text-muted-foreground">No passkeys.</p>
        ) : (
          <ul className="list-stack mt-3">
            {user.passkeys.map((p) => (
              <li className="card-base flex flex-wrap items-center justify-between gap-3 p-4" key={p.id}>
                <div className="min-w-0">
                  <p className="truncate font-medium">{p.nickname}</p>
                  <p className="text-sm text-muted-foreground">
                    Added {formatDateTime(p.created_at)} · last used {when(p.last_used_at)}
                  </p>
                </div>
                {!isOwnerRow && (
                  <ConfirmActionButton
                    action={removeUserPasskeyAction.bind(null, user.id, p.id)}
                    description="They can no longer sign in with this passkey."
                    destructive
                    label="Remove"
                    successMessage="Passkey removed."
                    title={`Remove ${p.nickname}?`}
                  />
                )}
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="mt-8">
        <h2 className="section-title">Organizations</h2>
        {user.memberships.length === 0 ? (
          <p className="empty-state mt-3">Not a member of any organization.</p>
        ) : (
          <ResponsiveTable>
            <table className="mt-3 w-full text-sm">
              <thead>
                <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
                  <th className="pb-2 pe-6 font-medium">Organization</th>
                  <th className="pb-2 pe-6 font-medium">Role</th>
                  <th className="pb-2 pe-6 font-medium">Status</th>
                  <th className="pb-2 font-medium">Joined</th>
                </tr>
              </thead>
              <tbody>
                {user.memberships.map((m) => (
                  <tr className="whitespace-nowrap border-b border-border last:border-0" key={m.org_id}>
                    <td className="py-3 pe-6 font-medium">{m.org_name}</td>
                    <td className="py-3 pe-6">{m.role}</td>
                    <td className="py-3 pe-6">{m.status}</td>
                    <td className="py-3 text-muted-foreground">{formatDateTime(m.joined_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </ResponsiveTable>
        )}
      </section>

      <section className="mt-8">
        <h2 className="section-title">Plan history</h2>
        {user.tier_history.length === 0 ? (
          <p className="mt-2 text-sm text-muted-foreground">No plan changes yet.</p>
        ) : (
          <ul className="list-stack mt-3">
            {user.tier_history.map((c) => (
              <li className="card-base p-4 text-sm" key={`${c.changed_at}-${c.new_tier_id}`}>
                <p className="font-medium">
                  {c.old_tier_name} → {c.new_tier_name}
                </p>
                <p className="text-muted-foreground">
                  {c.changed_by_name} · {formatDateTime(c.changed_at)}
                </p>
                {c.reason && <p className="mt-1 break-words">{c.reason}</p>}
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="mt-8">
        <h2 className="section-title">Recent sign-in activity</h2>
        {user.auth_events.length === 0 ? (
          <p className="mt-2 text-sm text-muted-foreground">No recorded activity.</p>
        ) : (
          <ul className="list-stack mt-3">
            {user.auth_events.map((e) => (
              <li className="card-base flex flex-wrap justify-between gap-2 p-4 text-sm" key={`${e.ts}-${e.event}`}>
                <span className="font-medium">{humanizeKey(e.event)}</span>
                <span className="text-muted-foreground">
                  {e.ip ? `${e.ip} · ` : ""}
                  {formatDateTime(e.ts)}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
