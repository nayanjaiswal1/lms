"use server"

import { revalidatePath } from 'next/cache'
import { apiAction, apiUpload } from '@/lib/server/api'
import type { ResumeExtract } from '@/lib/profile/types'

type SaveResult = { error?: string; success?: boolean }

function text(formData: FormData, key: string): string {
  const v = formData.get(key)
  return typeof v === 'string' ? v.trim() : ''
}

async function patchProfile(
  body: Record<string, unknown>
): Promise<SaveResult> {
  const result = await apiAction('PATCH', '/api/profile/me', body)
  if (!result.ok) {
    return { error: result.error ?? 'Failed to save.' }
  }
  return { success: true }
}

export async function updateBasicInfoAction(
  formData: FormData
): Promise<SaveResult> {
  const name = text(formData, 'name')
  if (!name) return { error: "Full name can't be blank." }
  const yearsRaw = text(formData, 'years_of_experience')
  const years = Number(yearsRaw)
  if (yearsRaw && (!Number.isFinite(years) || years < 0)) {
    return { error: 'Years of experience must be a positive number.' }
  }
  const result = await patchProfile({
    name,
    display_name: text(formData, 'display_name'),
    bio: text(formData, 'bio'),
    current_role: text(formData, 'current_role'),
    years_of_experience: yearsRaw ? years : null,
  })
  if (result.success) revalidatePath('/settings/profile')
  return result
}

export async function updatePrivacyAction(
  formData: FormData
): Promise<SaveResult> {
  const toBool = (v: FormDataEntryValue | null) => v === 'on' || v === 'true' || v === '1'
  const result = await patchProfile({
    public_enabled: toBool(formData.get('public_enabled')),
    show_skills: toBool(formData.get('show_skills')),
    show_achievements: toBool(formData.get('show_achievements')),
    show_certificates: toBool(formData.get('show_certificates')),
    show_activity: toBool(formData.get('show_activity')),
  })
  if (!result.success) return { error: result.error ?? 'Could not save visibility.' }
  const prefs = await apiAction('POST', '/api/user/onboarding', {
    ui_prefs: { leaderboard_name: toBool(formData.get('leaderboard_name')) ? 'on' : 'off' },
  })
  if (!prefs.ok) return { error: prefs.error ?? 'Could not save visibility.' }
  revalidatePath('/settings/profile')
  revalidatePath('/settings/privacy')
  return { success: true }
}

export async function updateSocialLinksAction(
  formData: FormData
): Promise<SaveResult> {
  const result = await patchProfile({
    linkedin: text(formData, 'linkedin'),
    github: text(formData, 'github'),
    portfolio: text(formData, 'portfolio'),
  })
  if (result.success) revalidatePath('/settings/profile')
  return result
}

export async function addSkillAction(
  _prev: unknown,
  formData: FormData
): Promise<{ error?: string; success?: boolean }> {
  const skillName = text(formData, 'skill_name')
  if (!skillName) return { error: 'Skill name is required.' }
  const result = await apiAction('POST', '/api/profile/me/skills', {
    skill_name: skillName,
    skill_level: text(formData, 'skill_level'),
  })
  if (!result.ok) {
    return { error: result.error ?? 'Failed to add skill.' }
  }
  revalidatePath('/settings/profile')
  return { success: true }
}

export async function removeSkillAction(
  skillId: string
): Promise<{ error?: string }> {
  const result = await apiAction('DELETE', `/api/profile/me/skills/${encodeURIComponent(skillId)}`)
  if (!result.ok) {
    return { error: result.error ?? 'Failed to remove skill.' }
  }
  revalidatePath('/settings/profile')
  return {}
}

export async function parseResumeAction(
  _prev: unknown,
  formData: FormData
): Promise<{ data?: ResumeExtract; error?: string }> {
  const file = formData.get('resume')
  if (!(file instanceof File)) return { error: 'No file provided.' }

  const upload = new FormData()
  upload.append('resume', file)
  const result = await apiUpload<ResumeExtract>('/api/profile/me/resume/parse', upload)
  if (!result.ok) {
    return { error: result.error ?? 'Failed to parse resume. Please try again.' }
  }
  return { data: result.data }
}

export async function applyResumeAction(
  _prev: unknown,
  formData: FormData
): Promise<{ error?: string; success?: boolean }> {
  const raw = formData.get('extract') as string | null
  if (!raw) return { error: 'No extracted data provided.' }

  let extract: ResumeExtract
  try {
    extract = JSON.parse(raw) as ResumeExtract
  } catch {
    return { error: 'Invalid data. Please parse the resume again.' }
  }

  const profileFields: Record<string, unknown> = {}
  if (extract.name) profileFields.name = extract.name
  if (extract.bio) profileFields.bio = extract.bio
  if (extract.current_role) profileFields.current_role = extract.current_role
  if (extract.years_of_experience !== undefined)
    profileFields.years_of_experience = extract.years_of_experience
  if (extract.social_links) {
    const { linkedin, github, portfolio } = extract.social_links
    if (linkedin) profileFields.linkedin = linkedin
    if (github) profileFields.github = github
    if (portfolio) profileFields.portfolio = portfolio
  }

  if (Object.keys(profileFields).length > 0) {
    const profileResult = await patchProfile(profileFields)
    if (profileResult.error) return profileResult
  }

  if (extract.skills?.length) {
    for (const skill of extract.skills) {
      await apiAction('POST', '/api/profile/me/skills', skill)
    }
  }

  revalidatePath('/settings/profile')
  return { success: true }
}

export async function uploadAvatarAction(
  formData: FormData
): Promise<void> {
  const file = formData.get('avatar') as File | null
  if (!file) return

  const body = new FormData()
  body.append('avatar', file)

  const result = await apiUpload('/api/profile/me/avatar', body)
  if (!result.ok) {
    console.error('Failed to upload avatar:', result.error)
    return
  }
  revalidatePath('/settings/profile')
}
