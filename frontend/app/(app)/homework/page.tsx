import type { Metadata } from "next";
import { NotebookPen } from "lucide-react";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { HomeworkForm } from "@/components/cohort/homework-form";
import { HomeworkList } from "@/components/cohort/homework-list";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getHomework } from "@/lib/cohort/server";
import ROUTES from "@/lib/routes";
import { viewerTimeZone } from "@/lib/server/auth";
import { getMyPermissions } from "@/lib/server/permissions";
import { getAllTutorStudents, getTutorClass, requireTutorOrg } from "@/lib/tutor/server";

export const metadata: Metadata = { title: "Homework" };

export default async function TutorHomeworkListPage() {
  await requireTutorOrg();
  const [{ group_id }, perms, timeZone] = await Promise.all([getTutorClass(), getMyPermissions(), viewerTimeZone()]);
  const teacher = perms.includes(PERMISSIONS.MENTORING.MANAGE_SESSION_BOOKING);
  const [items, students] = await Promise.all([getHomework(group_id), teacher ? getAllTutorStudents() : undefined]);

  return (
    <div className="page-container space-y-6">
      <PageHeader
        description={teacher ? "Give homework or share a link, and see who opened it and who handed it in." : "What your teacher gave you."}
        title="Homework"
      />
      {teacher && <HomeworkForm groupId={group_id} homework={null} students={students} />}
      {items.length === 0 ? (
        <EmptyState icon={<NotebookPen />} title="No homework yet">
          {teacher ? "Add homework, or share a video, a document or a link." : "New homework shows up here, and you get a message."}
        </EmptyState>
      ) : (
        <HomeworkList href={ROUTES.homework} items={items} staff={teacher} timeZone={timeZone} />
      )}
    </div>
  );
}
