"use client";

import { useActionState } from "react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { ItemField, ItemSelect, PlanFields } from "@/components/paths/path-item-fields";
import { DIFFICULTY_OPTIONS, PATH_ITEM_LIMITS, PATH_ITEM_TYPE_OPTIONS, PATH_PLAN_COPY } from "@/lib/constants";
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

/** Owner-only editor for every field of an item: title, type, difficulty, category, phase, milestone, link, details, day, cue and minutes. Mount it only while open. */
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
          <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
            <ItemSelect defaultValue={item.item_type} disabled={pending} id={`${prefix}-type`} label={PATH_PLAN_COPY.typeLabel} name="item_type" options={PATH_ITEM_TYPE_OPTIONS} />
            <ItemSelect defaultValue={item.difficulty} disabled={pending} id={`${prefix}-difficulty`} label={PATH_PLAN_COPY.difficultyLabel} name="difficulty" options={DIFFICULTY_OPTIONS} />
            <ItemField
              defaultValue={item.category ?? undefined}
              disabled={pending}
              error={errors?.category}
              id={`${prefix}-category`}
              label={PATH_PLAN_COPY.categoryLabel}
              maxLength={PATH_ITEM_LIMITS.categoryMax}
              name="category"
            />
          </div>
          <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
            <ItemField
              defaultValue={item.group_path?.[0]}
              disabled={pending}
              error={errors?.group_path}
              id={`${prefix}-phase`}
              label={PATH_PLAN_COPY.phaseLabel}
              maxLength={PATH_ITEM_LIMITS.titleMax}
              name="phase"
            />
            <ItemField
              defaultValue={item.group_path?.[1]}
              disabled={pending}
              id={`${prefix}-milestone`}
              label={PATH_PLAN_COPY.milestoneLabel}
              maxLength={PATH_ITEM_LIMITS.titleMax}
              name="milestone"
            />
          </div>
          <ItemField
            defaultValue={item.external_url ?? undefined}
            disabled={pending}
            error={errors?.external_url}
            id={`${prefix}-url`}
            label="Link"
            name="external_url"
            type="url"
          />
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs text-muted-foreground" htmlFor={`${prefix}-description`}>
              {PATH_PLAN_COPY.descriptionLabel}
            </Label>
            <Textarea
              aria-invalid={errors?.description ? true : undefined}
              defaultValue={item.description ?? undefined}
              disabled={pending}
              id={`${prefix}-description`}
              name="description"
              rows={4}
            />
            {errors?.description && (
              <p className="text-xs text-destructive" role="alert">
                {errors.description}
              </p>
            )}
          </div>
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
