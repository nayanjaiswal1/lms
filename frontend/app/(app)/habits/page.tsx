import { requireAnyPermission } from "@/lib/server/permissions";
import { ACCESS } from "@/lib/auth/permission-codes";
import Link from "next/link";
import { Compass } from "lucide-react";
import { HabitBoard } from "@/components/habits/habit-board";
import { HabitExportButton } from "@/components/habits/habit-export-button";
import { HabitViewSwitch } from "@/components/habits/habit-view-switch";
import { getHabitMonth } from "@/lib/server/habits";
import ROUTES from "@/lib/routes";
import { AccessGate } from "@/components/shared/access-gate";
import { FEATURES } from "@/lib/features";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export const metadata = { title: "Habit tracker" };

function currentMonth(): string {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}`;
}

interface HabitsPageProps {
  searchParams: Promise<{ month?: string }>;
}

export default async function HabitsPage({ searchParams }: HabitsPageProps) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  const { month: monthParam } = await searchParams;
  const month = monthParam ?? currentMonth();
  const view = await getHabitMonth(month);

  return (
    <div className="page-container relative">
        <div className="absolute right-4 top-4 z-raised flex items-center gap-2 print:hidden sm:right-6 sm:top-6">
          <HabitExportButton />
          <HabitViewSwitch />
          <AccessGate feature={FEATURES.WHAT_NOW} mode="hide">
            <Link
              aria-label="Open What Now?"
              className="touch-target rounded-full border border-border bg-background text-foreground shadow-card transition-colors duration-fast ease-smooth hover:bg-accent"
              href={ROUTES.NOW}
              title="Open What Now?"
            >
              <Compass aria-hidden className="h-5 w-5" />
            </Link>
          </AccessGate>
        </div>
        <div className="print:hidden">
          <PageHeader title="Habit tracker" />
        </div>
        <HabitBoard initialCompletions={view.completions} initialHabits={view.habits} key={month} month={month} />
    </div>
  );
}
