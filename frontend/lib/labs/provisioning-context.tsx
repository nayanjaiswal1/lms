"use client"

import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react"
import { useRouter } from "next/navigation"
import type { ActiveLabSession, SessionStatus } from "@/lib/labs"

const ENDED_CHANNEL = "lab-session-ended"

interface LabProvisioningContextValue {
  session: ActiveLabSession | null
  track: (session: ActiveLabSession) => void
  updateStatus: (sessionId: string, status: SessionStatus) => void
  clear: (sessionId: string) => void
  currentPageLabId: string | null
  registerCurrentPageLab: (labId: string) => void
  unregisterCurrentPageLab: (labId: string) => void
}

const LabProvisioningContext = createContext<LabProvisioningContextValue | null>(null)

interface LabProvisioningProviderProps {
  children: ReactNode
  initialSession: ActiveLabSession | null
}

export function LabProvisioningProvider({ children, initialSession }: LabProvisioningProviderProps) {
  const router = useRouter()
  const [session, setSession] = useState<ActiveLabSession | null>(initialSession)
  const [currentPageLabId, setCurrentPageLabId] = useState<string | null>(null)

  const track = useCallback((next: ActiveLabSession) => setSession(next), [])

  const updateStatus = useCallback((sessionId: string, status: SessionStatus) => {
    setSession((prev) => (prev && prev.session_id === sessionId ? { ...prev, status } : prev))
  }, [])

  const channelRef = useRef<BroadcastChannel | null>(null)

  useEffect(() => {
    const channel = new BroadcastChannel(ENDED_CHANNEL)
    channelRef.current = channel
    channel.onmessage = (e: MessageEvent<string>) => {
      setSession((prev) => (prev && prev.session_id === e.data ? null : prev))
      router.refresh()
    }
    return () => {
      channel.close()
      channelRef.current = null
    }
  }, [router])

  const clear = useCallback((sessionId: string) => {
    setSession((prev) => (prev && prev.session_id === sessionId ? null : prev))
    channelRef.current?.postMessage(sessionId)
  }, [])

  const registerCurrentPageLab = useCallback((labId: string) => setCurrentPageLabId(labId), [])

  const unregisterCurrentPageLab = useCallback((labId: string) => {
    setCurrentPageLabId((prev) => (prev === labId ? null : prev))
  }, [])

  const value = useMemo(
    () => ({ session, track, updateStatus, clear, currentPageLabId, registerCurrentPageLab, unregisterCurrentPageLab }),
    [session, track, updateStatus, clear, currentPageLabId, registerCurrentPageLab, unregisterCurrentPageLab],
  )

  return (
    <LabProvisioningContext.Provider value={value}>
      {children}
    </LabProvisioningContext.Provider>
  )
}

export function useLabProvisioning() {
  const ctx = useContext(LabProvisioningContext)
  if (!ctx) throw new Error("useLabProvisioning must be used within LabProvisioningProvider")
  return ctx
}
