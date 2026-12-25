import { ActionItems } from "@/components/cohort/action-items";
import { getMyActionItems } from "@/lib/cohort/server";
import { DashboardSectionHeader } from "../section-header";

export async function LearnerActionItems() {
  const items = await getMyActionItems().catch(() => []);
  if (items.length === 0) return null;
  return (
    <section aria-labelledby="learner-action-items">
      <DashboardSectionHeader id="learner-action-items" title="Action items from your mentor sessions" />
      <ActionItems linkToSession viewerIsMentor items={items} viewerId={undefined} />
    </section>
  );
}
