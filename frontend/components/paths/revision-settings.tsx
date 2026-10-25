"use client";

import { useState } from "react";
import Link from "next/link";
import { RotateCcw, Settings2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { RevisionScheduleForm } from "@/components/paths/revision-schedule-form";
import { useRevisionSchedule } from "@/components/paths/revision-schedule-context";
import { ResetProgressDialog } from "@/components/paths/reset-progress-dialog";
import { useNotesPanel } from "@/components/paths/notes-panel-context";

interface RevisionSettingsProps {
  isOwner: boolean;
  isEditMode: boolean;
  toggleEditModeHref: string;
}

export function RevisionSettings({ isOwner, isEditMode, toggleEditModeHref }: RevisionSettingsProps) {
  const [open, setOpen] = useState(false);
  const [resetOpen, setResetOpen] = useState(false);
  const { pathId, intervals } = useRevisionSchedule();
  const notesPanel = useNotesPanel();

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button aria-label="Path settings" className="touch-target" size="icon" variant="ghost">
            <Settings2 aria-hidden className="h-4 w-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          {isOwner && (
            <DropdownMenuItem asChild>
              <Link href={toggleEditModeHref}>{isEditMode ? "Done editing" : "Edit problems"}</Link>
            </DropdownMenuItem>
          )}
          <DropdownMenuItem onSelect={() => setOpen(true)}>Revision schedule</DropdownMenuItem>
          {notesPanel.open && (
            <>
              <DropdownMenuSeparator />
              <DropdownMenuItem onSelect={notesPanel.toggleEditing}>
                {notesPanel.editing ? "Done editing notes" : "Edit notes"}
              </DropdownMenuItem>
              <DropdownMenuItem onSelect={notesPanel.closePanel}>Hide notes</DropdownMenuItem>
            </>
          )}
          <DropdownMenuSeparator />
          <DropdownMenuItem className="text-destructive focus:text-destructive" onSelect={() => setResetOpen(true)}>
            <RotateCcw aria-hidden className="mr-2 h-4 w-4" />
            Reset sheet
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="modal-responsive max-h-[85dvh] overflow-y-auto sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Revision schedule</DialogTitle>
          </DialogHeader>
          {/* mounted only while open, so every opening starts from the saved schedule */}
          <RevisionScheduleForm intervals={intervals} pathId={pathId} onDone={() => setOpen(false)} />
        </DialogContent>
      </Dialog>
      <ResetProgressDialog open={resetOpen} pathId={pathId} onOpenChange={setResetOpen} />
    </>
  );
}
