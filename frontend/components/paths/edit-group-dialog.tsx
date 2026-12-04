"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { ItemField } from "@/components/paths/path-item-fields";
import { PATH_ITEM_LIMITS, PATH_PLAN_COPY } from "@/lib/constants";
import { formString } from "@/lib/form-data";
import { updateGroupAction } from "@/lib/paths/actions";
import type { GroupMeta } from "@/lib/server/paths";

interface EditGroupDialogProps {
  pathId: string;
  /** [phase] or [phase, milestone]. */
  groupPath: string[];
  meta?: GroupMeta;
  onClose: () => void;
}

/** Owner-only editor for a phase or milestone: name, description and span. Mount it only while open. */
export function EditGroupDialog({ pathId, groupPath, meta, onClose }: EditGroupDialogProps) {
  const isPhase = groupPath.length === 1;
  const current = groupPath[groupPath.length - 1];
  const [pending, setPending] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});

  async function save(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const fd = new FormData(e.currentTarget);
    const name = formString(fd, "name").trim();
    const span = formString(fd, "span").trim();
    const next: Record<string, string> = {};
    if (!name) next.name = PATH_PLAN_COPY.groupNameRequired;
    else if (name.includes("/")) next.name = PATH_PLAN_COPY.groupInvalid;
    if (span && !/^\d{1,4}$/.test(span)) next.span = PATH_PLAN_COPY.groupSpanInvalid;
    setErrors(next);
    if (Object.keys(next).length > 0) return;

    setPending(true);
    const spanValue = span ? Number(span) : 0;
    const result = await updateGroupAction(pathId, {
      path: groupPath,
      name,
      description: formString(fd, "description").trim(),
      ...(isPhase ? { estimated_weeks: spanValue } : { estimated_hours: spanValue }),
    });
    setPending(false);
    if (!result.ok) {
      setErrors({ ...result.fieldErrors, name: result.fieldErrors?.name ?? result.error ?? "" });
      return;
    }
    toast.success(PATH_PLAN_COPY.groupSaved);
    onClose();
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="modal-responsive sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{isPhase ? PATH_PLAN_COPY.editPhase : PATH_PLAN_COPY.editMilestone}</DialogTitle>
        </DialogHeader>
        <form className="form-stack" onSubmit={save}>
          <ItemField defaultValue={current} disabled={pending} error={errors.name} id="group-name" label={PATH_PLAN_COPY.groupName} maxLength={PATH_ITEM_LIMITS.titleMax} name="name" required />
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs text-muted-foreground" htmlFor="group-description">
              {PATH_PLAN_COPY.groupDescription}
            </Label>
            <Textarea defaultValue={meta?.description ?? undefined} disabled={pending} id="group-description" name="description" rows={3} />
          </div>
          <ItemField
            defaultValue={(isPhase ? meta?.estimated_weeks : meta?.estimated_hours) ?? undefined}
            disabled={pending}
            error={errors.span}
            id="group-span"
            inputMode="numeric"
            label={isPhase ? PATH_PLAN_COPY.groupWeeks : PATH_PLAN_COPY.groupHours}
            name="span"
          />
          <DialogFooter>
            <Button disabled={pending} type="button" variant="ghost" onClick={onClose}>
              {PATH_PLAN_COPY.cancel}
            </Button>
            <Button disabled={pending} type="submit">
              {pending ? PATH_PLAN_COPY.saving : PATH_PLAN_COPY.save}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
