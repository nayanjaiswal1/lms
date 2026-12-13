import type { Metadata } from "next";
import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { GoBackButton } from "@/components/shared/go-back-button";
import { NotFoundIllustration } from "@nayanjaiswal1/kit/ui/status-illustrations";
import { StatusPage } from "@/components/shared/status-page";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = { title: "Not available", robots: { index: false, follow: false } };

const MESSAGES = {
  permission: "Your role in this organization doesn't include this page. Ask your organization's admin if you need it.",
  feature: "Your organization hasn't turned this on. Ask your organization's admin if you need it.",
} as const;

export default async function UnavailablePage({ searchParams }: { searchParams: Promise<{ reason?: string }> }) {
  const { reason } = await searchParams;
  const description = reason === "feature" ? MESSAGES.feature : MESSAGES.permission;
  return (
    <StatusPage
      actions={
        <>
          <GoBackButton />
          <Button asChild>
            <Link href={ROUTES.DASHBOARD}>Go to dashboard</Link>
          </Button>
        </>
      }
      description={description}
      illustration={<NotFoundIllustration />}
      title="Not available for your account"
    />
  );
}
