"use client";

import { useState } from "react";
import { ListTree } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet";
import { CourseSidebar } from "@/components/courses/course-sidebar";
import type { CourseTree, ModuleProgress } from "@/lib/server/courses";

interface PracticeCourseMenuProps {
  course: CourseTree;
  currentModuleId: string;
  progress: ModuleProgress[];
  isEnrolled: boolean;
}

/** The course outline, in a drawer: the practice page has no sidebar of its own. */
export function PracticeCourseMenu(props: PracticeCourseMenuProps) {
  const [open, setOpen] = useState(false);

  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger asChild>
        <Button aria-label="Course contents" size="sm" title="Course contents" type="button" variant="ghost">
          <ListTree aria-hidden className="h-4 w-4" />
        </Button>
      </SheetTrigger>
      <SheetContent aria-describedby={undefined} className="w-80 max-w-full gap-0 bg-sidebar p-0 safe-inset" side="left">
        <SheetHeader className="border-b border-sidebar-border px-4 py-4">
          <SheetTitle className="text-sm">Course contents</SheetTitle>
        </SheetHeader>
        <div className="min-h-0 flex-1">
          <CourseSidebar {...props} progressClassName="" onNavigate={() => setOpen(false)} />
        </div>
      </SheetContent>
    </Sheet>
  );
}
