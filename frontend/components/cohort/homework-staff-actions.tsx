"use client";

import { useState } from "react";
import { toast } from "sonner";
import { ActionButton } from "@/components/cohort/action-button";
import { allocateReviewsAction, deleteHomeworkAction } from "@/lib/cohort/actions";
import type { Homework } from "@/lib/cohort/types";
import ROUTES from "@/lib/routes";
import { useIsTutorOrg } from "@/lib/terminology-context";

interface HomeworkStaffActionsProps {
  groupId: string;
  homework: Homework;
}

export function HomeworkStaffActions({ groupId, homework }: HomeworkStaffActionsProps) {
  const [openedAt] = useState(() => Date.now());
  const tutor = useIsTutorOrg();

  async function allocate() {
    const result = await allocateReviewsAction(groupId, homework.id);
    if (result.data) {
      const { added, short } = result.data;
      toast.success(added === 1 ? "1 review assigned." : `${added} reviews assigned.`);
      if (short > 0) toast.warning(`Not enough work was handed in: ${short} ${short === 1 ? "student gets" : "students get"} fewer reviews.`);
    }
    return result;
  }

  return (
    <>
      {homework.peer_review_required && (
        <ActionButton disabled={Date.parse(homework.due_at) > openedAt} run={allocate} variant="outline">
          {homework.peer_allocated_at ? "Assign missing reviewers" : "Assign reviewers now"}
        </ActionButton>
      )}
      {homework.submitted === 0 && (
        <ActionButton
          confirm={{ title: "Delete this homework?", description: "Nobody has handed anything in yet. This can't be undone.", label: "Delete homework" }}
          run={() => deleteHomeworkAction(groupId, homework.id)}
          success="Homework deleted."
          successHref={tutor ? ROUTES.HOMEWORK : ROUTES.groupTab(groupId, "homework")}
          variant="ghost"
        >
          Delete
        </ActionButton>
      )}
    </>
  );
}
