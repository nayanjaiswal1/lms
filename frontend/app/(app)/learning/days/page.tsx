import { redirect } from "next/navigation";

import ROUTES from "@/lib/routes";

export default async function LearningDaysPage({ searchParams }: { searchParams: Promise<{ before?: string }> }) {
  const { before } = await searchParams;
  redirect(`${ROUTES.LEARNING_SUBJECTS}?view=days${before ? `&before=${encodeURIComponent(before)}` : ""}`);
}
