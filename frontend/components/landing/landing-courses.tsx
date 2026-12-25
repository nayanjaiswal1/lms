import Image from "next/image";
import Link from "next/link";
import { DurationChip } from "@/components/shared/duration-chip";
import { ArrowUpRight, Clock } from "lucide-react";

import { Reveal } from "@/components/landing/landing-motion";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import type { Course } from "@/lib/server/courses";
import { formatHours } from "@/lib/courses/tracker";
import ROUTES from "@/lib/routes";

interface LandingCoursesProps {
  courses: Course[];
  currency: string;
}

const COURSE_ART = [
  { src: "/landing/course-debug.webp", match: /debug|bug|incident|troubleshoot/i },
  { src: "/landing/course-playbook.webp", match: /playbook|engineering|architecture|system|design/i },
  { src: "/landing/course-bootcamp.webp", match: /interview|bootcamp|prep|roadmap|day/i },
] as const

function cardArt(slug: string, title: string) {
  const text = `${slug} ${title}`
  const themed = COURSE_ART.find((art) => art.match.test(text))
  if (themed) return themed.src
  const hash = Array.from(slug).reduce((sum, ch) => sum + ch.charCodeAt(0), 0)
  return COURSE_ART[hash % COURSE_ART.length].src
}

export function LandingCourses({ courses, currency }: LandingCoursesProps) {
  if (courses.length === 0) return null;

  return (
    <section aria-labelledby="courses-heading" className="relative scroll-mt-16 px-4 py-10 sm:px-6 sm:py-12" id="courses">
      <div className="relative mx-auto max-w-6xl">
        <Reveal className="mx-auto max-w-3xl text-center">
          <h2 className="text-balance text-2xl font-extrabold tracking-tight sm:text-3xl" id="courses-heading">
            Pick a course. Start today.
          </h2>
          <p className="mx-auto mt-3 max-w-xl text-pretty text-base text-muted-foreground">
            Each course mixes lessons with coding problems, quizzes and, where the instructor adds one, a lab.
          </p>
        </Reveal>

        <ul className="mt-8 grid gap-4 md:grid-cols-3">
          {courses.map((course, index) => (
            <li className="h-full" key={course.id}>
              <Reveal className="h-full" delay={(index % 3) * 0.08}>
                <Link
                  className="group flex h-full min-h-48 flex-col rounded-xl border border-border bg-card p-5 transition-colors duration-normal ease-smooth hover:bg-accent"
                  href={ROUTES.course(course.slug)}
                >
                  <div className="relative aspect-[800/340] overflow-hidden rounded-lg">
                    <Image alt="" aria-hidden className="object-cover" fill loading="lazy" sizes="(min-width: 768px) 33vw, 100vw" src={cardArt(course.slug, course.title)} />
                    <span className="absolute right-3 top-3 rounded-full bg-background/80 p-1.5 text-foreground">
                      <ArrowUpRight
                        aria-hidden
                        className="h-4 w-4 transition-transform duration-normal ease-smooth group-hover:-translate-y-0.5 group-hover:translate-x-0.5"
                      />
                    </span>
                  </div>
                  <h3 className="mt-4 text-lg font-bold leading-tight tracking-tight">{course.title}</h3>
                  {course.description && (
                    <p className="mt-2 line-clamp-3 text-pretty text-sm text-muted-foreground">{course.description}</p>
                  )}
                  <div className="mt-auto flex items-center gap-3 pt-6 text-sm font-medium">
                    <span className="rounded-full bg-muted px-3 py-1 text-xs font-medium capitalize">{course.difficulty}</span>
                    {course.estimated_hours ? (
                      <span className="inline-flex items-center gap-1.5 text-muted-foreground">
                        <Clock aria-hidden className="h-4 w-4" />
                        {formatHours(course.estimated_hours)}
                      </span>
                    ) : null}
                    <DurationChip className="text-muted-foreground" days={course.duration_days} />
                    <span className="ml-auto text-sm font-semibold">
                      {course.is_free ? "Free" : formatMoney(course.price_cents, currency)}
                    </span>
                  </div>
                </Link>
              </Reveal>
            </li>
          ))}
        </ul>

        <div className="mt-8 flex justify-center">
          <Button asChild size="lg" variant="outline">
            <Link href={ROUTES.COURSES}>See all courses</Link>
          </Button>
        </div>
      </div>
    </section>
  );
}
