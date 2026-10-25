"use client";

import { useEffect } from "react";
import { Button } from "@/components/ui/button";
import { ErrorIllustration } from "@/components/shared/status-illustrations";
import { StatusPage } from "@/components/shared/status-page";

interface ErrorPanelProps {
  error: Error & { digest?: string };
  reset: () => void;
  title?: string;
}

// Body for every route-level error.tsx; only the title differs per route.
export function ErrorPanel({ error, reset, title = "Something went wrong" }: ErrorPanelProps) {
  useEffect(() => {
    console.error(error);
  }, [error]);

  return (
    <StatusPage
      actions={<Button onClick={reset}>Try again</Button>}
      description={error.digest ? `Error ID: ${error.digest}` : "An unexpected error occurred."}
      illustration={<ErrorIllustration />}
      title={title}
    />
  );
}
