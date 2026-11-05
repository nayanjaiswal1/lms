"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { DurationField } from "@/components/paths/duration-field";
import { updatePathAction } from "@/lib/paths/actions";
import type { LearningPath } from "@/lib/server/paths";

interface EditPathDialogProps {
  path: Pick<LearningPath, "id" | "name" | "description" | "duration_days">;
  onClose: () => void;
}

/** Owner-only editor for a path's name, description and length. Mount it only while open. */
export function EditPathDialog({ path, onClose }: EditPathDialogProps) {
  const [form, setForm] = useState({ name: path.name, description: path.description ?? "", durationDays: path.duration_days ?? 0 });
  const [pending, setPending] = useState(false);

  async function save(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setPending(true);
    const result = await updatePathAction(path.id, {
      name: form.name.trim(),
      description: form.description.trim(),
      duration_days: form.durationDays,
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
          <DurationField disabled={pending} id="path-edit-duration" initialDays={path.duration_days} onChange={(days) => setForm((f) => ({ ...f, durationDays: days }))} />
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
