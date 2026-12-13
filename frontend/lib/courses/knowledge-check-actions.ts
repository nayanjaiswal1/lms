"use server"

import { apiAction } from "@/lib/server/api"

export interface KnowledgeCheckSetting {
  knowledge_checks: "on" | "off"
}

export async function saveKnowledgeCheckSettingAction(changes: Partial<KnowledgeCheckSetting>): Promise<{ ok: boolean; error?: string }> {
  const result = await apiAction("POST", "/api/user/onboarding", { ui_prefs: changes })
  return { ok: Boolean(result.ok), error: result.error }
}
