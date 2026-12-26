import { requireAnyPermission } from "@/lib/server/permissions";
import { ACCESS } from "@/lib/auth/permission-codes";
import Link from "next/link";
import { Compass } from "lucide-react";
import { HabitBoard } from "@/components/habits/habit-board";
import { HabitExportButton } from "@/components/habits/habit-export-button";
import { HabitViewSwitch } from "@/components/habits/habit-view-switch";
import { viewerTimeZone } from "@/lib/server/auth";
import { getHabitMonth } from "@/lib/server/habits";
import ROUTES from "@/lib/routes";
import { AccessGate } from "@/components/shared/access-gate";
import { FEATURES } from "@/lib/features";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export const metadata = { title: "Habit tracker" };

interface HabitsPageProps {
  searchParams: Promise<{ month?: string }>;
}

export default async function HabitsPage({ searchParams }: HabitsPageProps) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  const { month: monthParam } = await searchParams;
  const today = new Date().toLocaleDateString("en-CA", { timeZone: await viewerTimeZone() });
  const month = monthParam ?? today.slice(0, 7);
  const view = await getHabitMonth(month);

  return (
    <div className="page-container">
        <div className="print:hidden">
          <PageHeader title="Habit tracker">
            <div className="flex items-center gap-2">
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
          </PageHeader>
        </div>
        <HabitBoard initialCompletions={view.completions} initialHabits={view.habits} key={month} month={month} today={today} />
    </div>
  );
}
