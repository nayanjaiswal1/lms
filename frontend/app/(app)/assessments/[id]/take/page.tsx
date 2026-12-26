import type { Metadata } from "next";
import { redirect } from "next/navigation";

import { TestRunner } from "@/components/assessments/test-runner";
import { startAttempt } from "@/lib/assessments/server";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = {
  title: "Take assessment",
  robots: { index: false, follow: false },
};

interface PageProps {
  params: Promise<{ id: string }>;
}

export default async function TakeAssessmentPage({ params }: PageProps) {
  const { id } = await params;

  let payload: Awaited<ReturnType<typeof startAttempt>>;
  try {
    payload = await startAttempt(id);
  } catch {
    redirect(ROUTES.ASSESSMENTS);
  }

  if (payload.attempt.status === "submitted" || payload.attempt.status === "evaluated") {
    redirect(ROUTES.assessmentResult(payload.attempt.id));
  }

  return <TestRunner payload={payload} />;
}
