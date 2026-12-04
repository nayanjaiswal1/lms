import type { Metadata } from "next";
import Link from "next/link";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import type { ErasedAccount } from "@/lib/platform-users";
import ROUTES from "@/lib/routes";
import { apiGetPage } from "@/lib/server/api";
import { requirePlatformOwner } from "@/lib/server/auth";
import { formatDateTime } from "@/lib/tickets/format";

export const metadata: Metadata = { title: "Erased accounts — Platform Console" };
export const dynamic = "force-dynamic";

export default async function ErasedAccountsPage({ searchParams }: { searchParams: Promise<{ cursor?: string }> }) {
  await requirePlatformOwner();
  const { cursor } = await searchParams;
  const page = await apiGetPage<ErasedAccount>("/api/admin/platform/users/erased", cursor);

  return (
    <div className="page-container">
      <PageHeader
        description="Accounts whose owners asked for deletion. Erasure happens at once, so nothing is pending: the name and email are already scrubbed and only the id and time remain."
        title="Erased accounts"
      >
        <Link className="text-sm text-muted-foreground hover:underline" href={ROUTES.PLATFORM_USERS}>
          Back to users
        </Link>
      </PageHeader>
      <section className="card-base mt-6 p-5">
        {page.items.length === 0 ? (
          <p className="empty-state">No accounts have been erased.</p>
        ) : (
          <ul className="stack-sm">
            {page.items.map((a) => (
              <li className="flex flex-wrap justify-between gap-2 text-sm" key={a.id}>
                <code className="break-all">{a.id}</code>
                <span className="text-muted-foreground">{formatDateTime(a.erased_at)}</span>
              </li>
            ))}
          </ul>
        )}
        <div className="flex justify-center gap-2 pt-4">
          {cursor && (
            <Button asChild variant="outline">
              <Link href={ROUTES.PLATFORM_USERS_ERASED}>First page</Link>
            </Button>
          )}
          {page.next_cursor && (
            <Button asChild variant="outline">
              <Link href={`${ROUTES.PLATFORM_USERS_ERASED}?cursor=${encodeURIComponent(page.next_cursor)}`}>
                Older
              </Link>
            </Button>
          )}
        </div>
      </section>
    </div>
  );
}
