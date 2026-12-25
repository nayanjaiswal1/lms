import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { reportQuery, SKILL_MONTHS, type SkillFilters } from "@/lib/orgs/reports";

interface SkillMonthsSwitchProps {
  filters: SkillFilters;
  href: string;
}

export function SkillMonthsSwitch({ filters, href }: SkillMonthsSwitchProps) {
  return (
    <div className="flex flex-wrap gap-2">
      {SKILL_MONTHS.map((m) => {
        const active = String(m) === filters.months;
        return (
          <Button asChild key={m} size="sm" variant={active ? "default" : "outline"}>
            <Link aria-current={active ? "page" : undefined} href={`${href}${reportQuery({ ...filters, months: String(m), cursor: undefined })}`}>{m} months</Link>
          </Button>
        );
      })}
    </div>
  );
}
