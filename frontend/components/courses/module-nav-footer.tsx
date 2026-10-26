import Link from "next/link";
import { ArrowLeft, ArrowRight, Lock } from "lucide-react";
import { LOCKED_MODULE_HINT } from "@/lib/courses/progress";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import ROUTES from "@/lib/routes";

interface AdjacentModule {
  id: string;
  title: string;
  locked?: boolean;
}

interface ModuleNavFooterProps {
  courseSlug: string;
  prevModule: AdjacentModule | null;
  nextModule: AdjacentModule | null;
  completeButton?: React.ReactNode;
}

const NEXT_CLASS = "col-start-2 flex min-w-0 items-center justify-end gap-3 rounded-lg border border-border p-4 text-right";

export function ModuleNavFooter({ courseSlug, prevModule, nextModule, completeButton }: ModuleNavFooterProps) {
  if (!prevModule && !nextModule && !completeButton) return null;

  const nextBody = nextModule && (
    <span className="flex min-w-0 flex-col items-end">
      <span className="text-xs text-muted-foreground">Next</span>
      <span className="line-clamp-1 text-sm font-medium text-foreground">{nextModule.title}</span>
    </span>
  );

  return (
    <div className="mt-10 flex flex-col gap-3">
      {completeButton}
      {(prevModule || nextModule) && (
        <nav
          aria-label="Module navigation"
          className="grid grid-cols-2 gap-3"
        >
          {prevModule ? (
            <Link
              className="flex min-w-0 items-center gap-3 rounded-lg border border-border p-4 transition-colors duration-fast hover:bg-muted"
              href={ROUTES.courseLearnModule(courseSlug, prevModule.id)}
            >
              <ArrowLeft aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
              <span className="flex min-w-0 flex-col">
                <span className="text-xs text-muted-foreground">Previous</span>
                <span className="line-clamp-1 text-sm font-medium text-foreground">{prevModule.title}</span>
              </span>
            </Link>
          ) : null}

          {nextModule ? (
            nextModule.locked ? (
              <Tooltip>
                <TooltipTrigger asChild>
                  <div aria-disabled="true" className={`${NEXT_CLASS} cursor-not-allowed`} role="button" tabIndex={0}>
                    {nextBody}
                    <Lock aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
                  </div>
                </TooltipTrigger>
                <TooltipContent>{LOCKED_MODULE_HINT}</TooltipContent>
              </Tooltip>
            ) : (
              <Link className={`${NEXT_CLASS} transition-colors duration-fast hover:bg-muted`} href={ROUTES.courseLearnModule(courseSlug, nextModule.id)}>
                {nextBody}
                <ArrowRight aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
              </Link>
            )
          ) : null}
        </nav>
      )}
    </div>
  );
}
