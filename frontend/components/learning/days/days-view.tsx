import Link from "next/link";
import { CalendarDays } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { DayCard } from "@/components/learning/days/day-card";
import ROUTES from "@/lib/routes";
import { getLearningDays } from "@/lib/server/days";

const DATE = /^\d{4}-\d{2}-\d{2}$/;

export async function DaysView({ before }: { before?: string }) {
  const page = await getLearningDays(before && DATE.test(before) ? before : undefined);

  if (page.days.length === 0) {
    return (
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
      {page.next_before ? (
        <div className="flex justify-center">
          <Button asChild variant="outline">
            <Link href={`${ROUTES.LEARNING_SUBJECTS}?view=days&before=${page.next_before}`}>Older days</Link>
          </Button>
        </div>
      ) : null}
    </div>
  );
}
