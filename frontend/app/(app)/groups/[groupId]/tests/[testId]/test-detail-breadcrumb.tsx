"use client";

import { Breadcrumb } from "@/components/shared/breadcrumb";
import { useGroupName } from "@/app/(app)/groups/[groupId]/group-name-context";
import ROUTES from "@/lib/routes";

interface Props {
  groupId: string;
  testTitle: string;
}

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
