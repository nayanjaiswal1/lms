export interface DiscussionThread {
  id: string;
  course_id: string;
  module_id: string | null;
  module_title: string | null;
  author_id: string | null;
  author_name: string;
  title: string;
  body: string;
  tags: string[];
  is_pinned: boolean;
  is_locked: boolean;
  accepted_reply_id: string | null;
  last_activity_at: string;
  created_at: string;
  replies: number;
  score: number;
  my_vote: number;
  subscribed: boolean;
}

export interface DiscussionReply {
  id: string;
  author_id: string | null;
  author_name: string;
  body: string;
  created_at: string;
  score: number;
  my_vote: number;
}

export interface DiscussionFilter {
  module_id?: string;
  tag?: string;
  q?: string;
}

export function discussionQuery(filter: DiscussionFilter, extra: Record<string, string> = {}): string {
  const params = new URLSearchParams(extra);
  for (const key of ["module_id", "tag", "q"] as const) {
    const value = filter[key];
    if (value) params.set(key, value);
  }
  const qs = params.toString();
  return qs ? `?${qs}` : "";
}
