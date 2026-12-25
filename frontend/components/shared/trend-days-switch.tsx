import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { TREND_DAYS } from "@/lib/orgs/reports";

interface TrendDaysSwitchProps {
  days: number;
  href: string;
}

export function TrendDaysSwitch({ days, href }: TrendDaysSwitchProps) {
  return (
    <div className="flex flex-wrap gap-2">
      {TREND_DAYS.map((d) => (
        <Button asChild key={d} size="sm" variant={d === days ? "default" : "outline"}>
          <Link aria-current={d === days ? "page" : undefined} href={`${href}?days=${d}`}>{d} days</Link>
        </Button>
      ))}
    </div>
  );
}
