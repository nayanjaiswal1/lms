"use client";

import { ErrorPanel } from "@/components/shared/error-panel";

interface ErrorProps {
  error: Error & { digest?: string };
  reset: () => void;
}

export default function LabCatalogError(props: ErrorProps) {
  return <ErrorPanel title="Couldn’t load the lab catalog" {...props} />;
}
