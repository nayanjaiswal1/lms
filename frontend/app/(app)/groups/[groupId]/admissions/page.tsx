import type { Metadata } from "next";
import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { AdmissionFormEditor } from "@/components/cohort/admission-form-editor";
import { ApplicationCard } from "@/components/cohort/application-card";
import { getAdmissionForm, getApplications } from "@/lib/cohort/server";
import { APPLICATION_LABELS } from "@/lib/cohort/labels";

export const metadata: Metadata = { title: "Admissions" };

interface Props {
  params: Promise<{ groupId: string }>;
  searchParams: Promise<{ status?: string; q?: string; page?: string }>;
}

export default async function GroupAdmissionsPage({ params, searchParams }: Props) {
  const [{ groupId }, filter] = await Promise.all([params, searchParams]);
  const [form, applications] = await Promise.all([getAdmissionForm(groupId), getApplications(groupId, filter)]);
  const page = Number(filter.page ?? "1");
  const pages = Math.max(1, Math.ceil(applications.total / applications.page_size));
  const pageHref = (n: number) => `?${new URLSearchParams({ ...(filter.status && { status: filter.status }), ...(filter.q && { q: filter.q }), page: String(n) })}`;

  return (
    <section className="flex flex-col gap-6">
      <AdmissionFormEditor form={form} groupId={groupId} />
      <search>
      <form className="flex flex-wrap items-end gap-3">
        <label className="flex flex-col gap-1 text-sm">
          Status
          <select className="h-9 rounded-md border border-input bg-background px-3" defaultValue={filter.status ?? ""} name="status">
            <option value="">All</option>
            {Object.entries(APPLICATION_LABELS).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          </select>
        </label>
        <label className="flex flex-col gap-1 text-sm" htmlFor="application-search">
          Name or email
          <Input id="application-search" defaultValue={filter.q ?? ""} name="q" />
        </label>
        <Button type="submit" variant="outline">Search</Button>
      </form>
      </search>
      <h2 className="subsection-title">Applications ({applications.total})</h2>
      {applications.items.length === 0 && <p className="text-sm text-muted-foreground">No applications here. The best scores come first, then the earliest.</p>}
      {applications.items.map((a) => <ApplicationCard application={a} groupId={groupId} key={a.id} />)}
      {pages > 1 && (
        <nav aria-label="Pages" className="flex items-center gap-3 text-sm">
          {page > 1 && <Link href={pageHref(page - 1)}>Previous</Link>}
          <span>Page {page} of {pages}</span>
          {page < pages && <Link href={pageHref(page + 1)}>Next</Link>}
        </nav>
      )}
    </section>
  );
}
