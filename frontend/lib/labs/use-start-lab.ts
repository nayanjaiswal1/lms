"use client"

import { useCallback } from "react"
import { toast } from "sonner"
import { startLabSessionQueued } from "@/lib/labs/start-with-queue"
import { useLabProvisioning } from "@/lib/labs/provisioning-context"
import type { Lab, LabSession } from "@/lib/labs"

export type StartableLab = Pick<Lab, "id" | "title" | "lab_type">

export function useStartLab(): (lab: StartableLab, moduleId?: string) => Promise<LabSession | null> {
  const { track } = useLabProvisioning()
  return useCallback(
    async (lab, moduleId) => {
      try {
        const result = await startLabSessionQueued(lab.id, crypto.randomUUID(), moduleId)
        if (result.error || !result.data) {
          toast.error(result.error ?? "Failed to start lab session.")
          return null
        }
        track({
          session_id: result.data.id,
          lab_id: lab.id,
          lab_title: lab.title,
          lab_type: lab.lab_type,
          status: result.data.status,
          started_at: result.data.started_at,
          expires_at: result.data.expires_at,
          last_active_at: result.data.last_active_at,
        })
        return result.data
      } catch {
        toast.error("Something went wrong. Please try again.")
        return null
      }
    },
    [track],
  )
}
