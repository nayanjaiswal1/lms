"use client";

import * as React from "react";
import { X } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { unassignCourseAction } from "@/lib/groups/actions";

interface UnassignCourseButtonProps {
  groupId: string;
  courseId: string;
  courseTitle: string;
}

export function UnassignCourseButton({ groupId, courseId, courseTitle }: UnassignCourseButtonProps) {
  const [pending, setPending] = React.useState(false);

  async function handleUnassign() {
    setPending(true);
    const result = await unassignCourseAction(groupId, courseId);
    setPending(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success(`${courseTitle} unassigned from group.`);
  }

  return (
    <Button
      aria-label={`Unassign ${courseTitle} from group`}
      disabled={pending}
      size="icon"
      variant="ghost"
      onClick={handleUnassign}
    >
      <X aria-hidden className="h-4 w-4 text-destructive" />
    </Button>
  );
}
