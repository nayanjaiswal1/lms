"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@nayanjaiswal1/kit/ui/dialog";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { ItemSelect } from "@/components/paths/path-item-fields";
import { SKILL_LEVEL_OPTIONS } from "@/lib/constants";
import { DurationField } from "@/components/paths/duration-field";
import { formString } from "@nayanjaiswal1/kit/lib/form-data";
import { updatePathAction } from "@/lib/paths/actions";
import type { LearningPath } from "@/lib/server/paths";

interface EditPathDialogProps {
  path: Pick<LearningPath, "id" | "name" | "description" | "duration_days" | "target_role" | "skill_level" | "shared_start_on">;
  onClose: () => void;
}

export function EditPathDialog({ path, onClose }: EditPathDialogProps) {
  const [form, setForm] = useState({ name: path.name, description: path.description ?? "", durationDays: path.duration_days ?? 0, targetRole: path.target_role ?? "" });
  const [pending, setPending] = useState(false);

  async function save(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const data = new FormData(e.currentTarget);
    const skill = formString(data, "skill_level");
    const skillLevel = SKILL_LEVEL_OPTIONS.find((o) => o.value === skill)?.value ?? "";
    setPending(true);
    const result = await updatePathAction(path.id, {
      name: form.name.trim(),
      description: form.description.trim(),
      duration_days: form.durationDays,
      target_role: form.targetRole.trim(),
      skill_level: skillLevel,
      shared_start_on: formString(data, "shared_start_on"),
    });
    setPending(false);
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't update this path.");
      return;
    }
    toast.success("Path updated.");
    onClose();
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="modal-responsive sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Edit path</DialogTitle>
        </DialogHeader>
        <form className="form-stack" onSubmit={save}>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="path-edit-name">Name</Label>
            <Input required disabled={pending} id="path-edit-name" value={form.name} onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))} />
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="path-edit-description">Description</Label>
            <Textarea disabled={pending} id="path-edit-description" rows={3} value={form.description} onChange={(e) => setForm((f) => ({ ...f, description: e.target.value }))} />
          </div>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="path-edit-role">Target role</Label>
              <Input disabled={pending} id="path-edit-role" maxLength={200} value={form.targetRole} onChange={(e) => setForm((f) => ({ ...f, targetRole: e.target.value }))} />
            </div>
            <ItemSelect defaultValue={path.skill_level} disabled={pending} id="path-edit-skill" label="Skill level" name="skill_level" options={SKILL_LEVEL_OPTIONS} />
          </div>
          <DurationField disabled={pending} id="path-edit-duration" initialDays={path.duration_days} onChange={(days) => setForm((f) => ({ ...f, durationDays: days }))} />
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="path-edit-shared-start">Shared start date</Label>
            <Input aria-describedby="path-edit-shared-start-help" defaultValue={path.shared_start_on ?? ""} disabled={pending} id="path-edit-shared-start" name="shared_start_on" type="date" />
            <p className="text-xs text-muted-foreground" id="path-edit-shared-start-help">
              Everyone who joins from now on starts on this day. Leave it empty to let people start when they join.
            </p>
          </div>
          <DialogFooter>
            <Button disabled={pending} type="button" variant="outline" onClick={onClose}>
              Cancel
            </Button>
            <Button disabled={pending} type="submit">
              {pending ? "Saving…" : "Save"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
