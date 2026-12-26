"use client";

import { useTransition } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";

import { FocusCheckDialog } from "@/components/shared/focus-check-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { enrollAction } from "@/lib/courses/actions";
import type { MessageKey } from "@/lib/i18n/messages/en";
import { useFocusCheck } from "@/lib/learning-load/use-focus-check";
import { useI18n } from "@/lib/i18n/context";

interface EnrollButtonProps {
  courseId: string;
  title: string;
  label?: MessageKey;
}

export function EnrollButton({ courseId, title, label = "Enroll for free" }: EnrollButtonProps) {
  const { t, text } = useI18n();
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const focus = useFocusCheck();

  function enroll() {
    startTransition(async () => {
      if (!(await focus.confirm(title, "Enroll"))) return;
      const result = await enrollAction(courseId);
      if (!result.ok) {
        toast.error(text(result.error ?? "Couldn't enroll you. Please try again."));
        return;
      }
      router.refresh();
    });
  }

  return (
    <>
      <Button className="w-full" disabled={pending} size="lg" onClick={enroll}>
        {pending && !focus.dialog.request ? t("Enrolling…") : t(label)}
      </Button>
      <FocusCheckDialog {...focus.dialog} />
    </>
  );
}
