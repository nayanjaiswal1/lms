"use client"

import { createContext, useContext, useState, type ReactNode } from "react"
import { toast } from "sonner"
import { DebouncedSaver } from "@nayanjaiswal1/kit/lib/debounced-saver"
import { saveKnowledgeCheckSettingAction, type KnowledgeCheckSetting } from "@/lib/courses/knowledge-check-actions"

const saver = new DebouncedSaver<KnowledgeCheckSetting>(saveKnowledgeCheckSettingAction, {
  onError: (message) => toast.error(`${message} The change applies until you reload.`),
})
if (typeof document !== "undefined") saver.flushWhenHidden()

const toSetting = (hidden: boolean): KnowledgeCheckSetting => ({ knowledge_checks: hidden ? "off" : "on" })

interface KnowledgeChecksValue {
  hidden: boolean
  setHidden: (hidden: boolean) => void
}

const KnowledgeChecksContext = createContext<KnowledgeChecksValue>({ hidden: false, setHidden: () => undefined })

export function KnowledgeChecksProvider({ hidden: saved, children }: { hidden: boolean; children: ReactNode }) {
  const [hidden, setLocal] = useState(saved)
  const setHidden = (next: boolean) => {
    setLocal(next)
    saver.queue(toSetting(next), toSetting(saved))
  }
  return <KnowledgeChecksContext.Provider value={{ hidden, setHidden }}>{children}</KnowledgeChecksContext.Provider>
}

export function useHideKnowledgeChecks(): boolean {
  return useContext(KnowledgeChecksContext).hidden
}

export function useSetHideKnowledgeChecks(): (hidden: boolean) => void {
  return useContext(KnowledgeChecksContext).setHidden
}
