import { TriangleAlert } from "lucide-react";
import type { PathMistake } from "@/lib/server/mistakes";
import { cn } from "@/lib/utils";

const RESOLVED_STATUS = "resolved";

/** The mistakes saved for one question: what went wrong, and the correction beside it. */
export function PathNoteMistakes({ mistakes }: { mistakes: PathMistake[] }) {
  return (
    <ul aria-label="Saved mistakes" className="flex flex-col gap-2 pl-6">
      {mistakes.map((m) => (
        <li className={cn("flex items-start gap-2 rounded-md bg-muted px-3 py-2 text-sm", m.status === RESOLVED_STATUS && "opacity-60")} key={m.id}>
          <TriangleAlert aria-hidden className="mt-0.5 h-4 w-4 shrink-0 text-primary" />
          <div className="min-w-0 flex-1">
            <p className="text-xs text-muted-foreground">
              {m.category}
              {m.sub_topic && ` · ${m.sub_topic}`}
            </p>
            <p className="text-foreground">{m.original_text}</p>
            <p className="text-muted-foreground">→ {m.corrected_text}</p>
          </div>
        </li>
      ))}
    </ul>
  );
}
