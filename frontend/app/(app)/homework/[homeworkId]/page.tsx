import type { Metadata } from "next";
import { HomeworkView } from "@/components/cohort/homework-view";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";
import { getAllTutorStudents, getTutorClass, requireTutorOrg } from "@/lib/tutor/server";

export const metadata: Metadata = { title: "Homework" };

interface Props {
  params: Promise<{ homeworkId: string }>;
}

export default async function TutorHomeworkPage({ params }: Props) {
  await requireTutorOrg();
  const [{ homeworkId }, { group_id }, perms] = await Promise.all([params, getTutorClass(), getMyPermissions()]);
  const teacher = perms.includes(PERMISSIONS.MENTORING.MANAGE_SESSION_BOOKING);
  const students = teacher ? await getAllTutorStudents() : undefined;
  return (
    <div className="page-container">
      <HomeworkView groupId={group_id} homeworkId={homeworkId} staff={teacher} students={students} />
    </div>
  );
}
