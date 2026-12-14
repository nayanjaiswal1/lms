import { redirect } from "next/navigation";
import { FileText } from "lucide-react";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { JDForm } from "@/components/questions/jd-form";
import { learningAccess, listJDAnalyses } from "@/lib/server/questions";
import ROUTES from "@/lib/routes";

export const metadata = { title: "JD Preparation" };

export default async function JDPrepPage() {
  const access = await learningAccess();
  if (!access.questions) redirect(`${ROUTES.UNAVAILABLE}?reason=permission`);
  const analyses = await listJDAnalyses();
  if (analyses[0]) redirect(ROUTES.learningJD(analyses[0].id));
  if (!access.ai) {
    return <EmptyState icon={<FileText />} title="JD analysis needs AI">Ask your admin to enable AI practice, or ask Claude to analyze the JD for you.</EmptyState>;
  }
  return (
    <section className="card-base mx-auto max-w-2xl p-5">
      <h2 className="mb-1 font-semibold">Analyze a job description</h2>
      <p className="mb-4 text-sm text-muted-foreground">It is mapped onto the questions you already have and turned into a preparation plan.</p>
      <JDForm />
    </section>
  );
}
