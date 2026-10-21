import { toast } from "sonner"
import { startLabSessionAction } from "@/app/(app)/labs/[labId]/actions"
import { LAB_ERROR_CODES, type LabSession } from "@/lib/labs"
import type { ActionResult } from "@/lib/server/api"

// A full free-tier pool answers 429 lab_capacity_reached + Retry-After.
// Wait and retry instead of making the learner click again; give up after
// MAX_ATTEMPTS and surface the server's message.
const MAX_ATTEMPTS = 5
const DEFAULT_RETRY_SECONDS = 60

/** startLabSessionAction that queues behind a full free pool. */
export async function startLabSessionQueued(
  labId: string,
  idempotencyKey: string,
  moduleId?: string,
): Promise<ActionResult<LabSession>> {
  const noticeId = `lab-queue-${labId}`
  try {
    for (let attempt = 1; ; attempt++) {
      const result = await startLabSessionAction(labId, idempotencyKey, moduleId)
      if (result.code !== LAB_ERROR_CODES.capacityReached || attempt >= MAX_ATTEMPTS) return result
      const wait = result.retryAfter ?? DEFAULT_RETRY_SECONDS
      toast.loading(`Free labs are busy — you're in the queue. Retrying in ${wait}s…`, { id: noticeId })
      await new Promise((resolve) => setTimeout(resolve, wait * 1000))
    }
  } finally {
    toast.dismiss(noticeId)
  }
}
