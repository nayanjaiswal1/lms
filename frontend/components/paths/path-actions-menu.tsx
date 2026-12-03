"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Archive, ArchiveRestore, Globe, Lock, MoreVertical, Pencil, RefreshCw, Trash2 } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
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
import { EditPathDialog } from "@/components/paths/edit-path-dialog";
import { useIdempotencyKey } from "@/hooks/use-idempotency-key";
import { deletePathAction, regeneratePathAction, updatePathAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";
import type { ActionResult } from "@/lib/server/api";
import type { LearningPath } from "@/lib/server/paths";

interface PathActionsMenuProps {
  path: LearningPath;
  /** Built from a goal: only those can be regenerated. */
  generated: boolean;
}

/** The owner's path actions (regenerate, share, archive, delete) behind one three-dot button. */
export function PathActionsMenu({ path, generated }: PathActionsMenuProps) {
  const { id: pathId } = path;
  const isPublic = Boolean(path.is_public);
  const archived = path.status === "archived";
  const router = useRouter();
  const withKey = useIdempotencyKey();
  const [confirm, setConfirm] = useState<"regenerate" | "delete" | "edit" | null>(null);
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
    const ok = await run(deletePathAction(pathId), "Path deleted.", "Couldn't delete this path.");
    setPending(false);
    if (ok) router.push(ROUTES.PATHS);
  }

  async function regenerate() {
    if (pending) return;
    setPending(true);
    const ok = await run(
      withKey((key) => regeneratePathAction(pathId, key)),
      "Regenerating your path…",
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
          <Button aria-label="Path actions" className="touch-target" size="icon" variant="ghost">
            <MoreVertical aria-hidden className="h-4 w-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem onSelect={() => setConfirm("edit")}>
            <Pencil aria-hidden className="mr-2 h-4 w-4" />
            Edit details
          </DropdownMenuItem>
          {generated && (
            <DropdownMenuItem onSelect={() => setConfirmRegenerate(true)}>
              <RefreshCw aria-hidden className="mr-2 h-4 w-4" />
              Regenerate
            </DropdownMenuItem>
          )}
          <DropdownMenuItem
            onSelect={() =>
              void run(
                updatePathAction(pathId, { is_public: !isPublic }),
                isPublic ? "Path is now private." : "Path shared to Discover.",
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
                archived ? "Path reactivated." : "Path archived.",
                "Couldn't update this path.",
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

      {confirm === "edit" && <EditPathDialog path={path} onClose={() => setConfirm(null)} />}

      <AlertDialog open={confirm === "regenerate"} onOpenChange={setConfirmRegenerate}>
        <AlertDialogContent className="modal-responsive">
          <AlertDialogHeader>
            <AlertDialogTitle>Regenerate this path?</AlertDialogTitle>
            <AlertDialogDescription>
              The AI rebuilds every phase and item, so your progress on this path will be reset. This can&apos;t be undone.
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
            <AlertDialogTitle>Delete this path?</AlertDialogTitle>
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
