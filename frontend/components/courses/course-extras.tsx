import Link from "next/link";
import { Award, NotebookText, Terminal } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import ROUTES from "@/lib/routes";

interface CourseExtrasProps {
  slug: string;
  certificateUuid: string | null;
  hasFinalTest: boolean;
  docsSlug: string | null;
  outputQuestionCount: number;
}

export function CourseExtras({ slug, certificateUuid, hasFinalTest, docsSlug, outputQuestionCount }: CourseExtrasProps) {
  return (
    <section aria-label="Course extras" className="grid-responsive-2 mt-8">
      {(certificateUuid || hasFinalTest) && (
        <div className="card-base flex flex-col items-start gap-3 p-5">
          <h2 className="section-title">{certificateUuid ? "Your certificate" : "Final test"}</h2>
          <Button asChild variant={certificateUuid ? "outline" : "default"}>
            <Link href={certificateUuid ? ROUTES.certificate(certificateUuid) : ROUTES.courseFinalTest(slug)}>
              <Award aria-hidden className="h-4 w-4" />
              {certificateUuid ? "View certificate" : "Take final test"}
            </Link>
          </Button>
        </div>
      )}
      {docsSlug && (
        <div className="card-base flex flex-col items-start gap-3 p-5">
          <h2 className="section-title">Course docs</h2>
          <Button asChild variant="outline">
            <Link href={ROUTES.wikiSpace(docsSlug)}>
              <NotebookText aria-hidden className="h-4 w-4" />
              Open the docs
            </Link>
          </Button>
        </div>
      )}
      {outputQuestionCount > 0 && (
        <div className="card-base flex flex-col items-start gap-3 p-5">
          <div className="flex flex-col gap-1">
            <h2 className="section-title">Predict the output</h2>
            <p className="font-mono text-xs text-muted-foreground">{outputQuestionCount} snippets · check all at once</p>
          </div>
          <Button asChild variant="outline">
            <Link href={ROUTES.courseOutput(slug)}>
              <Terminal aria-hidden className="h-4 w-4" />
              Practice
            </Link>
          </Button>
        </div>
      )}
    </section>
  );
}
