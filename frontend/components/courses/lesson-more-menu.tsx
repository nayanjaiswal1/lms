"use client";

import { MoreVertical } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from "@nayanjaiswal1/kit/ui/dropdown-menu";
import { useHideKnowledgeChecks, useSetHideKnowledgeChecks } from "@/lib/courses/knowledge-check-settings";
import { ReportContentButton } from "@/components/shared/report-content-button";

interface LessonMoreMenuProps {
  moduleId: string;
  hasKnowledgeChecks: boolean;
}

export function LessonMoreMenu({ moduleId, hasKnowledgeChecks }: LessonMoreMenuProps) {
  const hidden = useHideKnowledgeChecks();
  const setHideKnowledgeChecks = useSetHideKnowledgeChecks();
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button aria-label="Lesson actions" className="touch-target shrink-0" size="icon" variant="ghost">
          <MoreVertical aria-hidden className="h-4 w-4" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        {hasKnowledgeChecks && (
          <DropdownMenuCheckboxItem checked={!hidden} onCheckedChange={(v) => setHideKnowledgeChecks(!v)}>
            Show knowledge checks
          </DropdownMenuCheckboxItem>
        )}
        <ReportContentButton asMenuItem contentId={moduleId} contentType="course_module" />
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
