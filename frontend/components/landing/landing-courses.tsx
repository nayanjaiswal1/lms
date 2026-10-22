import Link from "next/link";
import { ArrowUpRight, Clock } from "lucide-react";

import { ArtShapes, ArtStrip, CourseArt } from "@/components/landing/landing-art";
import { Reveal } from "@/components/landing/landing-motion";
import { Button } from "@/components/ui/button";
import { formatMoney } from "@/lib/money";
import type { Course } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";

interface LandingCoursesProps {
  courses: Course[];
  currency: string;
}

const TINTS = [
  "bg-fanout-clay-tint",
  "bg-fanout-olive-tint",
  "bg-fanout-sun-tint",
  "bg-fanout-sky-tint",
] as const;

export function LandingCourses({ courses, currency }: LandingCoursesProps) {
  if (courses.length === 0) return null;

  return (
    <section aria-labelledby="courses-heading" className="relative scroll-mt-16 overflow-hidden px-4 py-10 sm:px-6 sm:py-12" id="courses">
      <ArtShapes />
      <div className="relative mx-auto max-w-6xl">
        <Reveal className="mx-auto max-w-3xl text-center">
          <h2 className="text-balance text-2xl font-extrabold tracking-tight sm:text-3xl" id="courses-heading">
            Pick a course. Start today.
          </h2>
          <p className="mx-auto mt-3 max-w-xl text-pretty text-base text-muted-foreground">
            Each course mixes lessons with coding problems, quizzes and, where the instructor adds one, a lab.
          </p>
          <ArtStrip />
        </Reveal>

        <ul className="mt-8 grid gap-4 md:grid-cols-3">
          {courses.map((course, index) => (
            <Reveal delay={(index % 3) * 0.08} key={course.id}>
              <li className="h-full">
                <Link
                  className="group flex h-full min-h-48 flex-col rounded-xl border border-border bg-card p-5 transition-colors duration-normal ease-smooth hover:bg-accent"
                  href={ROUTES.course(course.slug)}
                >
                  <div className={`${TINTS[index % TINTS.length]} relative h-28 overflow-hidden rounded-lg p-3`}>
                    <CourseArt slug={course.slug} title={course.title} />
                    <ArrowUpRight
                      aria-hidden
                      className="absolute right-3 top-3 h-5 w-5 text-muted-foreground transition-transform duration-normal ease-smooth group-hover:-translate-y-0.5 group-hover:translate-x-0.5 group-hover:text-foreground"
                    />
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
                        {course.estimated_hours}h
                      </span>
                    ) : null}
                    <span className="ml-auto text-sm font-semibold">
                      {course.is_free ? "Free" : formatMoney(course.price_cents, currency)}
                    </span>
                  </div>
                </Link>
              </li>
            </Reveal>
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
