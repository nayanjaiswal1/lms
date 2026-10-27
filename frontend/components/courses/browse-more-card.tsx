import Link from "next/link";
import { ArrowRight, BookOpen } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import type { Course } from "@/lib/server/courses";
import { BROWSE_MORE_COPY as COPY } from "@/lib/constants";
import { cn } from "@/lib/utils";
import ROUTES from "@/lib/routes";

const COVER_COUNT = 3;
const CHIP_COUNT = 4;

// Fanned left / centre / right; each spreads a little further on hover.
const FAN = [
  "-rotate-6 group-hover:-rotate-12 group-hover:-translate-x-2",
  "z-raised scale-110",
  "rotate-6 group-hover:rotate-12 group-hover:translate-x-2",
] as const;

/** "SQL Mastery: From Scratch to Interview-Ready" -> "SQL Mastery". */
const topicOf = (title: string) => title.split(":")[0]?.trim() || title;

interface BrowseMoreCardProps {
  /** Catalog courses the learner is not enrolled in (active or archived). */
  courses: Course[];
}

/** Last tile of My Courses: shows how much more the catalog holds and links to it. Renders nothing when there is nothing left to browse. */
export function BrowseMoreCard({ courses }: BrowseMoreCardProps) {
  if (courses.length === 0) return null;
  // Real covers first so the fan looks like the catalog, initials only fill the gaps.
  const covers = [...courses]
    .sort((a, b) => Number(Boolean(b.cover_url)) - Number(Boolean(a.cover_url)))
    .slice(0, COVER_COUNT);
  const hours = Math.round(courses.reduce((sum, c) => sum + (c.estimated_hours ?? 0), 0));
  const free = courses.filter((c) => c.is_free).length;
  const chips = courses.slice(0, CHIP_COUNT);

  return (
    <article className="card-interactive group relative flex flex-col overflow-hidden border-dashed p-0">
      <div
        aria-hidden
        className="relative flex aspect-[5/2] w-full items-center justify-center -space-x-5 overflow-hidden bg-muted px-6"
      >
        {/* Backdrop: the lead cover blurred for colour, a soft glow, and rings radiating behind the fan. */}
        {covers[0]?.cover_url && (
          // oxlint-disable-next-line @next/next/no-img-element -- decorative blurred copy of a dynamic remote cover
          <img
            alt=""
            className="absolute inset-0 h-full w-full scale-150 object-cover opacity-70 blur-xl"
            src={covers[0].cover_url}
          />
        )}
        <div className="absolute inset-0 bg-radial from-primary/30 via-primary/5 to-card/60" />
        <div className="absolute left-1/2 top-1/2 h-40 w-40 -translate-x-1/2 -translate-y-1/2 rounded-full border border-primary/15" />
        <div className="absolute left-1/2 top-1/2 h-64 w-64 -translate-x-1/2 -translate-y-1/2 rounded-full border border-primary/10" />
        {covers.map((c, i) => (
          <div
            className={cn(
              "relative aspect-[4/3] w-1/3 overflow-hidden rounded-lg border-2 border-card bg-muted shadow-card transition-transform duration-normal ease-smooth motion-reduce:transition-none",
              FAN[i],
            )}
            key={c.id}
          >
            {c.cover_url ? (
              // oxlint-disable-next-line @next/next/no-img-element -- dynamic remote cover, no known dimensions (same convention as CourseCard)
              <img alt="" className="absolute inset-0 h-full w-full object-cover" loading="lazy" src={c.cover_url} />
            ) : (
              <span className="flex h-full w-full items-center justify-center bg-gradient-to-br from-primary/15 to-muted text-2xl font-bold text-primary/40">
                {c.title.trim().charAt(0).toUpperCase() || <BookOpen className="h-6 w-6" />}
              </span>
            )}
          </div>
        ))}
      </div>

      <div className="flex flex-1 flex-col gap-2 p-4">
        <Link
          className="text-base font-semibold leading-snug text-foreground no-underline after:absolute after:inset-0 after:content-['']"
          href={ROUTES.COURSES_BROWSE}
        >
          {COPY.title(courses.length)}
        </Link>
        <p className="text-xs text-muted-foreground">{COPY.stats(hours, free)}</p>
        <div className="flex flex-wrap gap-1.5">
          {chips.map((c) => (
            <Badge className="max-w-44 truncate font-normal" key={c.id} variant="outline">
              {topicOf(c.title)}
            </Badge>
          ))}
          {courses.length > CHIP_COUNT && (
            <Badge className="font-normal" variant="secondary">
              +{courses.length - CHIP_COUNT}
            </Badge>
          )}
        </div>
        <div className="flex-1" />
        <span className="flex items-center gap-1.5 text-sm font-medium text-primary">
          {COPY.CTA}
          <ArrowRight
            aria-hidden
            className="h-4 w-4 transition-transform duration-fast group-hover:translate-x-1 motion-reduce:transition-none"
          />
        </span>
      </div>
    </article>
  );
}
