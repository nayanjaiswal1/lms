import type { Metadata } from "next";
import { notFound } from "next/navigation";

import { Breadcrumb } from "@/components/shared/breadcrumb";
import { LoadMoreButton } from "@/components/shared/load-more-button";
import { PageHeader } from "@/components/shared/page-header";
import { MEMBER_PAGE, type FeatureGroupList, type FeatureGroupMember } from "@/lib/feature-groups";
import type { Page } from "@/lib/pagination";
import ROUTES from "@/lib/routes";
import { apiGet } from "@/lib/server/api";
import { AddMemberForm } from "./add-member-form";
import { GroupFeatures } from "./group-features";
import { RemoveMemberButton } from "./remove-member-button";

export const metadata: Metadata = { title: "Feature group — Platform Console" };

export default async function FeatureGroupPage({
  params,
  searchParams,
}: {
  params: Promise<{ slug: string }>;
  searchParams: Promise<{ limit?: string }>;
}) {
  const [{ slug }, query] = await Promise.all([params, searchParams]);
  const { items, available_features } = await apiGet<FeatureGroupList>("/api/admin/feature-groups");
  const group = items.find((g) => g.slug === slug);
  if (!group) notFound();

  const limit = Math.min(Number(query.limit) || MEMBER_PAGE.limit, MEMBER_PAGE.max);
  const members = await apiGet<Page<FeatureGroupMember>>(
    `/api/admin/feature-groups/${encodeURIComponent(slug)}/members?limit=${limit}`,
  );
  const heldElsewhere = items.filter((g) => g.slug !== slug).flatMap((g) => g.features);

  return (
    <div className="page-container">
      <Breadcrumb items={[{ href: ROUTES.PLATFORM_FEATURE_GROUPS, label: "Feature groups" }, { label: group.name }]} />
      <PageHeader title={group.name} description={group.description || undefined} />

      <section className="mt-6">
        <h2 className="section-title">Features in preview</h2>
        <GroupFeatures available={available_features} group={group} heldElsewhere={heldElsewhere} />
      </section>

      <section className="mt-10">
        <h2 className="section-title">Members ({group.member_count})</h2>
        <div className="mt-4">
          <AddMemberForm slug={slug} />
        </div>
        {members.items.length === 0 ? (
          <div className="empty-state mt-4">
            <p className="text-muted-foreground">No members yet. Features in this group are open to no one through it.</p>
          </div>
        ) : (
          <ul className="stack-sm mt-4">
            {members.items.map((member) => (
              <li className="card-base flex items-center justify-between gap-3 p-4" key={member.user_id}>
                <div className="min-w-0">
                  <p className="truncate font-medium text-foreground">{member.name}</p>
                  <p className="truncate text-sm text-muted-foreground">{member.email}</p>
                </div>
                <RemoveMemberButton name={member.name} slug={slug} userId={member.user_id} />
              </li>
            ))}
          </ul>
        )}
        {/* ponytail: shows at most MEMBER_PAGE.max people; page by next_cursor if a group outgrows that. */}
        <LoadMoreButton
          defaultLimit={MEMBER_PAGE.limit}
          hasMore={Boolean(members.next_cursor)}
          max={MEMBER_PAGE.max}
          step={MEMBER_PAGE.limit}
        />
      </section>
    </div>
  );
}
