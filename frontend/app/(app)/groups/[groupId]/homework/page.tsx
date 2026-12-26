import type { Metadata } from "next";
import { ClipboardCheck } from "lucide-react";
import { HomeworkForm } from "@/components/cohort/homework-form";
import { HomeworkList } from "@/components/cohort/homework-list";
import { getHomework } from "@/lib/cohort/server";
import ROUTES from "@/lib/routes";
import { viewerTimeZone } from "@/lib/server/auth";
import { getGroup, isGroupStaff } from "@/lib/server/groups";

export const metadata: Metadata = { title: "Homework" };

interface Props {
  params: Promise<{ groupId: string }>;
}

export default async function GroupHomeworkPage({ params }: Props) {
  const { groupId } = await params;
  const [group, items, timeZone] = await Promise.all([getGroup(groupId), getHomework(groupId), viewerTimeZone()]);
  const staff = isGroupStaff(group.access);

  return (
    <section className="flex flex-col gap-6">
      {staff && <HomeworkForm groupId={groupId} homework={null} />}
      {items.length === 0 ? (
        <div className="empty-state py-12">
          <ClipboardCheck aria-hidden className="h-10 w-10 text-muted-foreground" />
          <p className="mt-3 font-medium">No homework yet</p>
        </div>
      ) : (
        <HomeworkList href={(id) => ROUTES.groupHomework(groupId, id)} items={items} staff={staff} timeZone={timeZone} />
      )}
    </section>
  );
}
