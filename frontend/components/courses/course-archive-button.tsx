"use client";

import { ActionButton } from "@/components/cohort/action-button";
import { archiveCourseAction, restoreCourseAction } from "@/lib/courses/actions";
import ROUTES from "@/lib/routes";

interface CourseArchiveButtonProps {
  courseId: string;
  title: string;
  archived: boolean;
}

export function CourseArchiveButton({ courseId, title, archived }: CourseArchiveButtonProps) {
  if (archived) {
    return (
      <ActionButton run={() => restoreCourseAction(courseId)} success="Course restored as a draft." variant="outline">
        Restore course
      </ActionButton>
    );
  }
  return (
    <ActionButton
      className="text-destructive hover:text-destructive"
      confirm={{
        title: `Archive ${title}?`,
        description: "Students can no longer open or enroll in it. Their progress is kept, and you can restore the course from this page.",
        label: "Archive course",
      }}
      run={() => archiveCourseAction(courseId)}
      success="Course archived."
      successHref={ROUTES.TEACH}
      variant="ghost"
    >
      Archive course
    </ActionButton>
  );
}
