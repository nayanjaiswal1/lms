import type { Metadata } from "next";
import Link from "next/link";
import { ClipboardCheck } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { HomeworkForm } from "@/components/cohort/homework-form";
import { getHomework } from "@/lib/cohort/server";
import type { Homework } from "@/lib/cohort/types";
import ROUTES from "@/lib/routes";
import { getGroup, isGroupStaff } from "@/lib/server/groups";
import { formatDate } from "@/lib/tickets/format";

export const metadata: Metadata = { title: "Homework" };

interface Props {
  params: Promise<{ groupId: string }>;
}

function studentState(h: Homework): string {
  if (h.my_score !== null) return `${h.my_score} / ${h.max_points}`;
  if (h.my_submitted_at) return "Handed in";
  return new Date(h.due_at) < new Date() ? "Missed" : "To do";
}

export default async function GroupHomeworkPage({ params }: Props) {
  const { groupId } = await params;
  const [group, items] = await Promise.all([getGroup(groupId), getHomework(groupId)]);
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
        <ul className="divide-y divide-border rounded-xl border border-border">
          {items.map((h) => (
            <li className="flex flex-wrap items-center justify-between gap-3 p-4" key={h.id}>
              <div className="min-w-0">
                <Link className="font-medium text-foreground hover:underline" href={ROUTES.groupHomework(groupId, h.id)}>{h.title}</Link>
                <p className="text-xs text-muted-foreground">
                  {h.kind === "project" ? "Project" : "Assignment"} · due {formatDate(h.due_at)}
                </p>
              </div>
              <Badge variant="secondary">{staff ? `${h.graded} of ${h.submitted} graded` : studentState(h)}</Badge>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
