import { apiGet } from "@/lib/server/api";
import { buildGroupTree, flattenGroupOptions, getGroups } from "@/lib/server/groups";
import { getAllowInstallationOverride } from "@/lib/workspace/project-server";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { CreateAssignmentForm } from "@/components/workspace/project/create-assignment-form";
import ROUTES from "@/lib/routes";
import type { GitlabInstallationOption } from "@/lib/workspace/types";

interface NewProjectViewProps {
  defaultGroupId?: string;
}

export async function NewProjectView({ defaultGroupId }: NewProjectViewProps) {
  const [groups, installations, allowInstallationOverride] = await Promise.all([
    getGroups(),
    apiGet<GitlabInstallationOption[]>("/api/gitlab/installations"),
    getAllowInstallationOverride(),
  ]);
  const groupOptions = flattenGroupOptions(buildGroupTree(groups.filter((g) => g.access !== "none" && g.status === "active")));

  return (
    <main className="page-container-sm">
      <Breadcrumb
        items={[
          { label: "Projects", href: defaultGroupId ? ROUTES.groupProjects(defaultGroupId) : ROUTES.GROUP_PROJECTS },
          { label: "New" },
        ]}
      />
      <header className="mb-6 flex flex-col gap-1">
        <h1 className="page-title">New project</h1>
        <p className="page-description">Every team under this project forks the same template repo.</p>
      </header>
      <CreateAssignmentForm
        allowInstallationOverride={allowInstallationOverride}
        defaultGroupId={defaultGroupId}
        groups={groupOptions}
        installations={installations}
      />
    </main>
  );
}
