import Link from "next/link";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import type { Homework } from "@/lib/cohort/types";
import { formatDate } from "@/lib/tickets/format";

interface HomeworkListProps {
  items: Homework[];
  staff: boolean;
  timeZone?: string;
  href: (id: string) => string;
}

function progress(h: Homework, staff: boolean): string {
  if (staff) return h.kind === "material" ? `${h.opened} of ${h.assigned} opened` : `${h.submitted} of ${h.assigned} handed in, ${h.submitted - h.graded} to check`;
  if (h.kind === "material") return h.my_opened_at ? "Opened" : "New";
  if (h.my_score !== null) return `Score ${h.my_score} / ${h.max_points}`;
  if (h.my_submitted_at) return "Handed in";
  if (new Date(h.due_at) < new Date()) return "Missed";
  return h.my_opened_at ? "To do" : "New";
}

export function HomeworkList({ items, staff, timeZone, href }: HomeworkListProps) {
  return (
    <ul className="flex flex-col gap-3">
      {items.map((h) => (
        <li className="card-interactive relative flex flex-wrap items-center justify-between gap-3 p-4" key={h.id}>
          <div className="min-w-0">
            <Link className="font-medium after:absolute after:inset-0 after:content-['']" href={href(h.id)}>{h.title}</Link>
            <p className="text-sm text-muted-foreground">{h.kind === "material" ? "Read or watch by" : "Due"} {formatDate(h.due_at, undefined, timeZone)}</p>
          </div>
          <Badge variant="secondary">{progress(h, staff)}</Badge>
        </li>
      ))}
    </ul>
  );
}
