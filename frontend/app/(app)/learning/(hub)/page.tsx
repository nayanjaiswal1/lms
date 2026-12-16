import { redirect } from "next/navigation";

import ROUTES from "@/lib/routes";
import { learningAccess } from "@/lib/server/questions";

export default async function LearningPage() {
  const access = await learningAccess();
  redirect(access.questions ? ROUTES.LEARNING_BY_DAY : ROUTES.LEARNING_MISTAKES);
}
