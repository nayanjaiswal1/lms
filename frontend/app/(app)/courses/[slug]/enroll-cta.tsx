import { getVariant } from "@/lib/experiments";
import { EnrollButton } from "./enroll-button";

export async function EnrollCta({ courseId, title }: { courseId: string; title: string }) {
  const variant = await getVariant("course_cta");
  return <EnrollButton courseId={courseId} label={variant === "start" ? "Start learning" : undefined} title={title} />;
}
