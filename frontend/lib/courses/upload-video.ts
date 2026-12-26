import { completeVideoUploadAction, startVideoUploadAction } from "@/lib/courses/video-actions";
import type { VideoUpload } from "@/lib/courses/video";

const FAR_SECONDS = 1e10;

function readVideoDuration(file: File): Promise<number> {
  return new Promise((resolve, reject) => {
    const el = document.createElement("video");
    const url = URL.createObjectURL(file);
    const finish = (seconds: number | null) => {
      URL.revokeObjectURL(url);
      if (seconds === null) reject(new Error("This browser cannot play the file. Export it as MP4 (H.264) or WebM."));
      else resolve(Math.max(1, Math.round(seconds)));
    };
    el.preload = "metadata";
    el.onerror = () => finish(null);
    el.onloadedmetadata = () => {
      if (Number.isFinite(el.duration)) {
        finish(el.duration);
        return;
      }
      el.ondurationchange = () => {
        if (Number.isFinite(el.duration)) finish(el.duration);
      };
      el.currentTime = FAR_SECONDS;
    };
    el.src = url;
  });
}

function postFile(url: string, fields: Record<string, string>, file: File, signal: AbortSignal, onProgress: (percent: number) => void): Promise<void> {
  return new Promise((resolve, reject) => {
    const body = new FormData();
    for (const [name, value] of Object.entries(fields)) body.append(name, value);
    body.append("file", file);
    const xhr = new XMLHttpRequest();
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) onProgress(Math.round((e.loaded / e.total) * 100));
    };
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) resolve();
      else if (xhr.status === 413) reject(new Error("The server does not accept a file this large. Compress the video and try again."));
      else reject(new Error(`Storage refused the file (${xhr.status}). Try again.`));
    };
    xhr.onerror = () => reject(new Error("The upload was interrupted. Check your connection and try again."));
    xhr.onabort = () => reject(new Error("Upload cancelled."));
    signal.addEventListener("abort", () => xhr.abort());
    xhr.open("POST", url);
    xhr.send(body);
  });
}

export async function uploadLessonVideo(moduleId: string, file: File, signal: AbortSignal, onProgress: (percent: number) => void): Promise<VideoUpload> {
  const duration = await readVideoDuration(file);
  const ticket = await startVideoUploadAction(moduleId, { mime_type: file.type, size_bytes: file.size, duration_seconds: duration });
  if (!ticket.data) throw new Error(ticket.error ?? "Could not start the upload.");
  await postFile(ticket.data.upload_url, ticket.data.upload_fields, file, signal, onProgress);
  const done = await completeVideoUploadAction(moduleId, ticket.data.upload_id);
  if (!done.data) throw new Error(done.error ?? "Could not check the uploaded video.");
  if (done.data.state !== "ready") throw new Error(done.data.error_message || "The video could not be used.");
  return done.data;
}
