import Link from "next/link";
import { FolderGit2, Plus } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { AssignmentList } from "@/components/workspace/project/assignment-list";
import type { ProjectAssignment } from "@/lib/workspace/project-types";

interface ProjectsOverviewProps {
  projects: ProjectAssignment[];
  newHref: string;
}

// Project cards with a "New project" action and an empty state; shared by the
// org-wide list and the per-group list.
export function ProjectsOverview({ projects, newHref }: ProjectsOverviewProps) {
  const newButton = (
    <Button asChild>
      <Link href={newHref}>
        <Plus aria-hidden /> New project
      </Link>
    </Button>
  );

  if (projects.length === 0) {
    return (
      <div className="empty-state mt-10">
        <FolderGit2 aria-hidden className="h-10 w-10 text-muted-foreground" />
        <p className="mt-3 font-medium">No projects yet</p>
        <p className="text-sm text-muted-foreground">Create one, then publish it so teams provision real GitLab repos.</p>
        <div className="mt-4">{newButton}</div>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex justify-end">{newButton}</div>
      <AssignmentList assignments={projects} />
    </div>
  );
}
