"use client";

import { useRef, useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { uploadLessonVideo } from "@/lib/courses/upload-video";
import { VIDEO_MIME_TYPES, type ManagedVideo } from "@/lib/courses/video";
import { completeVideoUploadAction, getManagedVideoAction } from "@/lib/courses/video-actions";

interface ManagerState {
  open: boolean;
  data: ManagedVideo | null;
  error: string | null;
  progress: number | null;
}

const CLOSED: ManagerState = { open: false, data: null, error: null, progress: null };

export function useLessonVideoManager(moduleId: string) {
  const router = useRouter();
  const [state, setState] = useState<ManagerState>(CLOSED);
  const [pending, startTransition] = useTransition();
  const abort = useRef<AbortController | null>(null);

  async function reload(error: string | null = null) {
    const res = await getManagedVideoAction(moduleId);
    setState((s) => ({ ...s, progress: null, data: res.data ?? s.data, error: error ?? (res.data ? null : (res.error ?? "Could not load the video.")) }));
  }

  function toggle() {
    const open = !state.open;
    setState((s) => ({ ...s, open, error: null }));
    if (open) startTransition(() => reload());
  }

  async function upload(file: File) {
    if (!VIDEO_MIME_TYPES.includes(file.type)) {
      setState((s) => ({ ...s, error: "Pick an MP4 or WebM file." }));
      return;
    }
    const limit = state.data?.max_upload_bytes;
    if (limit && file.size > limit) {
      setState((s) => ({ ...s, error: `The video must be smaller than ${Math.floor(limit / 1024 / 1024)} MB.` }));
      return;
    }
    const controller = new AbortController();
    abort.current = controller;
    setState((s) => ({ ...s, error: null, progress: 0 }));
    try {
      await uploadLessonVideo(moduleId, file, controller.signal, (progress) => setState((s) => ({ ...s, progress })));
      toast.success("Video is ready.");
      await reload();
      router.refresh();
    } catch (err) {
      await reload(err instanceof Error ? err.message : "The upload failed.");
    }
  }

  function recheck(uploadId: string) {
    startTransition(async () => {
      const res = await completeVideoUploadAction(moduleId, uploadId);
      await reload(res.data ? null : (res.error ?? "Could not check the video."));
      router.refresh();
    });
  }

  return {
    ...state,
    pending,
    toggle,
    upload,
    recheck,
    reload: () => startTransition(() => reload()),
    cancel: () => abort.current?.abort(),
  };
}
