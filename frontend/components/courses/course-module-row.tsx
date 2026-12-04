"use client";

import Link from "next/link";
import { Check, Lock } from "lucide-react";
import { ModuleTypeIcon } from "@/components/courses/module-type-icon";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { STATUS_CLASS } from "@/components/paths/path-table-row";
import { useOptimisticItem, useProgressQueue } from "@/components/paths/progress-sync-context";
import { MODULE_TYPE_LABEL } from "@/lib/courses/module-types";
import { NOT_TICKABLE_REASON, type TrackerModule } from "@/lib/courses/tracker";
import { LAST_OPENED_ROW, scrollIfLastOpened, setLastOpened, useLastOpenedId } from "@/lib/paths/last-opened";
import { pathRowId } from "@/lib/paths/row-id";
import type { PathItem } from "@/lib/server/paths";
import { cn } from "@/lib/utils";

// a small circle; the button's ::after grows its tap area to 44px without growing what is drawn
const TICK = "inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full border";

interface CourseModuleRowProps {
  item: PathItem;
  module: TrackerModule;
  href: string;
  /** The course order keeps this module closed until the earlier ones are done. */
  locked: boolean;
  /** Set on the next lesson to open: the label of the button that opens it. */
  cta?: string;
}

/** One module in the overview: a tick (or the reason there is none), its type, and a link into the lesson. */
export function CourseModuleRow({ item: serverItem, module, href, locked, cta }: CourseModuleRowProps) {
  const queue = useProgressQueue();
  const item = useOptimisticItem(serverItem);
  const done = item.status === "done";
  // coming back from a lesson: mark the module you left from
  const isLastOpened = useLastOpenedId(serverItem.path_id) === serverItem.id;
  const remember = () => setLastOpened(serverItem.path_id, serverItem.id);
  const canTick = module.tickable && !locked;
  const why = locked ? NOT_TICKABLE_REASON.locked : module.reason;

  return (
    <li
      aria-current={cta ? "step" : undefined}
      className={cn("flex items-center gap-2.5 px-3 py-2", cta && "rounded-md bg-primary/5 ring-1 ring-inset ring-primary", isLastOpened && !cta && LAST_OPENED_ROW, locked && "text-muted-foreground")}
      id={pathRowId(item.id)}
      ref={(el) => scrollIfLastOpened(el, serverItem.path_id, isLastOpened)}
    >
      {canTick ? (
        <Button
          aria-label={done ? `Mark ${item.title} as not done` : `Mark ${item.title} as done`}
          aria-pressed={done}
          className={cn(TICK, "relative after:absolute after:-inset-2.5", STATUS_CLASS[done ? "done" : "todo"])}
          type="button"
          variant="unstyled"
          onClick={() => queue.enqueue(item.topic_tag, { type: "status", status: done ? "todo" : "done" })}
        >
          <Check aria-hidden className={cn("h-3 w-3", !done && "opacity-0")} />
        </Button>
      ) : (
        <span className={cn(TICK, STATUS_CLASS[done ? "done" : "todo"])}>
          {locked ? <Lock aria-hidden className="h-3 w-3" /> : <Check aria-hidden className={cn("h-3 w-3", !done && "opacity-0")} />}
          <span className="sr-only">{done ? "Completed" : (why ?? "Not completed")}</span>
        </span>
      )}

      <ModuleTypeIcon className="h-4 w-4 shrink-0 text-muted-foreground" hasLab={module.hasLab} type={module.type} />
      <div className="flex min-w-0 flex-1 flex-col leading-tight">
        {locked ? (
          <p className="truncate text-sm font-medium">{item.title}</p>
        ) : (
          <Link className="truncate text-sm font-medium text-foreground hover:text-primary" href={href} prefetch={false} onClick={remember}>
            {item.title}
          </Link>
        )}
        {!canTick && !done && why && <p className="truncate text-xs text-muted-foreground">{why}</p>}
      </div>
      {module.problemCount > 0 && <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{module.problemCount} {module.problemCount === 1 ? "problem" : "problems"}</span>}
      <span className="hidden shrink-0 text-xs text-muted-foreground sm:inline">{MODULE_TYPE_LABEL[module.type] ?? module.type}</span>
      {item.estimated_minutes ? <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{item.estimated_minutes}m</span> : null}
      {cta && (
        <Button asChild className="shrink-0" size="sm">
          <Link href={href} prefetch={false} onClick={remember}>
            {cta}
          </Link>
        </Button>
      )}
    </li>
  );
}
