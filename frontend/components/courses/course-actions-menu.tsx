"use client";

import { useOptimistic, useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { MoreVertical } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@nayanjaiswal1/kit/ui/alert-dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@nayanjaiswal1/kit/ui/dropdown-menu";
import { archiveCourseAction, unenrollCourseAction } from "@/app/(app)/courses/actions";
import { COURSE_ENROLLMENT_COPY as COPY } from "@/lib/constants";
import { useI18n } from "@/lib/i18n/context";

interface CourseActionsMenuProps {
  courseId: string;
  archived: boolean;
  isFree: boolean;
}

export function CourseActionsMenu({ courseId, archived, isFree }: CourseActionsMenuProps) {
  const { t, text } = useI18n();
  const router = useRouter();
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [pending, startTransition] = useTransition();
  const [isArchived, setArchivedOptimistic] = useOptimistic(archived);

  function toggleArchive() {
    const next = !isArchived;
    startTransition(async () => {
      setArchivedOptimistic(next);
      const result = await archiveCourseAction(courseId, next);
      if (!result.ok) {
        toast.error(text(result.error ?? COPY.ARCHIVE_ERROR));
        return;
      }
      toast.success(t(next ? COPY.ARCHIVED_TOAST : COPY.UNARCHIVED_TOAST));
    });
  }

  function unenroll() {
    startTransition(async () => {
      const result = await unenrollCourseAction(courseId);
      if (!result.ok) {
        toast.error(text(result.error ?? COPY.UNENROLL_ERROR));
        return;
      }
      toast.success(t(COPY.UNENROLLED_TOAST));
      router.refresh();
    });
  }

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button aria-label={t(COPY.OPTIONS_LABEL)} className="touch-target shrink-0" disabled={pending} size="icon" variant="ghost">
            <MoreVertical aria-hidden className="h-4 w-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="max-w-64">
          <DropdownMenuItem onSelect={toggleArchive}>{t(isArchived ? COPY.UNARCHIVE : COPY.ARCHIVE)}</DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem disabled={!isFree} className="text-destructive focus:text-destructive" onSelect={() => setConfirmOpen(true)}>
            {t(COPY.UNENROLL)}
          </DropdownMenuItem>
          {!isFree && <DropdownMenuLabel className="font-normal text-muted-foreground">{t(COPY.PAID_HINT)}</DropdownMenuLabel>}
        </DropdownMenuContent>
      </DropdownMenu>
      <AlertDialog open={confirmOpen} onOpenChange={setConfirmOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t(COPY.CONFIRM_TITLE)}</AlertDialogTitle>
            <AlertDialogDescription>{t(COPY.CONFIRM_BODY)}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t("Cancel")}</AlertDialogCancel>
            <AlertDialogAction onClick={unenroll}>{t(COPY.UNENROLL)}</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
