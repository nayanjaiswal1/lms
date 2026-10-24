"use client";

import { useState } from "react";
import Link from "next/link";
import { Settings2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { RevisionScheduleForm } from "@/components/sheets/revision-schedule-form";
import { useRevisionSchedule } from "@/components/sheets/revision-schedule-context";
import { useNotesPanel } from "@/components/sheets/notes-panel-context";

interface RevisionSettingsProps {
  isOwner: boolean;
  isEditMode: boolean;
  toggleEditModeHref: string;
}

export function RevisionSettings({ isOwner, isEditMode, toggleEditModeHref }: RevisionSettingsProps) {
  const [open, setOpen] = useState(false);
  const { sheetId, intervals } = useRevisionSchedule();
  const notesPanel = useNotesPanel();

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button aria-label="Sheet settings" className="touch-target" size="icon" variant="ghost">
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
        </DropdownMenuContent>
      </DropdownMenu>

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="modal-responsive max-h-[85dvh] overflow-y-auto sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Revision schedule</DialogTitle>
          </DialogHeader>
          {/* mounted only while open, so every opening starts from the saved schedule */}
          <RevisionScheduleForm intervals={intervals} sheetId={sheetId} onDone={() => setOpen(false)} />
        </DialogContent>
      </Dialog>
    </>
  );
}
