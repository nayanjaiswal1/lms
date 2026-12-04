"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { cn } from "@/lib/utils";
import { PracticeDifficulty } from "@/components/courses/practice-difficulty";
import type { CourseModule } from "@/lib/server/courses";

interface ModuleProblemLinksProps {
  problems: NonNullable<CourseModule["problems"]>;
  href: string | null;
  onNavigate?: () => void;
  flat?: boolean;
  isCurrentLesson: boolean;
}

const ROW = "flex items-baseline gap-2 border-l-2 border-transparent py-1.5 pr-3 text-sm";

export function ModuleProblemLinks({ problems, href, onNavigate, flat = false, isCurrentLesson }: ModuleProblemLinksProps) {
  const requested = useSearchParams().get("problem");
  const openId = isCurrentLesson ? (problems.find((p) => p.id === requested) ?? problems[0])?.id : null;
  const row = cn(ROW, flat ? "pl-4" : "pl-11");

  return (
    <ol className="flex list-none flex-col pb-1">
      {problems.map((p, i) => {
        const label = (
          <>
            <span className="w-4 shrink-0 text-center text-xs tabular-nums text-muted-foreground">{i + 1}</span>
            <span className="min-w-0 flex-1 break-words leading-snug">{p.title}</span>
            <PracticeDifficulty className="bg-transparent px-0 text-xs" difficulty={p.difficulty} />
          </>
        );
        return (
          <li key={p.id}>
            {href ? (
              <Link
                aria-current={flat && p.id === openId ? "page" : undefined}
                className={cn(row, "text-foreground transition-colors duration-fast hover:bg-muted", p.id === openId && "border-primary bg-primary/8 font-medium text-primary")}
                href={`${href}?problem=${p.id}`}
                prefetch={false}
                onClick={onNavigate}
              >
                {label}
              </Link>
            ) : (
              <span className={cn(row, "text-muted-foreground")}>{label}</span>
            )}
          </li>
        );
      })}
    </ol>
  );
}
