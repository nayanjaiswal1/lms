import { redirect } from "next/navigation";
import Link from "next/link";
import { FileText } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { JDForm } from "@/components/questions/jd-form";
import { learningAccess, listJDAnalyses } from "@/lib/server/questions";
import { getUnavailableNotice } from "@/lib/server/unavailable";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";

export const metadata = { title: "JD Preparation" };

export default async function JDPrepPage() {
  const access = await learningAccess();
  if (!access.questions) redirect(`${ROUTES.UNAVAILABLE}?reason=permission`);
  const analyses = await listJDAnalyses();
  if (analyses[0]) redirect(ROUTES.learningJD(analyses[0].id));
  if (!access.ai) {
    const notice = await getUnavailableNotice("feature", FEATURES.PRACTICE_AI);
    return (
      <EmptyState
        action={notice.action && <Button asChild size="sm" variant="outline"><Link href={notice.action.href}>{notice.action.label}</Link></Button>}
        icon={<FileText />}
        title="JD analysis needs AI"
      >
        {notice.description} You can also ask Claude to analyze the JD for you.
      </EmptyState>
    );
  }
  return (
    <section className="card-base mx-auto max-w-2xl p-5">
      <h2 className="mb-1 font-semibold">Analyze a job description</h2>
      <p className="mb-4 text-sm text-muted-foreground">It is mapped onto the questions you already have and turned into a preparation plan.</p>
      <JDForm />
    </section>
  );
}
