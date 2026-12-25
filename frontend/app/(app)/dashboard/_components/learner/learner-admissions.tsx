import Link from "next/link";
import { getOpenAdmissions } from "@/lib/cohort/server";
import ROUTES from "@/lib/routes";
import { DashboardSectionHeader } from "../section-header";
import { getI18n } from "@/lib/server/i18n";

export async function LearnerAdmissions() {
  const { t } = await getI18n();
  const items = (await getOpenAdmissions().catch(() => [])).filter((g) => (g.is_open && !g.my_status) || g.my_status === "pending" || g.my_status === "waitlisted");
  if (items.length === 0) return null;
  return (
    <section aria-labelledby="learner-admissions">
      <DashboardSectionHeader id="learner-admissions" link={{ href: ROUTES.ADMISSIONS, label: t("Open") }} title={t("Group applications")} />
      <p className="text-sm text-muted-foreground">
        {items.map((g) => g.name).slice(0, 3).join(", ")}{items.length > 3 ? ` ${t("and {count} more", { count: items.length - 3 })}` : ""}.{" "}
        <Link className="underline" href={ROUTES.ADMISSIONS}>{t("Apply or check your status")}</Link>
      </p>
    </section>
  );
}
