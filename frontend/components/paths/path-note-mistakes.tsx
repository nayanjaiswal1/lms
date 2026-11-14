import { TriangleAlert } from "lucide-react";
import type { PathMistake } from "@/lib/server/mistakes";
import { cn } from "@/lib/utils";

const RESOLVED_STATUS = "resolved";

/** The mistakes saved for one question: what went wrong, and the correction beside it. */
export function PathNoteMistakes({ mistakes }: { mistakes: PathMistake[] }) {
  return (
    <ul aria-label="Saved mistakes" className="flex flex-col gap-3 pl-6">
      {mistakes.map((m) => (
        <li className={cn("rounded-lg border border-border border-l-2 border-l-primary bg-muted/40 px-4 py-3 text-sm", m.status === RESOLVED_STATUS && "opacity-60")} key={m.id}>
          <p className="mb-2 flex items-center gap-2 text-xs font-medium text-muted-foreground">
            <TriangleAlert aria-hidden className="h-3.5 w-3.5 shrink-0 text-primary" />
            <span>
              {m.category}
              {m.sub_topic && ` · ${m.sub_topic}`}
            </span>
          </p>
          <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1.5 leading-relaxed">
            <dt className="text-xs font-medium uppercase text-muted-foreground">Wrong</dt>
            <dd className="min-w-0 break-words text-foreground line-through decoration-muted-foreground/60">{m.original_text}</dd>
            <dt className="text-xs font-medium uppercase text-muted-foreground">Right</dt>
            <dd className="min-w-0 break-words text-foreground">{m.corrected_text}</dd>
          </dl>
        </li>
      ))}
    </ul>
  );
}
