import { toast } from "sonner"

export const LAB_FAILED_MESSAGE =
  "The lab environment could not be provisioned. This is usually a temporary infrastructure issue. Please try again."

export function showLabFailedToast(sessionId: string, message: string | undefined, onRetry: () => void): void {
  toast.error("Lab failed to start", {
    id: `lab-failed-${sessionId}`,
    description: message || LAB_FAILED_MESSAGE,
    duration: 10000,
    action: { label: "Try again", onClick: onRetry },
  })
}
