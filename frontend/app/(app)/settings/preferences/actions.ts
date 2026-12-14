'use server'

import { revalidatePath } from 'next/cache'
import { z } from 'zod'
import { apiAction } from '@/lib/server/api'
import {
  DEFAULT_LANDING_PAGE_OPTIONS,
  EXPERIENCE_LEVEL_OPTIONS,
  LEARNING_DOMAIN_OPTIONS,
  LEARNING_GOAL_OPTIONS,
  optionValues,
  LEARNING_STYLE_OPTIONS,
} from '@/lib/constants'
import type { PreferenceValues } from '@/lib/preferences/types'

const changesSchema = z.strictObject({
  experience_level: z.enum(optionValues(EXPERIENCE_LEVEL_OPTIONS)),
  learning_goal: z.enum(optionValues(LEARNING_GOAL_OPTIONS)),
  topics_interest: z.array(z.enum(optionValues(LEARNING_DOMAIN_OPTIONS))).max(LEARNING_DOMAIN_OPTIONS.length),
  preferred_learning_style: z.enum(optionValues(LEARNING_STYLE_OPTIONS)),
  weekly_goal_hrs: z.number().int().min(1).max(168),
  default_landing_page: z.enum(optionValues(DEFAULT_LANDING_PAGE_OPTIONS)),
  timezone: z.string().min(1).max(64),
  language: z.string().min(2).max(16),
  notifications: z.record(z.string().max(40), z.unknown()),
}).partial()

export async function savePreferencesAction(
  changes: Partial<PreferenceValues>,
): Promise<{ ok: boolean; error?: string }> {
  const parsed = changesSchema.safeParse(changes)
  if (!parsed.success) return { ok: false, error: 'Some preferences are not valid.' }
  const result = await apiAction('PATCH', '/api/profile/me', parsed.data)
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your preferences." }
  revalidatePath('/settings/preferences')
  return { ok: true }
}
