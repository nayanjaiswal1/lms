"use client";

import { useState } from "react";
import { toast } from "sonner";
import { MoreVertical } from "lucide-react";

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
} from "@nayanjaiswal1/kit/ui/alert-dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@nayanjaiswal1/kit/ui/dropdown-menu";
import ROUTES from "@/lib/routes";
import { EditPathDialog } from "@/components/paths/edit-path-dialog";
import { deletePathAction, unsubscribePathAction } from "@/lib/paths/actions";
import type { UserPathSummary } from "@/lib/server/paths";

interface PathCardMenuProps {
  path: UserPathSummary;
}

export function PathCardMenu({ path }: PathCardMenuProps) {
  const isOwner = path.role === "owner";
  const canManage = isOwner && !path.is_system;

  const [ui, setUi] = useState<{ dialog: "edit" | "delete" | null; pending: boolean }>({
    dialog: null,
    pending: false,
  });
  async function confirmDelete() {
    setUi((s) => ({ ...s, pending: true }));
    const result = await deletePathAction(path.id);
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't delete this path.");
      setUi((s) => ({ ...s, pending: false }));
      return;
    }
    toast.success("Path deleted.");
    setUi({ dialog: null, pending: false });
  }

  async function unsubscribe() {
    const result = await unsubscribePathAction(path.id);
    if (!result.ok) toast.error(result.error ?? "Couldn't unsubscribe from this path.");
    else toast.success("Unsubscribed.");
  }

  async function share() {
    const url = `${window.location.origin}${ROUTES.pathJoin(path.slug)}`;
    await navigator.clipboard.writeText(url);
    toast.success("Share link copied.");
  }

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            aria-label={`${path.name} options`}
            className="touch-target shrink-0"
            size="icon"
            variant="ghost"
            onClick={(e) => e.stopPropagation()}
          >
            <MoreVertical aria-hidden className="h-4 w-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" onClick={(e) => e.stopPropagation()}>
          {canManage && <DropdownMenuItem onSelect={() => setUi({ dialog: "edit", pending: false })}>Edit</DropdownMenuItem>}
          {canManage && <DropdownMenuItem onSelect={share}>Share</DropdownMenuItem>}
          {!isOwner && <DropdownMenuItem onSelect={unsubscribe}>Unsubscribe</DropdownMenuItem>}
          {canManage && (
            <>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                className="text-destructive focus:text-destructive"
                onSelect={() => setUi({ dialog: "delete", pending: false })}
              >
                Delete
              </DropdownMenuItem>
            </>
          )}
        </DropdownMenuContent>
      </DropdownMenu>

      {ui.dialog === "edit" && <EditPathDialog path={path} onClose={() => setUi({ dialog: null, pending: false })} />}

      <AlertDialog
        open={ui.dialog === "delete"}
        onOpenChange={(open) => setUi((s) => ({ ...s, dialog: open ? "delete" : null }))}
      >
        <AlertDialogContent className="modal-responsive">
          <AlertDialogHeader>
            <AlertDialogTitle>Delete &quot;{path.name}&quot;?</AlertDialogTitle>
            <AlertDialogDescription>
              This permanently deletes the path and every subscriber&apos;s access to it. This can&apos;t be undone.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={ui.pending}>Cancel</AlertDialogCancel>
            <AlertDialogAction disabled={ui.pending} onClick={confirmDelete}>
              {ui.pending ? "Deleting…" : "Delete"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
