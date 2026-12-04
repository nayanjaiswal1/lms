"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { InviteSendForm } from "./invite-send-form";
import { InviteTable } from "./invite-table";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { useInfinitePage } from "@/lib/use-infinite-page";
import {
  batchInviteAction,
  batchRevokeAction,
  batchResendAction,
  loadMoreInvitesAction,
  revokeInviteAction,
} from "./actions";

export interface Invite {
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

interface InviteManagerProps {
  orgId: string;
  page: Page<Invite>;
  currentStatus: string;
}

interface RevokeUiState {
  selected: Set<string>;
  confirmId: string | null;
  confirmBatch: boolean;
}

function plural(n: number, word: string): string {
  return `${n} ${word}${n === 1 ? "" : "s"}`;
}

export function InviteManager({
  orgId,
  page,
  currentStatus,
}: InviteManagerProps) {
  const router = useRouter();
  const { items: invites, hasMore, loading, fetchNext, setItems: setInvites } = useInfinitePage(page, (cursor) =>
    loadMoreInvitesAction(orgId, currentStatus, cursor),
  );
  const [ui, setUi] = useState<RevokeUiState>({ selected: new Set(), confirmId: null, confirmBatch: false });

  async function handleBatchSend(emails: string[], role: string) {
    const res = await batchInviteAction(orgId, emails, role);
    if (res.error) {
      toast.error(res.error);
      return;
    }
    const d = res.data;
    if (!d) return;
    toast.success(`Queued ${plural(d.queued, "invite")} across ${plural(d.job_count, "job")}`);
    if (d.skipped.length > 0) {
      const reasons = d.skipped.map((s) => `${s.email} (${s.reason})`).join(", ");
      toast.warning(`${d.skipped.length} skipped: ${reasons}`);
    }
    router.refresh();
  }

  async function handleRevoke(inviteId: string) {
    const before = invites;
    setInvites((prev) => prev.filter((i) => i.id !== inviteId));
    setUi((u) => ({ ...u, confirmId: null }));
    const res = await revokeInviteAction(orgId, inviteId);
    if (res.error) {
      toast.error(res.error);
      setInvites(() => before);
      return;
    }
    toast.success("Invite revoked");
  }

  async function handleBatchRevoke() {
    const ids = Array.from(ui.selected);
    const before = invites;
    setInvites((prev) => prev.filter((i) => !ids.includes(i.id)));
    setUi((u) => ({ ...u, selected: new Set(), confirmBatch: false }));
    const res = await batchRevokeAction(orgId, ids);
    if (res.error) {
      toast.error(res.error);
      setInvites(() => before);
      return;
    }
    const count = res.data?.revoked ?? ids.length;
    toast.success(`Revoked ${plural(count, "invite")}`);
  }

  async function handleBatchResend() {
    const ids = Array.from(ui.selected);
    const res = await batchResendAction(orgId, ids);
    if (res.error) {
      toast.error(res.error);
      return;
    }
    const count = res.data?.resent_count ?? ids.length;
    toast.success(`Resent ${plural(count, "invite")}`);
    setUi((u) => ({ ...u, selected: new Set() }));
  }

  async function handleResendOne(inviteId: string) {
    const res = await batchResendAction(orgId, [inviteId]);
    if (res.error) {
      toast.error(res.error);
      return;
    }
    setInvites((list) =>
      list.map((i) => (i.id === inviteId ? { ...i, email_status: "pending", email_error: null } : i)),
    );
    toast.success("Invite email queued");
  }

  const confirmInvite = ui.confirmId ? invites.find((i) => i.id === ui.confirmId) : undefined;

  return (
    <div className="flex flex-col gap-8 mt-6">
      <InviteSendForm onSend={handleBatchSend} />
      <InviteTable
        currentStatus={currentStatus}
        invites={invites}
        selected={ui.selected}
        onBatchResend={handleBatchResend}
        onBatchRevoke={() => setUi((u) => ({ ...u, confirmBatch: true }))}
        onResend={handleResendOne}
        onRevoke={(inviteId) => setUi((u) => ({ ...u, confirmId: inviteId }))}
        onSelectionChange={(sel) => setUi((u) => ({ ...u, selected: sel }))}
      />
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />

      <ConfirmDialog
        destructive
        confirmLabel="Revoke"
        description={confirmInvite ? `This revokes the invite to ${confirmInvite.email}. They will no longer be able to join with this link.` : ""}
        open={ui.confirmId !== null}
        title="Revoke invite?"
        onConfirm={() => ui.confirmId && handleRevoke(ui.confirmId)}
        onOpenChange={(open) => !open && setUi((u) => ({ ...u, confirmId: null }))}
      />
      <ConfirmDialog
        destructive
        confirmLabel={`Revoke (${ui.selected.size})`}
        description={`This revokes ${plural(ui.selected.size, "invite")}. They will no longer be able to join with their links.`}
        open={ui.confirmBatch}
        title="Revoke selected invites?"
        onConfirm={handleBatchRevoke}
        onOpenChange={(open) => !open && setUi((u) => ({ ...u, confirmBatch: false }))}
      />
    </div>
  );
}
