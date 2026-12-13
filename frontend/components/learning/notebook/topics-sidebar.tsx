import Link from "next/link";
import { ChevronRight } from "lucide-react";

import { TopicsEditNav } from "@/components/learning/notebook/topics-edit-nav";
import { NotebookRowMenu } from "@/components/learning/notebook/notebook-row-menu";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

interface Topic {
  concept: string;
  subject: string;
  total: number;
  due: number;
}

function topicHref(topic?: string) {
  return topic ? `${ROUTES.LEARNING_SUBJECTS}?topic=${encodeURIComponent(topic)}` : ROUTES.LEARNING_SUBJECTS;
}

export function TopicsSidebar({ topics, active }: { topics: Topic[]; active?: string }) {
  const bySubject = new Map<string, Topic[]>();
  for (const t of topics) bySubject.set(t.subject, [...(bySubject.get(t.subject) ?? []), t]);
  const subjects = [...bySubject.keys()];
  const allTopics = topics.map((t) => t.concept);
  const item = (current: boolean) =>
    cn("flex items-center justify-between gap-2 rounded-md px-2 py-1.5 text-sm", current ? "bg-muted font-medium" : "text-muted-foreground hover:bg-muted/50 hover:text-foreground");
  return (
    <TopicsEditNav>
      <Link aria-current={active ? undefined : "page"} className={item(!active)} href={topicHref()}>
        All topics
      </Link>
      {[...bySubject].map(([subject, list]) => (
        <details className="group relative" key={subject} open={list.some((t) => t.concept === active) || undefined}>
          <summary className="flex cursor-pointer list-none items-center gap-1.5 rounded-md px-2 py-1.5 text-sm font-medium hover:bg-muted/50">
            <ChevronRight aria-hidden className="size-3.5 shrink-0 text-muted-foreground transition-transform duration-fast group-open:rotate-90" />
            <span className="min-w-0 flex-1 truncate">{subject}</span>
            <span className="shrink-0 text-xs group-data-[editing=true]/nav:pr-8 font-normal tabular-nums text-muted-foreground">{list.length}</span>
          </summary>
          <div className="absolute right-0 top-0.5 hidden group-data-[editing=true]/nav:block">
            <NotebookRowMenu subject={subject} subjects={subjects} topics={allTopics} />
          </div>
          <div className="ml-4 mt-0.5 flex flex-col gap-0.5 border-l pl-2">
            {list.map((t) => (
              <div className="group/row relative" key={t.concept}>
                <Link aria-current={active === t.concept ? "page" : undefined} className={item(active === t.concept)} href={topicHref(t.concept)}>
                  <span className="min-w-0 truncate">{t.concept}</span>
                  <span className="shrink-0 text-xs group-data-[editing=true]/nav:pr-7 tabular-nums text-muted-foreground">{t.due > 0 ? `${t.due} due` : t.total}</span>
                </Link>
                <div className="absolute right-0 top-0.5 hidden group-data-[editing=true]/nav:block">
                  <NotebookRowMenu subject={subject} subjects={subjects} topic={t.concept} topics={allTopics} />
                </div>
              </div>
            ))}
          </div>
        </details>
      ))}
    </TopicsEditNav>
  );
}
