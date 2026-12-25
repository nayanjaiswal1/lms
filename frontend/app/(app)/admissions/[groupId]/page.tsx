import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { ApplyForm } from "@/components/cohort/apply-form";
import { getApplicantForm, getOpenAdmissions } from "@/lib/cohort/server";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = { title: "Apply" };

interface Props {
  params: Promise<{ groupId: string }>;
}

export default async function ApplyPage({ params }: Props) {
  const { groupId } = await params;
  const [form, open] = await Promise.all([getApplicantForm(groupId).catch(() => null), getOpenAdmissions()]);
  const group = open.find((g) => g.group_id === groupId);
  if (!form || !group || group.my_status) redirect(ROUTES.ADMISSIONS);
  return (
    <div className="page-container max-w-3xl">
      <h1 className="page-title mb-2">Apply to {group.name}</h1>
      {form.intro && <p className="mb-6 whitespace-pre-wrap">{form.intro}</p>}
      <ApplyForm groupId={groupId} questions={form.questions} />
    </div>
  );
}
