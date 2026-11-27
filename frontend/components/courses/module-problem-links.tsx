"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { cn } from "@/lib/utils";
import { PracticeDifficulty } from "@/components/courses/practice-difficulty";
import type { CourseModule } from "@/lib/server/courses";

interface ModuleProblemLinksProps {
  problems: NonNullable<CourseModule["problems"]>;
  /** The lesson's URL; null while the lesson is locked, which leaves the problems as plain text. */
  href: string | null;
  onNavigate?: () => void;
  /** The list stands in for the lesson's own row, so it is not indented under one. */
  flat?: boolean;
  /** True on this lesson's page, where the open problem is highlighted. */
  isCurrentLesson: boolean;
}

const ROW = "flex items-baseline gap-2 border-l-2 border-transparent py-1.5 pr-3 text-sm";

/** The problems inside a coding lesson, as listed in the course outline. */
export function ModuleProblemLinks({ problems, href, onNavigate, flat = false, isCurrentLesson }: ModuleProblemLinksProps) {
  const requested = useSearchParams().get("problem");
  // The practice page opens the first problem when the URL names none.
  const openId = isCurrentLesson ? (problems.find((p) => p.id === requested) ?? problems[0])?.id : null;
  // Unindented rows share the lesson rows' left edge; indented ones start where a lesson title does.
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
