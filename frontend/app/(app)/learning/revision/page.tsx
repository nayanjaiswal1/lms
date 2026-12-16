import type { Metadata } from "next";
import Link from "next/link";
import { ArrowLeft, Brain } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import ROUTES from "@/lib/routes";
import { RevisionContent } from "./revision-content";

export const metadata: Metadata = { title: "Revision" };

export default function ReviewPage() {
  return (
    <div className="page-container-sm flex flex-col gap-4">
      <Button asChild className="-ml-3 self-start" size="sm" variant="ghost">
        <Link href={ROUTES.LEARNING}>
          <ArrowLeft aria-hidden className="size-4" />
          My learning
        </Link>
      </Button>
      <PageHeader icon={<Brain aria-hidden className="size-6 text-primary" />} title="Revision" />
      <RevisionContent />
    </div>
  );
}
