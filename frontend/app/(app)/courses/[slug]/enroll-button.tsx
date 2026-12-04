"use client";

import { useTransition } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";

import { FocusCheckDialog } from "@/components/shared/focus-check-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { enrollAction } from "@/lib/courses/actions";
import { useFocusCheck } from "@/lib/learning-load/use-focus-check";

interface EnrollButtonProps {
  courseId: string;
  title: string;
}

/** Free enrollment, after the "add one more?" check when the learner already has several in progress. */
export function EnrollButton({ courseId, title }: EnrollButtonProps) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const focus = useFocusCheck();

  function enroll() {
    startTransition(async () => {
      if (!(await focus.confirm(title, "Enroll"))) return;
      const result = await enrollAction(courseId);
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't enroll you. Please try again.");
        return;
      }
      router.refresh();
    });
  }

  return (
    <>
      <Button className="w-full" disabled={pending} size="lg" onClick={enroll}>
        {pending ? "Enrolling…" : "Enroll for free"}
      </Button>
      <FocusCheckDialog {...focus.dialog} />
    </>
  );
}
