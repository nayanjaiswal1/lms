import Link from "next/link";
import { getOpenAdmissions } from "@/lib/cohort/server";
import ROUTES from "@/lib/routes";
import { DashboardSectionHeader } from "../section-header";

export async function LearnerAdmissions() {
  const items = (await getOpenAdmissions().catch(() => [])).filter((g) => (g.is_open && !g.my_status) || g.my_status === "pending" || g.my_status === "waitlisted");
  if (items.length === 0) return null;
  return (
    <section aria-labelledby="learner-admissions">
      <DashboardSectionHeader id="learner-admissions" link={{ href: ROUTES.ADMISSIONS, label: "Open" }} title="Group applications" />
      <p className="text-sm text-muted-foreground">
        {items.map((g) => g.name).slice(0, 3).join(", ")}{items.length > 3 ? ` and ${items.length - 3} more` : ""}.{" "}
        <Link className="underline" href={ROUTES.ADMISSIONS}>Apply or check your status</Link>
      </p>
    </section>
  );
}
