"use client"

import { ErrorPanel } from "@/components/shared/error-panel"

interface ErrorProps {
  error: Error & { digest?: string }
  reset: () => void
}

export default function LearnerLabsError(props: ErrorProps) {
  return <ErrorPanel title="Couldn’t load learner labs" {...props} />
}
