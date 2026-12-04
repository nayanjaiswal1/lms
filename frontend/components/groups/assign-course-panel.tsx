"use client";

import * as React from "react";
import { Plus, X, BookOpen } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useQueryState } from "nuqs";
import { assignCourseAction } from "@/lib/groups/actions";

interface CourseOption {
  id: string;
  title: string;
  slug: string;
  difficulty: string;
}

interface AssignCourseFormProps {
  groupId: string;
  courses: CourseOption[];
  assignedCourseIds: string[];
  onClose: () => void;
}

function AssignCourseForm({ groupId, courses, assignedCourseIds, onClose }: AssignCourseFormProps) {
  // Top-bar search drives this list (`?q=`).
  const [query] = useQueryState("q", { defaultValue: "" });
  const [submitting, setSubmitting] = React.useState(false);

  const assignedSet = new Set(assignedCourseIds);
  const eligible = courses.filter((c) => !assignedSet.has(c.id));
  const filtered = query.trim()
    ? eligible.filter((c) => c.title.toLowerCase().includes(query.toLowerCase()))
    : eligible;

  async function assign(courseId: string, title: string) {
    setSubmitting(true);
    const result = await assignCourseAction(groupId, courseId);
    setSubmitting(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success(`${title} assigned to group.`);
    onClose();
  }

  return (
    <div className="card-raised flex w-full flex-col gap-4 p-6">
      <div className="flex-between">
        <h2 className="subsection-title">Assign course</h2>
        <Button aria-label="Close assign course panel" size="icon" variant="ghost" onClick={onClose}>
          <X aria-hidden className="h-4 w-4" />
        </Button>
      </div>

      {eligible.length === 0 ? (
        <p className="text-sm text-muted-foreground">All courses are already assigned to this group.</p>
      ) : filtered.length === 0 ? (
        <p className="text-sm text-muted-foreground">No courses match your search.</p>
      ) : (
        /* eslint-disable jsx-a11y/prefer-tag-over-role -- each row keeps an inline Assign button, so a native select can't deliver this UI */
        <ul
          aria-label="Courses available to assign"
          className="max-h-64 overflow-y-auto divide-y divide-border rounded-md border border-border"
          role="listbox"
        >
          {filtered.map((c) => (
            <li aria-selected={false} className="flex items-center gap-3 px-3 py-2.5 text-sm" key={c.id} role="option">
              <span className="flex flex-1 flex-col gap-0.5 min-w-0">
                <span className="font-medium truncate">{c.title}</span>
                <span className="text-xs capitalize text-muted-foreground">{c.difficulty}</span>
              </span>
              <Button disabled={submitting} size="sm" variant="outline" onClick={() => assign(c.id, c.title)}>
                <Plus aria-hidden className="mr-1 h-3.5 w-3.5" />
                Assign
              </Button>
            </li>
          ))}
        </ul>
        /* eslint-enable jsx-a11y/prefer-tag-over-role */
      )}
    </div>
  );
}

interface AssignCoursePanelProps {
  groupId: string;
  courses: CourseOption[];
  assignedCourseIds: string[];
}

export function AssignCoursePanel({ groupId, courses, assignedCourseIds }: AssignCoursePanelProps) {
  const [open, setOpen] = React.useState(false);

  if (!open) {
    return (
      <Button size="sm" onClick={() => setOpen(true)}>
        <BookOpen aria-hidden className="mr-1.5 h-4 w-4" />
        Assign course
      </Button>
    );
  }

  return (
    <AssignCourseForm
      assignedCourseIds={assignedCourseIds}
      groupId={groupId}
      courses={courses}
      onClose={() => setOpen(false)}
    />
  );
}
