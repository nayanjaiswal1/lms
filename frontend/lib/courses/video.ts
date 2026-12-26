import type { AwardResult } from "@/lib/server/rewards";

export const VIDEO_ACCEPT = "video/mp4,video/webm";
export const VIDEO_MIME_TYPES = ["video/mp4", "video/webm"];
export const MAX_CAPTION_BYTES = 900_000;

const URL_REFRESH_MARGIN_MS = 2 * 60 * 1000;
export const WATCH_FLUSH_MS = 20_000;
export const PLAYER_CHECK_MS = 5_000;

const MAX_TICK_MS = 5_000;
const END_MARGIN_SECONDS = 5;

export interface VideoCaption {
  language: string;
  label: string;
}

export interface LessonVideo {
  url: string;
  expires_at: string;
  duration_seconds: number | null;
  captions: VideoCaption[];
}

export interface VideoUpload {
  id: string;
  state: "uploading" | "ready" | "failed";
  error_message: string;
  created_at: string;
}

export interface ManagedVideo {
  current: LessonVideo | null;
  upload: VideoUpload | null;
  captions_usable: boolean;
  max_upload_bytes: number;
}

export interface VideoUploadTicket {
  upload_id: string;
  upload_url: string;
  upload_fields: Record<string, string>;
}

interface WatchBeat {
  watched_seconds: number;
  position_seconds: number;
  furthest_seconds: number;
}

export interface WatchState {
  watched_seconds: number;
  furthest_seconds: number;
  completed: boolean;
  rewards?: AwardResult;
}

export function captionUrl(moduleId: string, language: string): string {
  return `/api/modules/${moduleId}/video/captions/${language}`;
}

export function needsNewUrl(expiresAt: string, now: number): boolean {
  return Date.parse(expiresAt) - now < URL_REFRESH_MARGIN_MS;
}

export function resumeFrom(savedSeconds: number, durationSeconds: number): number {
  if (savedSeconds <= 0) return 0;
  if (Number.isFinite(durationSeconds) && savedSeconds >= durationSeconds - END_MARGIN_SECONDS) return 0;
  return savedSeconds;
}

export interface WatchTracker {
  tick: (now: number, position: number, playing: boolean) => void;
  take: () => WatchBeat | null;
  giveBack: (beat: WatchBeat) => void;
}

export function createWatchTracker(startPosition: number): WatchTracker {
  let watchedMs = 0;
  let lastTick: number | null = null;
  let position = startPosition;
  let sentPosition = Math.floor(startPosition);
  let furthest = 0;
  return {
    tick(now, at, playing) {
      if (lastTick !== null) watchedMs += Math.min(Math.max(now - lastTick, 0), MAX_TICK_MS);
      lastTick = playing ? now : null;
      position = at;
      if (playing) furthest = Math.max(furthest, at);
    },
    take() {
      const watched = Math.floor(watchedMs / 1000);
      const at = Math.floor(position);
      if (watched === 0 && at === sentPosition) return null;
      watchedMs -= watched * 1000;
      sentPosition = at;
      return { watched_seconds: watched, position_seconds: at, furthest_seconds: Math.floor(furthest) };
    },
    giveBack(beat) {
      watchedMs += beat.watched_seconds * 1000;
      sentPosition = -1;
    },
  };
}
