"use client"

import { ErrorPanel } from "@/components/shared/error-panel"

interface ErrorProps {
  error: Error & { digest?: string }
  reset: () => void
}

export default function LabRecordingsError(props: ErrorProps) {
  return <ErrorPanel title="Couldn’t load the recording" {...props} />
}
