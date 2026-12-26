"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { CaptionManager } from "@/components/courses/caption-manager";
import { useLessonVideoManager } from "@/hooks/use-lesson-video-manager";
import { captionUrl, VIDEO_ACCEPT } from "@/lib/courses/video";

interface LessonVideoManagerProps {
  moduleId: string;
  moduleTitle: string;
  hasVideo: boolean;
}

export function LessonVideoManager({ moduleId, moduleTitle, hasVideo }: LessonVideoManagerProps) {
  const m = useLessonVideoManager(moduleId);
  const uploading = m.progress !== null;
  const unfinished = m.data?.upload;

  return (
    <>
      <Badge className="shrink-0" variant={hasVideo ? "secondary" : "outline"}>{hasVideo ? "Video ready" : "No video"}</Badge>
      <Button aria-expanded={m.open} size="sm" variant="outline" onClick={m.toggle}>
        {hasVideo ? "Manage video" : "Add video"}
      </Button>
      {m.open && (
        <section aria-label={`Video for ${moduleTitle}`} className="flex w-full min-w-0 flex-col gap-4 rounded-lg border border-border p-4">
          {m.error && <p className="text-sm text-destructive" role="alert">{m.error}</p>}
          {!m.data && m.pending && <output aria-label="Loading video" className="skeleton block h-24 w-full rounded-lg" />}
          {!m.data && !m.pending && (
            <Button className="self-start" size="sm" variant="outline" onClick={m.reload}>Try again</Button>
          )}
          {m.data && (
            <>
              {!uploading && unfinished?.state === "failed" && (
                <output className="block text-sm text-destructive">Last upload failed: {unfinished.error_message}</output>
              )}
              {!uploading && unfinished?.state === "uploading" && (
                <div className="flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
                  <p>An upload was started but not checked yet.</p>
                  <Button disabled={m.pending} size="sm" variant="outline" onClick={() => m.recheck(unfinished.id)}>Check again</Button>
                </div>
              )}
              {m.data.current && (
                // oxlint-disable-next-line jsx-a11y/media-has-caption -- the caption tracks come from the lesson, one per uploaded language
                <video controls playsInline aria-label={moduleTitle} className="aspect-video w-full max-w-xl rounded-lg bg-muted" preload="metadata" src={m.data.current.url}>
                  {m.data.current.captions.map((c) => (
                    <track key={c.language} kind="subtitles" label={c.label} src={captionUrl(moduleId, c.language)} srcLang={c.language} />
                  ))}
                </video>
              )}
              {uploading ? (
                <div className="flex flex-col gap-2">
                  <progress aria-label="Upload progress" className="w-full" max={100} value={m.progress ?? 0} />
                  <div className="flex flex-wrap items-center justify-between gap-2 text-sm text-muted-foreground">
                    <output>{m.progress === 100 ? "Checking the video..." : `Uploading ${m.progress}%. Keep this page open.`}</output>
                    {m.progress !== 100 && <Button size="sm" variant="outline" onClick={m.cancel}>Cancel</Button>}
                  </div>
                </div>
              ) : (
                <div className="flex flex-col gap-1">
                  <Input
                    accept={VIDEO_ACCEPT}
                    aria-label={hasVideo ? "Replace video" : "Upload video"}
                    disabled={m.pending}
                    type="file"
                    onChange={(e) => {
                      const file = e.target.files?.[0];
                      e.target.value = "";
                      if (file) void m.upload(file);
                    }}
                  />
                  <p className="text-xs text-muted-foreground">
                    MP4 (H.264) or WebM, up to {Math.floor(m.data.max_upload_bytes / 1024 / 1024)} MB. It plays exactly as uploaded: no conversion and no watermark.
                    {m.data.current && " A new file replaces the current video and its captions."}
                  </p>
                </div>
              )}
              {m.data.captions_usable && !uploading && (
                <CaptionManager captions={m.data.current?.captions ?? []} moduleId={moduleId} onChanged={m.reload} />
              )}
            </>
          )}
        </section>
      )}
    </>
  );
}
