"use client";

import { useState, useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@/components/ui/form";
import { FormSwitchField } from "@/components/ui/form-switch-field";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { setRecapAction } from "@/lib/recap/actions";
import { NOTIFICATION_LABELS, RECAP_PROMPT_COPY } from "@/lib/constants";

const schema = z.object({ nightly: z.boolean(), weekly: z.boolean() });
type FormData = z.infer<typeof schema>;

interface RecapOptInDialogProps {
  askNightly: boolean;
  askWeekly: boolean;
}

// Shown right after a student's first enrollment or path subscription (see
// RecapOptInGate), once per question. Both switches start on; Save stores the
// answers on the account in one request, so it is never asked twice. Closing
// without saving only hides it for this visit.
export function RecapOptInDialog({ askNightly, askWeekly }: RecapOptInDialogProps) {
  const [open, setOpen] = useState(true);
  const [isPending, startTransition] = useTransition();
  const form = useForm<FormData>({ resolver: zodResolver(schema), defaultValues: { nightly: true, weekly: true } });

  function save(data: FormData) {
    startTransition(async () => {
      const result = await setRecapAction({
        ...(askNightly && { nightly: data.nightly }),
        ...(askWeekly && { weekly: data.weekly }),
      });
      if (!result.ok) {
        toast.error(result.error ?? RECAP_PROMPT_COPY.error);
        return;
      }
      toast.success(RECAP_PROMPT_COPY.saved);
      setOpen(false);
    });
  }

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>{RECAP_PROMPT_COPY.title}</DialogTitle>
          <DialogDescription>{RECAP_PROMPT_COPY.description}</DialogDescription>
        </DialogHeader>
        <Form {...form}>
          <form className="form-stack" onSubmit={form.handleSubmit(save)}>
            {askNightly && (
              <FormSwitchField
                control={form.control}
                description={NOTIFICATION_LABELS.dailyRecapDescription}
                label={NOTIFICATION_LABELS.dailyRecap}
                name="nightly"
              />
            )}
            {askWeekly && (
              <FormSwitchField
                control={form.control}
                description={RECAP_PROMPT_COPY.weeklyDescription}
                label={NOTIFICATION_LABELS.weeklyRecap}
                name="weekly"
              />
            )}
            <DialogFooter>
              <Button disabled={isPending} type="button" variant="outline" onClick={() => setOpen(false)}>
                {RECAP_PROMPT_COPY.later}
              </Button>
              <Button disabled={isPending} type="submit">
                {RECAP_PROMPT_COPY.save}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
