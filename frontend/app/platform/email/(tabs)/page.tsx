import type { Metadata } from "next";

import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { EMAIL_SEARCH_MAX, type PlatformEmail } from "@/lib/platform-email";
import { apiGet } from "@/lib/server/api";
import { requirePlatformStaff } from "@/lib/server/auth";
import { LogFilters } from "../log-filters";
import { LogTable } from "../log-table";

export const metadata: Metadata = { title: "Email delivery log — Platform Console" };
export const dynamic = "force-dynamic";

export default async function PlatformEmailLogPage({
  searchParams,
}: {
  searchParams: Promise<{ search?: string; status?: string; category?: string }>;
}) {
  await requirePlatformStaff();
  const sp = await searchParams;
  const params = new URLSearchParams();
  const search = sp.search?.trim().slice(0, EMAIL_SEARCH_MAX);
  if (search) params.set("search", search);
  if (sp.status) params.set("status", sp.status);
  if (sp.category) params.set("category", sp.category);
  const query = params.toString();
  const page = await apiGet<Page<PlatformEmail>>(`/api/admin/platform/email/log${query ? `?${query}` : ""}`);

  return (
    <>
      <LogFilters />
      <section className="mt-6">
        {page.items.length === 0 ? (
          <div className="empty-state">
            <p className="text-muted-foreground">No emails match.</p>
          </div>
        ) : (
          <LogTable page={page} query={query} />
        )}
      </section>
    </>
  );
}
