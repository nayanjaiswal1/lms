"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { loadMoreOrgPayoutsAction, settlePayoutAction } from "@/lib/billing/actions";
import { PAYOUT_LABELS, SOURCE_LABELS, type Payout } from "@/lib/billing/types";
import { formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";

function PayoutRow({ payout: p }: { payout: Payout }) {
  const [note, setNote] = useState("");
  const [pending, start] = useTransition();
  const settle = (paid: boolean) =>
    start(async () => {
      const { error } = await settlePayoutAction(p.id, paid, note);
      if (error) toast.error(error);
      else toast.success(paid ? "Marked as paid" : "Marked as failed. The money is back in their balance.");
    });
  return (
    <li className="card-base flex flex-col gap-3 p-4">
      <div className="flex-between gap-4">
        <div>
          <p className="font-medium">{p.user_name} · <span className="tabular-nums">{formatMoney(p.amount_cents, p.currency)}</span></p>
          <p className="text-sm text-muted-foreground">{SOURCE_LABELS[p.source]} · {formatDateTime(p.created_at)}</p>
        </div>
        <Badge variant={p.status === "failed" ? "destructive" : "secondary"}>{p.status === "processing" ? "To pay" : PAYOUT_LABELS[p.status]}</Badge>
      </div>
      {p.status === "processing" && (
        <>
          <p className="whitespace-pre-line text-sm">{p.pay_to || "No payout details saved."}</p>
          <div className="flex flex-wrap items-end gap-2">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor={`note-${p.id}`}>Reference or reason</Label>
              <Input id={`note-${p.id}`} maxLength={500} value={note} onChange={(e) => setNote(e.target.value)} />
            </div>
            <Button disabled={pending} onClick={() => settle(true)}>Mark as paid</Button>
            <Button disabled={pending || !note.trim()} variant="outline" onClick={() => settle(false)}>Mark as failed</Button>
          </div>
        </>
      )}
      {p.status !== "processing" && p.note && <p className="text-sm">{p.note}</p>}
    </li>
  );
}

export function PayoutQueue({ page }: { page: Page<Payout> }) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreOrgPayoutsAction);
  if (items.length === 0) return <p className="text-sm text-muted-foreground">No payouts yet.</p>;
  return (
    <>
      <ul className="flex flex-col gap-3">{items.map((p) => <PayoutRow key={`${p.id}-${p.status}`} payout={p} />)}</ul>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
