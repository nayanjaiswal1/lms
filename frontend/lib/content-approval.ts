export const CONTENT_APPROVAL = { REQUIRED: "required", OFF: "off" } as const;
export type ContentApprovalMode = (typeof CONTENT_APPROVAL)[keyof typeof CONTENT_APPROVAL];

export const CONTENT_APPROVAL_OPTIONS = [
  { label: "Required: an admin approves each imported course version", value: CONTENT_APPROVAL.REQUIRED },
  { label: "Off: imported versions go live once verified", value: CONTENT_APPROVAL.OFF },
] as const;

export const APPROVAL_COMMENT_MAX = 1000;

export interface PendingApproval {
  release: {
    id: string;
    course_id: string;
    seq: number;
    digest: string;
    status: string;
    created_at: string;
  };
  course_slug: string;
  submitted_by: string | null;
  submitter_name: string | null;
  submitted_at: string;
}

export const shortId = (value: string): string => value.replace(/^sha256:/, "").slice(0, 8);
