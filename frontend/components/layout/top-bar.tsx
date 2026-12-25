"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ChevronRight } from "lucide-react";
import { TopNavFinder } from "@/components/layout/top-nav-finder";
import { useSearchablePages } from "@/lib/nav";
import type { AuthUser } from "@/lib/server/auth";
import { isCourseLearnRoute } from "@/lib/routes";
import { useBreadcrumbTrail } from "@/lib/use-breadcrumb-trail";
import { useI18n } from "@/lib/i18n/context";

type PageSearch = { placeholder: string; param: string };
const PAGE_SEARCH: [RegExp, PageSearch][] = [
  [/^\/courses(\/browse)?$/, { placeholder: "Search courses…", param: "q" }],
  [/^\/question-bank$/, { placeholder: "Search questions by title…", param: "search" }],
  [/^\/mentors$/, { placeholder: "Search by name, role or skill…", param: "q" }],
  [/^\/interview-exp$/, { placeholder: "Search interview posts…", param: "q" }],
  [/^\/workspaces\/[^/]+\/(board|list)$/, { placeholder: "Search items…", param: "q" }],
  [/^\/wiki(\/[^/]+)?$/, { placeholder: "Search the wiki…", param: "q" }],
  [/^\/calendar$/, { placeholder: "Search events…", param: "q" }],
  [/^\/platform\/features$/, { placeholder: "Search organizations…", param: "search" }],
  [/^\/library$/, { placeholder: "Search labs, quizzes, notes…", param: "q" }],
  [/^\/captures$/, { placeholder: "Search captures…", param: "q" }],
  [/^\/learning\/subjects$/, { placeholder: "Search your notebook…", param: "q" }],
];
export const findPageSearch = (pathname: string) => PAGE_SEARCH.find(([re]) => re.test(pathname))?.[1];

export function TopBar({ user }: { user: AuthUser | null }) {
  const { t, text } = useI18n();
  const pathname = usePathname();
  const trail = useBreadcrumbTrail(pathname);
  const items = useSearchablePages(user);

  if (isCourseLearnRoute(pathname)) return null;

  return (
    <div className="sticky top-0 z-sticky hidden lg:grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-4 border-b border-border bg-background px-6 lg:px-8 py-2.5">
      <nav aria-label={t("Breadcrumb")} className="min-w-0">
        <ol className="flex min-w-0 items-center gap-1 overflow-hidden whitespace-nowrap text-sm text-muted-foreground">
          <li className="shrink-0">
            <Link className="hover:text-foreground" href="/">
              {t("Home")}
            </Link>
          </li>
          {trail.map((c) => (
            <li className="flex min-w-0 items-center gap-1" key={c.href}>
              <ChevronRight aria-hidden className="h-3.5 w-3.5 shrink-0" />
              {c.current ? (
                <span aria-current="page" className="truncate text-foreground">
                  {text(c.label)}
                </span>
              ) : (
                <Link className="truncate hover:text-foreground" href={c.href}>
                  {text(c.label)}
                </Link>
              )}
            </li>
          ))}
        </ol>
      </nav>
      <TopNavFinder allItems={items} crumbs={false} onPath={(item) => (item.exact ? pathname === item.href : pathname.startsWith(item.href))} sections={[{ items }]} />
    </div>
  );
}
