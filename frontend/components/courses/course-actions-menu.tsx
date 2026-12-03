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
} from "@/components/ui/alert-dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { archiveCourseAction, unenrollCourseAction } from "@/app/(app)/courses/actions";
import { COURSE_ENROLLMENT_COPY as COPY } from "@/lib/constants";
import ROUTES from "@/lib/routes";

interface CourseActionsMenuProps {
  courseId: string;
  archived: boolean;
  isFree: boolean;
}

/** Learner's course menu: archive/unarchive (access and progress stay) and unenroll (deletes progress, free courses only). */
export function CourseActionsMenu({ courseId, archived, isFree }: CourseActionsMenuProps) {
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
        toast.error(result.error ?? COPY.ARCHIVE_ERROR);
        return;
      }
      toast.success(next ? COPY.ARCHIVED_TOAST : COPY.UNARCHIVED_TOAST);
    });
  }

  function unenroll() {
    startTransition(async () => {
      const result = await unenrollCourseAction(courseId);
      if (!result.ok) {
        toast.error(result.error ?? COPY.UNENROLL_ERROR);
        return;
      }
      toast.success(COPY.UNENROLLED_TOAST);
      router.push(ROUTES.COURSES);
    });
  }

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button aria-label={COPY.OPTIONS_LABEL} className="touch-target shrink-0" disabled={pending} size="icon" variant="ghost">
            <MoreVertical aria-hidden className="h-4 w-4" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="max-w-64">
          <DropdownMenuItem onSelect={toggleArchive}>{isArchived ? COPY.UNARCHIVE : COPY.ARCHIVE}</DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem disabled={!isFree} className="text-destructive focus:text-destructive" onSelect={() => setConfirmOpen(true)}>
            {COPY.UNENROLL}
          </DropdownMenuItem>
          {!isFree && <DropdownMenuLabel className="font-normal text-muted-foreground">{COPY.PAID_HINT}</DropdownMenuLabel>}
        </DropdownMenuContent>
      </DropdownMenu>
      <AlertDialog open={confirmOpen} onOpenChange={setConfirmOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{COPY.CONFIRM_TITLE}</AlertDialogTitle>
            <AlertDialogDescription>{COPY.CONFIRM_BODY}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction onClick={unenroll}>{COPY.UNENROLL}</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
