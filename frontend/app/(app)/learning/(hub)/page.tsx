import { redirect } from "next/navigation";

import ROUTES from "@/lib/routes";
import { learningAccess } from "@/lib/server/questions";

// My learning opens on the notebook; the overview is a modal (ROUTES.LEARNING_OVERVIEW).
export default async function LearningIndexPage() {
  const access = await learningAccess();
  redirect(access.questions ? ROUTES.LEARNING_SUBJECTS : ROUTES.LEARNING_MISTAKES);
}
