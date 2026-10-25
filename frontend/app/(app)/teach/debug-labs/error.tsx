"use client";

import { ErrorPanel } from "@/components/shared/error-panel";

interface ErrorProps {
  error: Error & { digest?: string };
  reset: () => void;
}

export default function DebugLabBuilderError(props: ErrorProps) {
  return <ErrorPanel title="Couldn’t load the debug lab builder" {...props} />;
}
