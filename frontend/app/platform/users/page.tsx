import type { Metadata } from "next";
import Link from "next/link";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { apiGet } from "@/lib/server/api";
import { getCurrentUser } from "@/lib/server/auth";
import ROUTES from "@/lib/routes";
import { isPlatformOwner } from "@/lib/platform";
import { getPublicPricingTiers } from "@/lib/server/pricing";
import { USER_SEARCH_MIN_CHARS, type PlatformUser } from "@/lib/platform-users";
import { UserSearch } from "./user-search";
import { StaffSection } from "./staff-section";
import { UsersTable } from "./users-table";

export const metadata: Metadata = { title: "Users — Platform Console" };

export default async function PlatformUsersPage({
  searchParams,
}: {
  searchParams: Promise<{ search?: string }>;
}) {
  const search = (await searchParams).search?.trim() ?? "";
  const searched = search.length >= USER_SEARCH_MIN_CHARS;
  const [viewer, tiers, users] = await Promise.all([
    getCurrentUser(),
    getPublicPricingTiers("individual"),
    searched
      ? apiGet<{ items: PlatformUser[] }>(`/api/admin/users?search=${encodeURIComponent(search)}`).then((r) => r.items)
      : Promise.resolve<PlatformUser[]>([]),
  ]);

  const owner = viewer !== null && isPlatformOwner(viewer);

  return (
    <div className="page-container">
      <PageHeader
        description="Find a student by name or email to change their plan or device limit. Every change is recorded."
        title="Users"
      />
      <div className="mt-6">
        <UserSearch />
      </div>
      <section className="mt-6">
        {searched ? (
          <UsersTable canOpenDetail={owner} tiers={tiers} users={users} />
        ) : (
          <div className="empty-state">
            <p className="text-muted-foreground">Type at least {USER_SEARCH_MIN_CHARS} characters to search.</p>
          </div>
        )}
      </section>
      {viewer && owner && (
        <p className="mt-6 text-sm">
          <Link className="text-muted-foreground hover:underline" href={ROUTES.PLATFORM_USERS_ERASED}>
            Erased accounts
          </Link>
        </p>
      )}
      {viewer && owner && <StaffSection ownerId={viewer.id} />}
    </div>
  );
}
