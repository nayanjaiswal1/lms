import Link from "next/link";
import { FileX } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { CloseMissingTab } from "@/components/learning/notebook/close-missing-tab";
import ROUTES from "@/lib/routes";

export default function ConceptNotFound() {
  return (
    <>
      <CloseMissingTab />
      <EmptyState icon={<FileX aria-hidden />} title="This page is gone">
        It was deleted, renamed or merged into another page.
        <Button asChild className="mt-4" variant="outline">
          <Link href={ROUTES.LEARNING_SUBJECTS}>Back to the notebook</Link>
        </Button>
      </EmptyState>
    </>
  );
}
