"use client";

import { useCallback, useEffect, useRef, useState, type RefObject } from "react";
import { useRouter } from "next/navigation";
import { showRewardToasts } from "@/components/shared/reward-toast";
import { apiFetch } from "@/lib/client/api";
import {
  createWatchTracker,
  needsNewUrl,
  PLAYER_CHECK_MS,
  resumeFrom,
  WATCH_FLUSH_MS,
  type LessonVideo,
  type WatchState,
} from "@/lib/courses/video";

interface Playback {
  position: number;
  rate: number;
  playing: boolean;
}

export interface LessonPlayer {
  video: LessonVideo | null;
  failed: boolean;
  reload: () => void;
  onError: () => void;
  onLoadedMetadata: () => void;
}

export function useLessonPlayer(videoRef: RefObject<HTMLVideoElement | null>, moduleId: string, savedPosition: number): LessonPlayer {
  const router = useRouter();
  const [video, setVideo] = useState<LessonVideo | null>(null);
  const [failed, setFailed] = useState(false);
  const loading = useRef(false);
  const lastLoad = useRef(0);
  const resume = useRef<Playback | null>(null);
  const current = useRef<LessonVideo | null>(null);

  const load = useCallback(async () => {
    if (loading.current) return;
    loading.current = true;
    const next = await apiFetch<LessonVideo>(`/modules/${moduleId}/video`);
    loading.current = false;
    lastLoad.current = Date.now();
    if (!next) {
      if (!current.current || Date.parse(current.current.expires_at) <= Date.now()) setFailed(true);
      return;
    }
    const el = videoRef.current;
    if (el && current.current) {
      resume.current = { position: el.currentTime, rate: el.playbackRate, playing: !el.paused && !el.ended };
    }
    current.current = next;
    setFailed(false);
    setVideo(next);
  }, [moduleId, videoRef]);

  useEffect(() => {
    const first = setTimeout(() => void load(), 0);
    return () => clearTimeout(first);
  }, [load]);

  useEffect(() => {
    const el = videoRef.current;
    if (!video || !el) return;
    const tracker = createWatchTracker(savedPosition);
    let completed = false;

    const tick = () => tracker.tick(performance.now(), el.currentTime, !el.paused && !el.ended);
    const flush = async (keepalive: boolean) => {
      const beat = tracker.take();
      if (!beat) return;
      const state = await apiFetch<WatchState>(`/modules/${moduleId}/watch`, { method: "POST", body: JSON.stringify(beat), keepalive });
      if (!state) {
        tracker.giveBack(beat);
        return;
      }
      if (state.rewards) showRewardToasts(state.rewards);
      if (state.completed && !completed && state.rewards !== undefined) router.refresh();
      completed = state.completed;
    };
    const stop = () => {
      tick();
      void flush(false);
    };
    const onPlay = () => {
      tick();
      if (current.current && needsNewUrl(current.current.expires_at, Date.now())) void load();
    };
    const onVisibility = () => {
      if (!document.hidden) return;
      tick();
      void flush(true);
    };
    const check = setInterval(() => {
      if (el.paused || !current.current) return;
      if (needsNewUrl(current.current.expires_at, Date.now())) void load();
    }, PLAYER_CHECK_MS);
    const beatTimer = setInterval(() => void flush(false), WATCH_FLUSH_MS);

    el.addEventListener("timeupdate", tick);
    el.addEventListener("play", onPlay);
    el.addEventListener("pause", stop);
    el.addEventListener("ended", stop);
    document.addEventListener("visibilitychange", onVisibility);
    return () => {
      clearInterval(check);
      clearInterval(beatTimer);
      el.removeEventListener("timeupdate", tick);
      el.removeEventListener("play", onPlay);
      el.removeEventListener("pause", stop);
      el.removeEventListener("ended", stop);
      document.removeEventListener("visibilitychange", onVisibility);
      void flush(true);
    };
  }, [video, videoRef, moduleId, savedPosition, load, router]);

  const onLoadedMetadata = useCallback(() => {
    const el = videoRef.current;
    if (!el) return;
    const back = resume.current;
    resume.current = null;
    if (!back) {
      el.currentTime = resumeFrom(savedPosition, el.duration);
      return;
    }
    el.currentTime = back.position;
    el.playbackRate = back.rate;
    if (back.playing) void el.play().catch(() => undefined);
  }, [videoRef, savedPosition]);

  const onError = useCallback(() => {
    if (Date.now() - lastLoad.current < WATCH_FLUSH_MS) {
      setFailed(true);
      return;
    }
    void load();
  }, [load]);

  return { video, failed, reload: () => void load(), onError, onLoadedMetadata };
}
