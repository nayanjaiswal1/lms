"use client";

import { useActionState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { ItemField, PlanFields } from "@/components/paths/path-item-fields";
import { PATH_ITEM_LIMITS, PATH_PLAN_COPY } from "@/lib/constants";
import { updatePathItemAction } from "@/lib/paths/actions";
import { readItemForm, type FieldErrors } from "@/lib/paths/plan";
import type { PathItem } from "@/lib/server/paths";

interface PathItemEditDialogProps {
  pathId: string;
  item: PathItem;
  onClose: () => void;
  /** Shows the edit on the row at once; React reverts it by itself if the save fails. */
  onOptimistic: (patch: Partial<PathItem>) => void;
}

interface State {
  error?: string;
  fieldErrors?: FieldErrors;
}

/** Owner-only editor for an item's title, link, day, cue and minutes. Mount it only while open. */
export function PathItemEditDialog({ pathId, item, onClose, onOptimistic }: PathItemEditDialogProps) {
  const [state, formAction, pending] = useActionState<State | null, FormData>(async (_prev, fd) => {
    const { values, errors } = readItemForm(fd);
    if (Object.keys(errors).length > 0) return { fieldErrors: errors };
    onOptimistic(values);
    const result = await updatePathItemAction(pathId, item.id, values);
    if (!result.ok) return { error: result.error, fieldErrors: result.fieldErrors };
    onClose();
    return null;
  }, null);

  const errors = state?.fieldErrors;
  const prefix = `edit-${item.id}`;
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>{PATH_PLAN_COPY.editItem}</DialogTitle>
        </DialogHeader>
        <form action={formAction} className="form-stack">
          <ItemField
            defaultValue={item.title}
            disabled={pending}
            error={errors?.title}
            id={`${prefix}-title`}
            label={PATH_PLAN_COPY.editTitle}
            maxLength={PATH_ITEM_LIMITS.titleMax}
            name="title"
            required
          />
          <ItemField
            defaultValue={item.external_url ?? undefined}
            disabled={pending}
            error={errors?.external_url}
            id={`${prefix}-url`}
            label="Link"
            name="external_url"
            type="url"
          />
          <PlanFields defaults={item} disabled={pending} errors={errors} idPrefix={prefix} />
          {state?.error && (
            <p className="text-sm text-destructive" role="alert">
              {state.error}
            </p>
          )}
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
