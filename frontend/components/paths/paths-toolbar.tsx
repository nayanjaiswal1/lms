import Link from "next/link";
import { Plus } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import ROUTES from "@/lib/routes";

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
