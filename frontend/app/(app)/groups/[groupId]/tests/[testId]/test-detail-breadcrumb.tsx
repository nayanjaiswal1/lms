"use client";

import { Breadcrumb } from "@/components/shared/breadcrumb";
import { useGroupName } from "@/app/(app)/groups/[groupId]/group-name-context";
import ROUTES from "@/lib/routes";

interface Props {
  groupId: string;
  testTitle: string;
}

// GroupBreadcrumb (rendered by the shared layout) skips this route since it
// doesn't have the test's title — this renders the full trail instead, using
// the group name from context so no duplicate group fetch is needed.
export function TestDetailBreadcrumb({ groupId, testTitle }: Props) {
  const groupName = useGroupName();

  return (
    <Breadcrumb
      items={[
        { label: "Groups", href: ROUTES.GROUPS },
        { label: groupName, href: ROUTES.group(groupId) },
        { label: "Tests", href: ROUTES.groupTab(groupId, "tests") },
        { label: testTitle },
      ]}
    />
  );
}
