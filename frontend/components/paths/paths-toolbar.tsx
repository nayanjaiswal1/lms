import Link from "next/link";
import { Compass, Plus, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import ROUTES from "@/lib/routes";

// AI roadmap generation spends LLM quota, so it needs practice.use on top of content.paths.
export function PathsToolbar({ canGenerate }: { canGenerate: boolean }) {
  return (
    <div className="flex flex-wrap gap-2">
      <Button asChild size="sm" variant="outline">
        <Link href={ROUTES.ROADMAP_DISCOVER}>
          <Compass aria-hidden className="h-4 w-4" />
          Discover roadmaps
        </Link>
      </Button>
      {canGenerate && (
        <Button asChild size="sm" variant="outline">
          <Link href={ROUTES.ROADMAP_NEW}>
            <Sparkles aria-hidden className="h-4 w-4" />
            New roadmap
          </Link>
        </Button>
      )}
      <Button asChild size="sm">
        <Link href={ROUTES.PATHS_NEW}>
          <Plus aria-hidden className="h-4 w-4" />
          Create path
        </Link>
      </Button>
    </div>
  );
}
