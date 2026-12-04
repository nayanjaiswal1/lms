import type { Metadata } from "next";
import Link from "next/link";

import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { FEATURE_META, type Feature } from "@/lib/features";
import type { FeatureGroupList } from "@/lib/feature-groups";
import ROUTES from "@/lib/routes";
import { apiGet } from "@/lib/server/api";
import { CreateGroupForm } from "./create-group-form";

export const metadata: Metadata = { title: "Feature groups — Platform Console" };

export default async function FeatureGroupsPage() {
  const { items } = await apiGet<FeatureGroupList>("/api/admin/feature-groups");

  return (
    <div className="page-container">
      <PageHeader
        title="Feature groups"
        description="Preview a feature with a few people first. A feature in a group is hidden from everyone outside it, in the app, the API and the AI connector."
      />

      {items.length === 0 ? (
        <div className="empty-state mt-6">
          <p className="text-muted-foreground">No feature groups yet.</p>
        </div>
      ) : (
        <ul className="stack-sm mt-6">
          {items.map((group) => (
            <li key={group.slug}>
              <Link className="card-interactive block p-5" href={ROUTES.platformFeatureGroup(group.slug)}>
                <span className="flex items-center justify-between gap-3">
                  <span className="min-w-0 truncate font-medium text-foreground">{group.name}</span>
                  <span className="shrink-0 text-sm text-muted-foreground">
                    {group.member_count} {group.member_count === 1 ? "member" : "members"}
                  </span>
                </span>
                {group.description && <span className="mt-1 block text-sm text-muted-foreground">{group.description}</span>}
                <span className="mt-2 block text-sm text-muted-foreground">
                  {group.features.length === 0
                    ? "No features in preview"
                    : group.features.map((key) => FEATURE_META[key as Feature]?.label ?? key).join(", ")}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}

      <section className="mt-10">
        <h2 className="section-title">New group</h2>
        <div className="mt-4">
          <CreateGroupForm />
        </div>
      </section>
    </div>
  );
}
