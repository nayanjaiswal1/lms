import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import type { DiscussionFilter } from "@/lib/discussions/types";
import ROUTES from "@/lib/routes";

interface DiscussionSearchProps {
  slug: string;
  filter: DiscussionFilter;
  lessonTitle?: string;
}

export function DiscussionSearch({ slug, filter, lessonTitle }: DiscussionSearchProps) {
  const active = [lessonTitle && `Lesson: ${lessonTitle}`, filter.tag && `Tag: ${filter.tag}`, filter.q && `Search: ${filter.q}`].filter(Boolean);
  return (
    <div className="flex flex-col gap-2">
      <search>
      <form action={ROUTES.courseDiscussions(slug)} className="flex gap-2">
        {filter.module_id && <input name="module_id" type="hidden" value={filter.module_id} />}
        {filter.tag && <input name="tag" type="hidden" value={filter.tag} />}
        <Input aria-label="Search discussions" defaultValue={filter.q} maxLength={100} name="q" placeholder="Search discussions" type="search" />
        <Button type="submit" variant="outline">Search</Button>
      </form>
      </search>
      {active.length > 0 && (
        <p className="text-sm text-muted-foreground">
          {active.join(" · ")}{" "}
          <Link className="font-medium text-primary underline underline-offset-2" href={ROUTES.courseDiscussions(slug)}>Show all</Link>
        </p>
      )}
    </div>
  );
}
