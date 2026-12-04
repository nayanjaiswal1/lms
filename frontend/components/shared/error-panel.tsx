"use client";

import { startTransition, useEffect } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ErrorIllustration } from "@/components/shared/status-illustrations";
import { StatusPage } from "@/components/shared/status-page";
import { reportClientError } from "@/lib/client/report-error";
import ROUTES from "@/lib/routes";

interface ErrorPanelProps {
  error: Error & { digest?: string };
  reset: () => void;
  title?: string;
}

// Body for every route-level error.tsx; only the title differs per route.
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
          {/* reset() alone re-renders with the cached failed payload; refresh refetches the segment first. */}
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
            {/* Leaving a failed page: forget it so "last visited" doesn't land back on it. */}
            <Link href={ROUTES.LAST_VISITED_RESET} prefetch={false}>Go home</Link>
          </Button>
        </>
      }
      description={error.digest ? `Error ID: ${error.digest}` : "An unexpected error occurred."}
      illustration={<ErrorIllustration />}
      title={title}
    />
  );
}
