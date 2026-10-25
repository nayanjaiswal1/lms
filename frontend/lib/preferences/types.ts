/** Preference fields saved to the account through `PATCH /api/profile/me`. */
export interface PreferenceValues {
  experience_level: string | null
  learning_goal: string | null
  topics_interest: string[]
  preferred_learning_style: string | null
  weekly_goal_hrs: number | null
  default_landing_page: string | null
  timezone: string | null
  language: string | null
  /** Whole map: the backend replaces it, so every send carries all keys. */
  notifications: Record<string, unknown>
}
