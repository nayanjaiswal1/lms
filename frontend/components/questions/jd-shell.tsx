import { formatDate } from "@/lib/tickets/format";
import Link from "next/link";
import { NewJDDialog } from "@/components/questions/jd-form";
import type { Analysis } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

export function JDShell({ analyses, active, ai, children }: { analyses: Analysis[]; active?: string; ai: boolean; children: React.ReactNode }) {
  return (
    <div className="grid gap-6 lg:grid-cols-[15rem_minmax(0,1fr)]">
      <nav aria-label="My JD analyses" className="flex flex-col gap-3">
        {ai && <NewJDDialog />}
        <ul className="flex gap-1 overflow-x-auto lg:flex-col">
          {analyses.map((a) => (
            <li className="shrink-0" key={a.id}>
              <Link
                aria-current={a.id === active ? "page" : undefined}
                className={cn("block rounded-md px-3 py-2", a.id === active ? "bg-primary/10 text-primary" : "hover:bg-muted")}
                href={ROUTES.learningJD(a.id)}
              >
                <span className="block text-sm font-medium">{a.title}{a.company && ` · ${a.company}`}</span>
                <span className="text-xs text-muted-foreground">{formatDate(a.created_at)}</span>
              </Link>
            </li>
          ))}
        </ul>
      </nav>
      <div className="min-w-0">{children}</div>
    </div>
  );
}
