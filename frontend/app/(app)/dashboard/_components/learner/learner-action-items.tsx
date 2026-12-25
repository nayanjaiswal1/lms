import { ActionItems } from "@/components/cohort/action-items";
import { getMyActionItems } from "@/lib/cohort/server";
import { DashboardSectionHeader } from "../section-header";
import { getI18n } from "@/lib/server/i18n";

export async function LearnerActionItems() {
  const { t } = await getI18n();
  const items = await getMyActionItems().catch(() => []);
  if (items.length === 0) return null;
  return (
    <section aria-labelledby="learner-action-items">
      <DashboardSectionHeader id="learner-action-items" title={t("Action items from your mentor sessions")} />
      <ActionItems linkToSession viewerIsMentor items={items} viewerId={undefined} />
    </section>
  );
}
