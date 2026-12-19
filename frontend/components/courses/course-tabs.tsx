import Link from "next/link";
import { Lock } from "lucide-react";
import { getCourseFAQs } from "@/lib/server/messaging";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

export type CourseTab = "content" | "revision" | "output" | "faq" | "reviews";

const TABS: { value: CourseTab; label: string; href: (slug: string) => string }[] = [
  { value: "content", label: "Content", href: ROUTES.course },
  { value: "revision", label: "Revision", href: ROUTES.courseRevision },
  { value: "output", label: "Output questions", href: ROUTES.courseOutput },
  { value: "faq", label: "FAQ", href: ROUTES.courseFaq },
  { value: "reviews", label: "Reviews", href: ROUTES.courseReviews },
];

interface CourseTabsProps {
  courseId: string;
  slug: string;
  active: CourseTab;
  groupId?: string;
  enrolled?: boolean;
  className?: string;
}

export async function CourseTabs({ courseId, slug, active, groupId, enrolled = true, className }: CourseTabsProps) {
  const query = groupId ? `?groupId=${encodeURIComponent(groupId)}` : "";
  const showFaq = active === "faq" || Boolean(groupId) || (await getCourseFAQs(courseId).catch(() => [])).length > 0;
  const tabs = showFaq ? TABS : TABS.filter((t) => t.value !== "faq");
  return (
    <nav aria-label="Course sections" className={cn("flex gap-6 border-b border-border", className)}>
      {tabs.map((t) => (
        <Link
          aria-current={t.value === active ? "page" : undefined}
          className={cn(
            "-mb-px flex items-center gap-1 border-b-2 py-2 text-sm font-medium transition-colors duration-fast",
            t.value === active ? "border-primary text-foreground" : "border-transparent text-muted-foreground hover:text-foreground",
          )}
          href={`${t.href(slug)}${query}`}
          key={t.value}
          prefetch={false}
        >
          {t.value === "output" && !enrolled && <Lock aria-label="Unlocks after enrollment" className="h-3 w-3" />}
          {t.label}
        </Link>
      ))}
    </nav>
  );
}
