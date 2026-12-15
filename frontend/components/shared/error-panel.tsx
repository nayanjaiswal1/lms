"use client";

import { startTransition, useEffect } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ErrorIllustration } from "@nayanjaiswal1/kit/ui/status-illustrations";
import { StatusPage } from "@/components/shared/status-page";
import { reportClientError } from "@/lib/client/report-error";
import ROUTES from "@/lib/routes";

interface ErrorPanelProps {
  error: Error & { digest?: string };
  reset: () => void;
  title?: string;
}

export function ErrorPanel({ error, reset, title = "Something went wrong" }: ErrorPanelProps) {
  const router = useRouter();
  useEffect(() => {
    console.error(error);
    reportClientError(error);
  }, [error]);

  return (
    <StatusPage
      actions={
        <>
          <Button
            onClick={() =>
              startTransition(() => {
                router.refresh();
                reset();
              })
            }
          >
            Try again
          </Button>
          <Button asChild variant="outline">
            <Link href={ROUTES.LAST_VISITED_RESET} prefetch={false}>Go home</Link>
          </Button>
          {error.digest && (
            <Button asChild variant="ghost">
              <Link href={ROUTES.supportReport(error.digest)} prefetch={false}>Report this problem</Link>
            </Button>
          )}
        </>
      }
      description={error.digest ? `Error ID: ${error.digest}` : "An unexpected error occurred."}
      illustration={<ErrorIllustration />}
      title={title}
    />
  );
}
