import type { DebugUiMode } from '@/lib/constants'

export type LabType = 'terminal' | 'code' | 'playground' | 'guided' | 'sandbox' | 'debug'

type LabWorkspaceLayout = 'split' | 'console'

export type LabCodeLanguage = 'javascript' | 'python' | 'typescript'

export interface VerifyTaskResult {
  passed: boolean
  attempts: number
  score_added: number
  stdout: string
  stderr: string
  session_completed: boolean
}

export type SessionStatus =
  | 'provisioning'
  | 'running'
  | 'paused'
  | 'completed'
  | 'expired'
  | 'failed'
  | 'terminated_abuse'

export type TaskStatus = 'pending' | 'passed' | 'skipped'

type SessionEndReason = 'time_limit' | 'idle_timeout' | 'no_capacity' | 'user_ended'

type LabTaskGrader = 'script' | 'writeup_review'

export interface LabTask {
  task_id: string
  position: number
  title: string
  description: string
  points: number
  is_optional: boolean
  grader: LabTaskGrader
}

export interface Lab {
  id: string
  title: string
  lab_type: LabType
  language: LabCodeLanguage | null
  max_duration: number
  max_resets: number
  hint_penalty_pct: number
  description: string | null
  layout: LabWorkspaceLayout
  preview_port: number
  has_run_script: boolean
  has_cluster: boolean
  tasks: LabTask[]
}

export interface LabPort {
  port: number
  process_name?: string
}

export interface LabPortsData {
  ports: LabPort[]
}

export interface LabRunResult {
  exit_code: number
  stdout: string
  stderr: string
}

export interface LabSubmitTaskResult {
  task_id: string
  passed: boolean
  stdout?: string
  stderr?: string
}

export interface LabSubmitResult {
  results: LabSubmitTaskResult[]
  score: number
  session_completed: boolean
}

export interface TaskCompletion {
  task_id: string
  status: TaskStatus
  attempts: number
  hints_used: number
}

export interface HintResult {
  level: number
  content: string
  hints_used: number
  hints_remaining: number
  hint_penalty_pct: number
}

export const MAX_HINTS_PER_TASK = 3

export interface LabSession {
  id: string
  lab_id: string
  task_version_id: string
  status: SessionStatus
  score: number
  reset_count: number
  expires_at: string
  started_at: string
  completed_at: string | null
  last_active_at: string
  end_reason: SessionEndReason | null
  provision_error?: string | null
  variant_key?: string | null
  module_id?: string | null
  required_passed_at?: string | null
  mission_started_at?: string | null
}

interface DebugSessionBlock {
  brief: string
  ide_port: number
  app_ports: number[]
}

export interface LabKindBlocks {
  debug?: DebugSessionBlock
}

export type LabKindBlock = NonNullable<LabKindBlocks[keyof LabKindBlocks]>

export type GetSessionResponse = {
  session: LabSession
  task_completions: TaskCompletion[]
  lab_ui?: DebugUiMode
} & LabKindBlocks

type LabCatalogStatus = 'not_started' | 'in_progress' | 'completed'

export interface LabCatalogEntry {
  lab_id: string
  title: string
  lab_type: LabType
  stack: string
  category: string
  difficulty: string
  skills: string[]
  max_duration: number
  status: LabCatalogStatus
  best_score: number | null
}

export interface ActiveLabSession {
  session_id: string
  lab_id: string
  lab_title: string
  lab_type: LabType
  status: SessionStatus
  started_at: string
  expires_at: string
  last_active_at: string
}

export const LAB_CHECK_CLIENT_TIMEOUT_MS = 310_000

export const LAB_ERROR_CODES = {
  sessionExpired: 'lab_session_expired',
  sessionCompletedAtDeadline: 'lab_session_completed_at_deadline',
  sessionAlreadyEnded: 'lab_session_already_ended',
  rateLimited: 'rate_limited',
  graderBusy: 'grader_busy',
  graderTimeout: 'grader_timeout',
  hintNotSupported: 'hint_not_supported',
  maxHintsReached: 'max_hints_reached',
  writeupReviewLimit: 'writeup_review_limit',
  snippetDailyLimit: 'snippet_daily_limit',
  aiUnavailable: 'ai_unavailable',
  notFound: 'lab_not_found',
  forbidden: 'lab_forbidden',
  sessionActive: 'lab_session_active',
  capacityReached: 'lab_capacity_reached',
  userHasActiveSession: 'lab_other_session_active',
  sessionNotRunning: 'lab_session_not_running',
  noRunScript: 'lab_no_run_script',
  labNotPublished: 'lab_not_published',
  maxResetsReached: 'max_resets_reached',
  taskNotOptional: 'task_not_optional',
  executorUnavailable: 'executor_unavailable',
  invalidPath: 'invalid_path',
  imageNotAllowed: 'lab_image_not_allowed',
  provisioningUnstable: 'lab_provisioning_unstable',
  resetFailed: 'lab_reset_failed',
  labTypeUnsupported: 'lab_type_unsupported',
  contentTooLarge: 'content_too_large',
  kindLabNotBuilt: 'lab_not_built',
  bundleStoreUnavailable: 'bundle_store_unavailable',
  noDebrief: 'debrief_unavailable',
  missionOff: 'lab_mission_off',
  missionNotStarted: 'lab_mission_not_started',
} as const

export function isLabSessionAlreadyEnded(code: string | undefined): boolean {
  return code === LAB_ERROR_CODES.sessionAlreadyEnded
}

export function isLabSessionGone(code: string | undefined): boolean {
  return code === LAB_ERROR_CODES.sessionAlreadyEnded || code === LAB_ERROR_CODES.sessionNotRunning
}

export function isLabCompletedAtDeadline(code: string | undefined): boolean {
  return code === LAB_ERROR_CODES.sessionCompletedAtDeadline
}

export function isLabSessionExpired(code: string | undefined): boolean {
  return code === LAB_ERROR_CODES.sessionExpired
}

export function isLabSessionActive(status: SessionStatus): boolean {
  return status === 'running' || status === 'paused'
}
