"use client";

import { useTransition } from "react";
import { ArchiveRestore } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { archiveCourseAction } from "@/app/(app)/courses/actions";
import { COURSE_ENROLLMENT_COPY as COPY } from "@/lib/constants";
import { useI18n } from "@/lib/i18n/context";

interface UnarchiveButtonProps {
  courseId: string;
  courseTitle: string;
}

export function UnarchiveButton({ courseId, courseTitle }: UnarchiveButtonProps) {
  const { t, text } = useI18n();
  const [pending, startTransition] = useTransition();

  function unarchive() {
    startTransition(async () => {
      const result = await archiveCourseAction(courseId, false);
      if (!result.ok) {
        toast.error(text(result.error ?? COPY.ARCHIVE_ERROR));
        return;
      }
      toast.success(t(COPY.UNARCHIVED_TOAST));
    });
  }

  return (
    <Button aria-label={t("Unarchive {title}", { title: courseTitle })} disabled={pending} size="sm" type="button" variant="outline" onClick={unarchive}>
      <ArchiveRestore aria-hidden className="me-2 h-4 w-4" />
      {t("Unarchive")}
    </Button>
  );
}
