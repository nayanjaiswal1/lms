type AttachmentStatus = "requested" | "active" | "declined" | "expired" | "ended"

export interface LabAttachment {
  id: string
  session_id: string
  mentor_id: string
  mentor_name: string
  learner_name: string
  lab_title: string
  status: AttachmentStatus
  can_write: boolean
  requested_at: string
  expires_at: string
  ended_at: string | null
}

export interface RecordingControl {
  id: string | null
  on: boolean
  full: boolean
}

export interface LabSharing {
  attachments: LabAttachment[]
  recording: RecordingControl
}

export type SharingDecision = "accept" | "decline" | "grant" | "revoke" | "end"

export interface WatchableSession {
  session_id: string
  learner_id: string
  learner_name: string
  lab_title: string
  status: "running" | "paused"
  started_at: string
  attachment_id: string | null
  attach_status: "requested" | "active" | null
}

export interface LabRecording {
  id: string
  session_id: string
  learner_name: string
  lab_title: string
  status: "recording" | "ready"
  size_bytes: number
  duration_ms: number
  truncated: boolean
  mine: boolean
  created_at: string
  deletes_at: string
}

export type RecordingEvent = [ms: number, kind: "o" | "r", data: string, terminal: string]

export interface RecordingReplay {
  recording: LabRecording
  events: RecordingEvent[]
}

export interface TerminalScreen {
  write: (data: string | Uint8Array) => void
  resize: (cols: number, rows: number) => void
  reset: () => void
  onInput: (listener: (data: string) => void) => void
}

export interface TerminalSource {
  open: (screen: TerminalScreen) => () => void
}
