"use client"

import { createContext, useContext, useEffect, useState, useTransition, type ReactNode } from "react"
import { useRouter } from "next/navigation"
import { toast } from "sonner"
import { endLabSessionAction } from "@/app/(app)/labs/[labId]/actions"
import { useStartLab } from "@/lib/labs/use-start-lab"
import { isLabAuthError, type LabVerifyBridge } from "@/components/labs/lab-workspace-content"
import { useLabProvisioning } from "@/lib/labs/provisioning-context"
import { isLabSessionAlreadyEnded, type GetSessionResponse, type Lab } from "@/lib/labs"
import ROUTES from "@/lib/routes"

interface LessonLabContextValue {
  lab: Lab
  initialSession: GetSessionResponse | null
  verifyBridge: LabVerifyBridge | null
  setVerifyBridge: (bridge: LabVerifyBridge) => void
  isStarting: boolean
  isEnding: boolean
  isOtherLabActive: boolean
  handleStart: () => void
  handleEnd: () => void
}

const LessonLabContext = createContext<LessonLabContextValue | null>(null)

export function useLessonLab(): LessonLabContextValue {
  const ctx = useContext(LessonLabContext)
  if (!ctx) throw new Error("useLessonLab must be used within LessonLabProvider")
  return ctx
}

interface LessonLabProviderProps {
  lab: Lab
  initialSession: GetSessionResponse | null
  children: ReactNode
}

export function LessonLabProvider({ lab, initialSession, children }: LessonLabProviderProps) {
  const router = useRouter()
  const { session: activeSession, clear, registerCurrentPageLab, unregisterCurrentPageLab } = useLabProvisioning()
  const startLab = useStartLab()
  const [isStarting, startStarting] = useTransition()
  const [isEnding, startEnding] = useTransition()
  const [verifyBridge, setVerifyBridge] = useState<LabVerifyBridge | null>(null)

  useEffect(() => {
    registerCurrentPageLab(lab.id)
    return () => unregisterCurrentPageLab(lab.id)
  }, [lab.id, registerCurrentPageLab, unregisterCurrentPageLab])

  const isOtherLabActive = activeSession !== null && activeSession.lab_id !== lab.id

  const handleStart = () => {
    if (isOtherLabActive) {
      toast.error(`${activeSession.lab_title} is still running`, {
        description: "End it to start this lab instead — you can only run one lab at a time.",
      })
      return
    }

    startStarting(async () => {
      if (await startLab(lab)) router.refresh()
    })
  }

  const handleEnd = () => {
    if (!initialSession) return
    const sessionId = initialSession.session.id
    startEnding(async () => {
      const res = await endLabSessionAction(sessionId)
      if (!res.ok && !isLabSessionAlreadyEnded(res.code)) {
        const msg = res.error ?? "Failed to end lab. Please try again."
        if (isLabAuthError(res)) {
          router.push(ROUTES.LOGIN)
          return
        }
        toast.error(msg)
        return
      }
      clear(sessionId)
      router.refresh()
    })
  }

  return (
    <LessonLabContext.Provider
      value={{
        lab,
        initialSession,
        verifyBridge,
        setVerifyBridge,
        isStarting,
        isEnding,
        isOtherLabActive,
        handleStart,
        handleEnd,
      }}
    >
      {children}
    </LessonLabContext.Provider>
  )
}
