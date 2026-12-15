import Link from "next/link";
import { BookOpen } from "lucide-react";
import ROUTES from "@/lib/routes";

interface CourseTitleLinkProps {
  slug: string;
  title: string;
}

export function CourseTitleLink({ slug, title }: CourseTitleLinkProps) {
  return (
    <Link
      className="mb-2 inline-flex max-w-full items-center gap-1.5 text-sm font-medium text-muted-foreground transition-colors duration-fast hover:text-foreground"
      href={ROUTES.course(slug)}
    >
      <BookOpen aria-hidden className="h-4 w-4 shrink-0" />
      <span className="truncate">{title}</span>
    </Link>
  );
}
