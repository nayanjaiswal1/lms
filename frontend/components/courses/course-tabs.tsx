import Link from "next/link";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

export type CourseTab = "content" | "revision" | "faq" | "reviews";

const TABS: { value: CourseTab; label: string; href: (slug: string) => string }[] = [
  { value: "content", label: "Content", href: ROUTES.course },
  { value: "revision", label: "Revision", href: ROUTES.courseRevision },
  { value: "faq", label: "FAQ", href: ROUTES.courseFaq },
  { value: "reviews", label: "Reviews", href: ROUTES.courseReviews },
];

interface CourseTabsProps {
  slug: string;
  active: CourseTab;
  /** A batch the learner came from; carried along so "Ask a question" keeps working on the FAQ tab. */
  batchId?: string;
  className?: string;
}

/** Content, Revision, FAQ and Reviews of an enrolled course: one page each, so a refresh or a shared link keeps the tab. */
export function CourseTabs({ slug, active, batchId, className }: CourseTabsProps) {
  const query = batchId ? `?batchId=${encodeURIComponent(batchId)}` : "";
  return (
    <nav aria-label="Course sections" className={cn("flex gap-6 border-b border-border", className)}>
      {TABS.map((t) => (
        <Link
          aria-current={t.value === active ? "page" : undefined}
          className={cn(
            "-mb-px border-b-2 py-2 text-sm font-medium transition-colors duration-fast",
            t.value === active ? "border-primary text-foreground" : "border-transparent text-muted-foreground hover:text-foreground",
          )}
          href={`${t.href(slug)}${query}`}
          key={t.value}
          prefetch={false}
        >
          {t.label}
        </Link>
      ))}
    </nav>
  );
}
