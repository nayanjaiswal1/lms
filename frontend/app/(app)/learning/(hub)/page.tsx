import { redirect } from "next/navigation";

import { learningHome } from "@/lib/server/questions";

export default async function LearningIndexPage() {
  redirect(await learningHome());
}
