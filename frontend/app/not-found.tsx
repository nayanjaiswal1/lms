import type { Metadata } from "next";
import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { GoBackButton } from "@/components/shared/go-back-button";
import { NotFoundIllustration } from "@nayanjaiswal1/kit/ui/status-illustrations";
import { StatusPage } from "@/components/shared/status-page";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = { title: "Page not found" };

export default function NotFound() {
  return (
    <StatusPage
      actions={
        <>
          <GoBackButton />
          <Button asChild>
            <Link href={ROUTES.LAST_VISITED_RESET} prefetch={false}>Back to home</Link>
          </Button>
        </>
      }
      code="404"
      description="The page you’re looking for doesn’t exist or has moved."
      illustration={<NotFoundIllustration />}
      title="Page not found"
    />
  );
}
