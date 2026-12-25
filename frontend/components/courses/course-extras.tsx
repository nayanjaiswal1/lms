import Link from "next/link";
import { Award, NotebookText } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import ROUTES from "@/lib/routes";
import { getI18n } from "@/lib/server/i18n";

interface CourseExtrasProps {
  slug: string;
  certificateUuid: string | null;
  hasFinalTest: boolean;
  docsSlug: string | null;
}

export async function CourseExtras({ slug, certificateUuid, hasFinalTest, docsSlug }: CourseExtrasProps) {
  const { t } = await getI18n();
  if (!certificateUuid && !hasFinalTest && !docsSlug) return null;
  return (
    <section aria-label={t("Course extras")} className="grid-responsive-2 mt-8">
      {(certificateUuid || hasFinalTest) && (
        <div className="card-base flex flex-col items-start gap-3 p-5">
          <h2 className="section-title">{certificateUuid ? t("Your certificate") : t("Final test")}</h2>
          <Button asChild variant={certificateUuid ? "outline" : "default"}>
            <Link href={certificateUuid ? ROUTES.certificate(certificateUuid) : ROUTES.courseFinalTest(slug)}>
              <Award aria-hidden className="h-4 w-4" />
              {certificateUuid ? t("View certificate") : t("Take final test")}
            </Link>
          </Button>
        </div>
      )}
      {docsSlug && (
        <div className="card-base flex flex-col items-start gap-3 p-5">
          <h2 className="section-title">{t("Course docs")}</h2>
          <Button asChild variant="outline">
            <Link href={ROUTES.wikiSpace(docsSlug)}>
              <NotebookText aria-hidden className="h-4 w-4" />
              {t("Open the docs")}
            </Link>
          </Button>
        </div>
      )}
    </section>
  );
}
