"use server"

import { revalidatePath } from 'next/cache'
import { apiAction, apiUpload } from '@/lib/server/api'
import type { ResumeExtract } from '@/lib/profile/types'

async function patchProfile(
  body: Record<string, unknown>
): Promise<{ error?: string; success?: boolean }> {
  const result = await apiAction('PATCH', '/api/profile/me', body)
  if (!result.ok) {
    return { error: result.error ?? 'Failed to save.' }
  }
  return { success: true }
}

export async function updateBasicInfoAction(
  formData: FormData
): Promise<void> {
  const yearsRaw = formData.get('years_of_experience')
  const result = await patchProfile({
    name: formData.get('name'),
    display_name: formData.get('display_name') || null,
    bio: formData.get('bio') || null,
    current_role: formData.get('current_role') || null,
    years_of_experience: yearsRaw ? Number(yearsRaw) : null,
  })
  if (result.success) revalidatePath('/settings/profile')
}

export async function updatePrivacyAction(
  formData: FormData
): Promise<void> {
  const toBool = (v: FormDataEntryValue | null) => v === 'on'
  const result = await patchProfile({
    public_enabled: toBool(formData.get('public_enabled')),
    show_skills: toBool(formData.get('show_skills')),
    show_achievements: toBool(formData.get('show_achievements')),
    show_certificates: toBool(formData.get('show_certificates')),
    show_activity: toBool(formData.get('show_activity')),
  })
  if (result.success) {
    revalidatePath('/settings/profile')
    revalidatePath('/settings/privacy')
  }
}

export async function updateSocialLinksAction(
  formData: FormData
): Promise<void> {
  const result = await patchProfile({
    social_links: {
      linkedin: formData.get('linkedin') || null,
      github: formData.get('github') || null,
      portfolio: formData.get('portfolio') || null,
    },
  })
  if (result.success) revalidatePath('/settings/profile')
}

export async function addSkillAction(
  _prev: unknown,
  formData: FormData
): Promise<{ error?: string; success?: boolean }> {
  const result = await apiAction('POST', '/api/profile/me/skills', {
    skill_name: formData.get('skill_name'),
    skill_level: formData.get('skill_level'),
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
  const result = await apiAction('DELETE', `/api/profile/me/skills/${skillId}`)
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
  if (extract.social_links) profileFields.social_links = extract.social_links

  if (Object.keys(profileFields).length > 0) {
    const profileResult = await patchProfile(profileFields)
    if (profileResult.error) return profileResult
  }

  if (extract.skills?.length) {
    for (const skill of extract.skills) {
      // best-effort — partial skill failures don't abort the apply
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
