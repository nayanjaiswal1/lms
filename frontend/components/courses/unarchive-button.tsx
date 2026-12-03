"use client";

import { useTransition } from "react";
import { ArchiveRestore } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { archiveCourseAction } from "@/app/(app)/courses/actions";
import { COURSE_ENROLLMENT_COPY as COPY } from "@/lib/constants";

interface UnarchiveButtonProps {
  courseId: string;
  courseTitle: string;
}

/** Restores an archived enrollment; the row leaves the list when the action revalidates the page. */
export function UnarchiveButton({ courseId, courseTitle }: UnarchiveButtonProps) {
  const [pending, startTransition] = useTransition();

  function unarchive() {
    startTransition(async () => {
      const result = await archiveCourseAction(courseId, false);
      if (!result.ok) {
        toast.error(result.error ?? COPY.ARCHIVE_ERROR);
        return;
      }
      toast.success(COPY.UNARCHIVED_TOAST);
    });
  }

  return (
    <Button aria-label={`Unarchive ${courseTitle}`} disabled={pending} size="sm" type="button" variant="outline" onClick={unarchive}>
      <ArchiveRestore aria-hidden className="mr-2 h-4 w-4" />
      Unarchive
    </Button>
  );
}
