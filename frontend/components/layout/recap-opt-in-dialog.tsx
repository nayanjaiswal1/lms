"use client";

import { useState, useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormSwitchField } from "@nayanjaiswal1/kit/ui/form-switch-field";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@nayanjaiswal1/kit/ui/dialog";
import { setRecapAction, snoozeRecapPromptAction } from "@/lib/recap/actions";
import { NOTIFICATION_LABELS, RECAP_PROMPT_COPY } from "@/lib/constants";
import { useI18n } from "@/lib/i18n/context";

const schema = z.object({ nightly: z.boolean(), weekly: z.boolean() });
type FormData = z.infer<typeof schema>;

interface RecapOptInDialogProps {
  askNightly: boolean;
  askWeekly: boolean;
}

export function RecapOptInDialog({ askNightly, askWeekly }: RecapOptInDialogProps) {
  const { t, text } = useI18n();
  const [open, setOpen] = useState(true);
  const [isPending, startTransition] = useTransition();
  const form = useForm<FormData>({ resolver: zodResolver(schema), defaultValues: { nightly: false, weekly: false } });

  function dismiss(next: boolean) {
    if (next) return;
    setOpen(false);
    if (!isPending) void snoozeRecapPromptAction();
  }

  function save(data: FormData) {
    startTransition(async () => {
      const result = await setRecapAction({
        ...(askNightly && { nightly: data.nightly }),
        ...(askWeekly && { weekly: data.weekly }),
      });
      if (!result.ok) {
        toast.error(text(result.error ?? RECAP_PROMPT_COPY.error));
        return;
      }
      toast.success(t(RECAP_PROMPT_COPY.saved));
      setOpen(false);
    });
  }

  return (
    <Dialog open={open} onOpenChange={dismiss}>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>{t(RECAP_PROMPT_COPY.title)}</DialogTitle>
          <DialogDescription>{t(RECAP_PROMPT_COPY.description)}</DialogDescription>
        </DialogHeader>
        <Form {...form}>
          <form className="form-stack" onSubmit={form.handleSubmit(save)}>
            {askNightly && (
              <FormSwitchField
                control={form.control}
                description={t(NOTIFICATION_LABELS.dailyRecapDescription)}
                label={t(NOTIFICATION_LABELS.dailyRecap)}
                name="nightly"
              />
            )}
            {askWeekly && (
              <FormSwitchField
                control={form.control}
                description={t(RECAP_PROMPT_COPY.weeklyDescription)}
                label={t(NOTIFICATION_LABELS.weeklyRecap)}
                name="weekly"
              />
            )}
            <DialogFooter>
              <Button disabled={isPending} type="button" variant="outline" onClick={() => dismiss(false)}>
                {t(RECAP_PROMPT_COPY.later)}
              </Button>
              <Button disabled={isPending} type="submit">
                {t(RECAP_PROMPT_COPY.save)}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
