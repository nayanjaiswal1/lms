import Link from "next/link";
import { CalendarDays, SearchX } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { DayCard } from "@/components/learning/days/day-card";
import { OlderDaysLink } from "@/components/learning/days/older-days-link";
import ROUTES from "@/lib/routes";
import { getLearningDays } from "@/lib/server/days";

interface Props {
  before?: string;
  /** Folder, page and text filters, shared with the explorer and the search box. */
  subject?: string;
  topic?: string;
  q?: string;
}

const DAYS = `${ROUTES.LEARNING_SUBJECTS}?view=days`;

export async function DaysView({ before, subject, topic, q }: Props) {
  const page = await getLearningDays({ before, subject, concept: topic, q });
  const filtered = Boolean(subject || topic || q);
  const keep = new URLSearchParams({ view: "days" });
  if (subject) keep.set("subject", subject);
  if (topic) keep.set("topic", topic);
  if (q) keep.set("q", q);

  if (page.days.length === 0) {
    return filtered ? (
      <EmptyState icon={<SearchX />} title="Nothing matches">
        <span className="flex flex-col items-center gap-3">
          No days match {q ? <>&ldquo;{q}&rdquo;</> : "this filter"}
          {topic ? ` in ${topic}` : subject ? ` in ${subject}` : ""}.
          <Button asChild size="sm" variant="outline">
            <Link href={DAYS}>Clear filters</Link>
          </Button>
        </span>
      </EmptyState>
    ) : (
      <EmptyState icon={<CalendarDays />} title="Nothing learned yet">
        Notes, path items and course lessons show up here, grouped by the day you did them.
      </EmptyState>
    );
  }

  return (
    <div className="flex min-w-0 flex-col gap-6">
      {page.days.map((day) => (
        <DayCard day={day} key={day.date} />
      ))}
      {page.next_before ? <OlderDaysLink href={`${ROUTES.LEARNING_SUBJECTS}?${keep.toString()}&before=${page.next_before}`} /> : null}
    </div>
  );
}
