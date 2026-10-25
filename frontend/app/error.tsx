"use client";

import { ErrorPanel } from "@/components/shared/error-panel";

interface ErrorProps {
  error: Error & { digest?: string };
  reset: () => void;
}

export default function Error(props: ErrorProps) {
  return <ErrorPanel {...props} />;
}
