import type { Metadata } from "next";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import ROUTES from "@/lib/routes";
import { RevisionContent } from "./revision-content";

export const metadata: Metadata = { title: "Revision" };

// Direct visits and refreshes get the full page; in-app links open @modal/(.)learning/revision instead.
export default function ReviewPage() {
  return (
    <div className="page-container-sm flex flex-col gap-6">
      <Button asChild className="-ml-3 self-start" size="sm" variant="ghost">
        <Link href={ROUTES.LEARNING}>
          <ArrowLeft aria-hidden className="size-4" />
          My learning
        </Link>
      </Button>
      <RevisionContent />
    </div>
  );
}
