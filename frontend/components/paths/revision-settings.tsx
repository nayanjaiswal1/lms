"use client";

import { useRef, useState } from "react";
import Link from "next/link";
import { Download, RotateCcw, Settings2, Upload } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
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
import { useImportProgress } from "@/components/paths/use-import-progress";
import { downloadExport } from "@/lib/paths/progress-export";
import type { PathItem } from "@/lib/server/paths";

interface RevisionSettingsProps {
  isOwner: boolean;
  isEditMode: boolean;
  toggleEditModeHref: string;
  slug: string;
  /** The sheet's problems as shown now (queued changes included): what Export and the reset backup contain. */
  items: PathItem[];
}

export function RevisionSettings({ isOwner, isEditMode, toggleEditModeHref, slug, items }: RevisionSettingsProps) {
  const [open, setOpen] = useState(false);
  const [resetOpen, setResetOpen] = useState(false);
  const { pathId, intervals } = useRevisionSchedule();
  const notesPanel = useNotesPanel();
  const importProgress = useImportProgress(pathId, items);
  const fileInput = useRef<HTMLInputElement>(null);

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
          <DropdownMenuItem onSelect={() => downloadExport(slug, items)}>
            <Download aria-hidden className="mr-2 h-4 w-4" />
            Export progress
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => fileInput.current?.click()}>
            <Upload aria-hidden className="mr-2 h-4 w-4" />
            Import progress
          </DropdownMenuItem>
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
      <Input
        ref={fileInput}
        accept="application/json,.json"
        aria-label="Progress backup file"
        className="hidden"
        type="file"
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = ""; // picking the same file again must still fire
          if (file) void importProgress(file);
        }}
      />
      <ResetProgressDialog open={resetOpen} items={items} pathId={pathId} slug={slug} onOpenChange={setResetOpen} />
    </>
  );
}
