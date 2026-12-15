"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { deleteContestAction, publishContestAction, registerContestAction } from "@/lib/contests/actions";
import type { Contest } from "@/lib/contests/types";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

interface ContestActionsProps {
  contest: Contest;
  canManage: boolean;
}

export function ContestActions({ contest, canManage }: ContestActionsProps) {
  const router = useRouter();
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [pending, startTransition] = useTransition();
  const { phase } = contest;
  const canRegister = !contest.registered && !contest.organiser && (phase === "upcoming" || (phase === "running" && contest.late_join));
  const canSolve = phase === "ended" || (phase === "running" && (contest.registered || canManage)) || (phase !== "draft" && canManage);

  const act = (fn: () => Promise<ActionResult<unknown>>, done: string, after?: () => void) =>
    startTransition(async () => {
      const res = await fn();
      if (!res.ok) {
        toast.error(res.error ?? "Something went wrong.");
        return;
      }
      toast.success(done);
      after?.();
    });

  return (
    <div className="flex flex-wrap gap-2">
      {canRegister && (
        <Button disabled={pending} onClick={() => act(() => registerContestAction(contest.id), "You're registered.")}>
          Register
        </Button>
      )}
      {canSolve && (
        <Button asChild variant={canRegister ? "outline" : "default"}>
          <Link href={ROUTES.contestSolve(contest.id)}>{phase === "running" ? "Open problems" : "View problems"}</Link>
        </Button>
      )}
      {canManage && phase === "draft" && (
        <Button disabled={pending} variant="outline" onClick={() => act(() => publishContestAction(contest.id), "Contest published.")}>
          Publish
        </Button>
      )}
      {canManage && (phase === "draft" || phase === "upcoming") && (
        <>
          <Button asChild variant="outline">
            <Link href={ROUTES.contestEdit(contest.id)}>Edit</Link>
          </Button>
          <Button disabled={pending} variant="ghost" onClick={() => setConfirmDelete(true)}>
            Delete
          </Button>
          <ConfirmDialog
            confirmLabel="Delete contest"
            description="Registrations are removed too. This can't be undone."
            destructive
            open={confirmDelete}
            pending={pending}
            title={`Delete ${contest.title}?`}
            onConfirm={() => act(() => deleteContestAction(contest.id), "Contest deleted.", () => router.push(ROUTES.CONTESTS))}
            onOpenChange={setConfirmDelete}
          />
        </>
      )}
    </div>
  );
}
