import type { Metadata } from "next";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { RedeemForm } from "./redeem-form";

export const metadata: Metadata = { title: "Use a gift code" };

export default async function RedeemPage({ searchParams }: { searchParams: Promise<{ code?: string }> }) {
  const { code } = await searchParams;
  return (
    <div className="page-container max-w-xl">
      <PageHeader description="The course is added to your account." title="Use a gift code" />
      <RedeemForm code={code ?? ""} />
    </div>
  );
}
