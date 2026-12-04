"use client";

import * as React from "react";
import { useSelectedLayoutSegment } from "next/navigation";
import { useQueryState } from "nuqs";
import { toast } from "sonner";
import { Users } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { assignAssessmentAction } from "@/app/(app)/assessments/actions";
import { selectedGroupsParam } from "@/app/(app)/assessments/[id]/edit/selected-groups-param";

interface AssignActionProps {
  assessmentId: string;
}

export function AssignAction({ assessmentId }: AssignActionProps) {
  const segment = useSelectedLayoutSegment();
  const [selected] = useQueryState("selected", selectedGroupsParam);
  const [busy, setBusy] = React.useState(false);

  if (segment !== "groups") return null;

  const assign = async () => {
    setBusy(true);
    const res = await assignAssessmentAction(assessmentId, "group", selected);
    setBusy(false);
    if (res.error) {
      toast.error(res.error);
      return;
    }
    toast.success("Assigned to groups.");
  };

  return (
    <Button disabled={busy || selected.length === 0} onClick={assign}>
      <Users /> Assign {selected.length > 0 ? `(${selected.length})` : ""}
    </Button>
  );
}
