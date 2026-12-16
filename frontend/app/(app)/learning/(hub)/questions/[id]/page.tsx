import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

export default async function QuestionRedirect({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  redirect(`${ROUTES.LEARNING_SUBJECTS}?question=${encodeURIComponent(id)}`);
}
