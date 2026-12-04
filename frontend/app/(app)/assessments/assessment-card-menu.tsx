"use client";

import { useState } from "react";
import Link from "next/link";
import { toast } from "sonner";
import { MoreVertical, Settings, Users, ArrowRightLeft } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@nayanjaiswal1/kit/ui/label";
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
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { setAssessmentStatusAction, assignAssessmentAction } from "@/app/(app)/assessments/actions";
import { ASSESSMENT_MANUAL_STATUS_OPTIONS } from "@/lib/constants";
import ROUTES from "@/lib/routes";
import type { Assessment } from "@/lib/assessments/types";
import type { Group } from "@/lib/server/groups";

interface AssessmentCardMenuProps {
  assessment: Assessment;
  groups: Group[];
}

// Row-level actions for the assessment list. "Edit settings" jumps
// straight to the config editor (not the question builder, which stays a
// click on the card title); status moves and group assignment happen inline.
export function AssessmentCardMenu({ assessment, groups }: AssessmentCardMenuProps) {
  const [ui, setUi] = useState<{ dialog: "assign" | "status" | null; targetStatus: string | null; pending: boolean }>({
    dialog: null,
    targetStatus: null,
    pending: false,
  });
  const [selectedGroups, setSelectedGroups] = useState<string[]>([]);

  const statusOptions = ASSESSMENT_MANUAL_STATUS_OPTIONS.filter((o) => o.value !== assessment.status);
  const targetOption = ASSESSMENT_MANUAL_STATUS_OPTIONS.find((o) => o.value === ui.targetStatus);

  const closeDialog = () => setUi({ dialog: null, targetStatus: null, pending: false });

  const confirmStatusChange = async () => {
    if (!ui.targetStatus) return;
    setUi((s) => ({ ...s, pending: true }));
    const res = await setAssessmentStatusAction(assessment.id, ui.targetStatus);
    if (res.error) {
      toast.error(res.error);
      setUi((s) => ({ ...s, pending: false }));
      return;
    }
    toast.success(`Moved to ${targetOption?.label ?? ui.targetStatus}.`);
    closeDialog();
  };

  const toggleGroup = (id: string, on: boolean) =>
    setSelectedGroups((prev) => (on ? [...prev, id] : prev.filter((b) => b !== id)));

  const confirmAssign = async () => {
    setUi((s) => ({ ...s, pending: true }));
    const res = await assignAssessmentAction(assessment.id, "group", selectedGroups);
    if (res.error) {
      toast.error(res.error);
      setUi((s) => ({ ...s, pending: false }));
      return;
    }
    toast.success("Assigned to groups.");
    setSelectedGroups([]);
    closeDialog();
  };

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            aria-label={`${assessment.title} options`}
            className="touch-target shrink-0"
            size="icon"
            variant="ghost"
            onClick={(e) => e.stopPropagation()}
          >
            <MoreVertical aria-hidden className="h-4 w-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" onClick={(e) => e.stopPropagation()}>
          <DropdownMenuItem asChild>
            <Link href={ROUTES.assessmentEditSettings(assessment.id)}>
              <Settings aria-hidden className="h-4 w-4" /> Edit settings
            </Link>
          </DropdownMenuItem>
          <DropdownMenuItem
            disabled={groups.length === 0}
            onSelect={() => {
              setSelectedGroups([]);
              setUi({ dialog: "assign", targetStatus: null, pending: false });
            }}
          >
            <Users aria-hidden className="h-4 w-4" /> Assign to group
          </DropdownMenuItem>
          {statusOptions.length > 0 && (
            <>
              <DropdownMenuSeparator />
              <DropdownMenuSub>
                <DropdownMenuSubTrigger>
                  <ArrowRightLeft aria-hidden className="h-4 w-4" /> Move to…
                </DropdownMenuSubTrigger>
                <DropdownMenuSubContent>
                  {statusOptions.map((o) => (
                    <DropdownMenuItem
                      key={o.value}
                      onSelect={() => setUi({ dialog: "status", targetStatus: o.value, pending: false })}
                    >
                      {o.label}
                    </DropdownMenuItem>
                  ))}
                </DropdownMenuSubContent>
              </DropdownMenuSub>
            </>
          )}
        </DropdownMenuContent>
      </DropdownMenu>

      <Dialog open={ui.dialog === "assign"} onOpenChange={(open) => !open && closeDialog()}>
        <DialogContent className="modal-responsive sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Assign &quot;{assessment.title}&quot; to groups</DialogTitle>
          </DialogHeader>
          <div className="flex flex-wrap gap-3">
            {groups.map((b) => (
              <Label className="card-base flex cursor-pointer items-center gap-2 p-3 font-normal" key={b.id}>
                <Checkbox
                  checked={selectedGroups.includes(b.id)}
                  disabled={ui.pending}
                  onCheckedChange={(c) => toggleGroup(b.id, Boolean(c))}
                />
                {b.name} <span className="text-xs text-muted-foreground">({b.member_count})</span>
              </Label>
            ))}
          </div>
          <DialogFooter>
            <Button disabled={ui.pending} type="button" variant="outline" onClick={closeDialog}>
              Cancel
            </Button>
            <Button disabled={ui.pending || selectedGroups.length === 0} onClick={confirmAssign}>
              {ui.pending ? "Assigning…" : `Assign ${selectedGroups.length > 0 ? `(${selectedGroups.length})` : ""}`}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <AlertDialog open={ui.dialog === "status"} onOpenChange={(open) => !open && closeDialog()}>
        <AlertDialogContent className="modal-responsive">
          <AlertDialogHeader>
            <AlertDialogTitle>Move to {targetOption?.label}?</AlertDialogTitle>
            <AlertDialogDescription>
              {targetOption?.description}
              {(assessment.status === "active" || assessment.status === "published") &&
                " This assessment currently has students actively taking it — moving it will change what they see immediately."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={ui.pending}>Cancel</AlertDialogCancel>
            <AlertDialogAction disabled={ui.pending} onClick={confirmStatusChange}>
              {ui.pending ? "Moving…" : "Move"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
