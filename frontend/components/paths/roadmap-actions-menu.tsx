"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Archive, ArchiveRestore, Globe, Lock, MoreVertical, RefreshCw, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useIdempotencyKey } from "@/hooks/use-idempotency-key";
import { deletePathAction, regenerateRoadmapAction, updatePathAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";
import type { ActionResult } from "@/lib/server/api";

interface RoadmapActionsMenuProps {
  pathId: string;
  isPublic: boolean;
  archived: boolean;
}

/** The owner's roadmap actions (regenerate, share, archive, delete) behind one three-dot button. */
export function RoadmapActionsMenu({ pathId, isPublic, archived }: RoadmapActionsMenuProps) {
  const router = useRouter();
  const withKey = useIdempotencyKey();
  const [confirm, setConfirm] = useState<"regenerate" | "delete" | null>(null);
  const [pending, setPending] = useState(false);
  const setConfirmDelete = (open: boolean) => setConfirm(open ? "delete" : null);
  const setConfirmRegenerate = (open: boolean) => setConfirm(open ? "regenerate" : null);

  async function run(action: Promise<ActionResult<unknown>>, success: string, failure: string) {
    const result = await action;
    if (!result.ok) toast.error(result.error ?? failure);
    else toast.success(success);
    return result.ok;
  }

  async function remove() {
    setPending(true);
    const ok = await run(deletePathAction(pathId), "Roadmap deleted.", "Couldn't delete this roadmap.");
    setPending(false);
    if (ok) router.push(ROUTES.ROADMAPS);
  }

  async function regenerate() {
    if (pending) return;
    setPending(true);
    const ok = await run(
      withKey((key) => regenerateRoadmapAction(pathId, key)),
      "Regenerating your roadmap…",
      "Couldn't start regeneration.",
    );
    setPending(false);
    if (ok) {
      setConfirm(null);
      router.refresh();
    }
  }

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button aria-label="Roadmap actions" className="touch-target" size="icon" variant="ghost">
            <MoreVertical aria-hidden className="h-4 w-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem onSelect={() => setConfirmRegenerate(true)}>
            <RefreshCw aria-hidden className="mr-2 h-4 w-4" />
            Regenerate
          </DropdownMenuItem>
          <DropdownMenuItem
            onSelect={() =>
              void run(
                updatePathAction(pathId, { is_public: !isPublic }),
                isPublic ? "Roadmap is now private." : "Roadmap shared to Discover.",
                "Couldn't update sharing.",
              )
            }
          >
            {isPublic ? <Lock aria-hidden className="mr-2 h-4 w-4" /> : <Globe aria-hidden className="mr-2 h-4 w-4" />}
            {isPublic ? "Make private" : "Share to Discover"}
          </DropdownMenuItem>
          <DropdownMenuItem
            onSelect={() =>
              void run(
                updatePathAction(pathId, { status: archived ? "active" : "archived" }),
                archived ? "Roadmap reactivated." : "Roadmap archived.",
                "Couldn't update this roadmap.",
              )
            }
          >
            {archived ? <ArchiveRestore aria-hidden className="mr-2 h-4 w-4" /> : <Archive aria-hidden className="mr-2 h-4 w-4" />}
            {archived ? "Reactivate" : "Archive"}
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem className="text-destructive focus:text-destructive" onSelect={() => setConfirmDelete(true)}>
            <Trash2 aria-hidden className="mr-2 h-4 w-4" />
            Delete
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <AlertDialog open={confirm === "regenerate"} onOpenChange={setConfirmRegenerate}>
        <AlertDialogContent className="modal-responsive">
          <AlertDialogHeader>
            <AlertDialogTitle>Regenerate this roadmap?</AlertDialogTitle>
            <AlertDialogDescription>
              The AI rebuilds every phase and item, so your progress on this roadmap will be reset. This can&apos;t be undone.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={pending}>Cancel</AlertDialogCancel>
            <AlertDialogAction
              disabled={pending}
              onClick={(e) => {
                e.preventDefault();
                void regenerate();
              }}
            >
              {pending ? "Starting…" : "Regenerate"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={confirm === "delete"} onOpenChange={setConfirmDelete}>
        <AlertDialogContent className="modal-responsive">
          <AlertDialogHeader>
            <AlertDialogTitle>Delete this roadmap?</AlertDialogTitle>
            <AlertDialogDescription>This removes it from your list. This can&apos;t be undone.</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={pending}>Cancel</AlertDialogCancel>
            <AlertDialogAction disabled={pending} onClick={() => void remove()}>
              {pending ? "Deleting…" : "Delete"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
