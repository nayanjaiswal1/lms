import type { Metadata } from "next";
import Link from "next/link";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { StudentAssessmentsView } from "@/app/(app)/assessments/student-assessments-view";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = { title: "My tests" };

export default function MyAssessmentsPage() {
  return (
    <StudentAssessmentsView>
      <Button asChild variant="outline">
        <Link href={ROUTES.ASSESSMENTS}>All assessments</Link>
      </Button>
    </StudentAssessmentsView>
  );
}
