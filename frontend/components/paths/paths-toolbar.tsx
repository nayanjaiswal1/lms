import Link from "next/link";
import { Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import ROUTES from "@/lib/routes";

// "Create path" covers lists and AI roadmaps: /paths/new has the Lists | Roadmaps toggle.
export function PathsToolbar() {
  return (
    <div className="flex flex-wrap gap-2">
      <Button asChild size="sm">
        <Link href={ROUTES.PATHS_NEW}>
          <Plus aria-hidden className="h-4 w-4" />
          Create path
        </Link>
      </Button>
    </div>
  );
}
