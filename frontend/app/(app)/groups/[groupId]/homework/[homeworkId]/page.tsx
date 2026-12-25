import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { HomeworkView } from "@/components/cohort/homework-view";
import ROUTES from "@/lib/routes";
import { getGroup, isGroupStaff } from "@/lib/server/groups";
import { isTutorOrg } from "@/lib/tutor/server";

export const metadata: Metadata = { title: "Homework" };

interface Props {
  params: Promise<{ groupId: string; homeworkId: string }>;
}

export default async function HomeworkPage({ params }: Props) {
  const { groupId, homeworkId } = await params;
  if (await isTutorOrg()) redirect(ROUTES.homework(homeworkId));
  const group = await getGroup(groupId);
  return <HomeworkView groupId={groupId} homeworkId={homeworkId} staff={isGroupStaff(group.access)} />;
}
