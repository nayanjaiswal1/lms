import Link from "next/link";
import { CalendarDays, Users } from "lucide-react";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

const TABS = [
  { key: "calendar", label: "Calendar", Icon: CalendarDays, href: ROUTES.CALENDAR },
  { key: "sessions", label: "My sessions", Icon: Users, href: ROUTES.CALENDAR_SESSIONS },
] as const;

interface CalendarHeaderProps {
  active: (typeof TABS)[number]["key"];
  /** The Sessions tab only exists when session booking is on for the org and the user. */
  showSessions: boolean;
}

/** Title and the Calendar | My sessions tabs; each tab is its own route (/calendar, /calendar/sessions). */
export function CalendarHeader({ active, showSessions }: CalendarHeaderProps) {
  return (
    <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div className="flex flex-col gap-1">
        <h1 className="page-title">Calendar</h1>
        <p className="hidden text-muted-foreground sm:block">Time-block your tasks, schedule events, and manage your time effectively.</p>
      </div>
      {showSessions && (
        <nav aria-label="Calendar sections" className="flex w-full rounded-lg bg-muted p-1 sm:w-auto">
          {TABS.map((tab) => (
            <Link
              aria-current={tab.key === active ? "page" : undefined}
              className={cn(
                "touch-target-dense flex flex-1 items-center justify-center gap-1.5 whitespace-nowrap rounded-md px-4 text-sm font-medium transition-colors duration-fast ease-smooth lg:h-8",
                tab.key === active ? "bg-background text-foreground shadow-raised" : "text-muted-foreground hover:text-foreground",
              )}
              href={tab.href}
              key={tab.key}
            >
              <tab.Icon aria-hidden className="h-4 w-4" />
              {tab.label}
            </Link>
          ))}
        </nav>
      )}
    </div>
  );
}
