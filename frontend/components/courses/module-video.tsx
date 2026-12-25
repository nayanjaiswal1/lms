"use client";

import { useRef } from "react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useLessonPlayer } from "@/hooks/use-lesson-player";
import { captionUrl } from "@/lib/courses/video";

interface ModuleVideoProps {
  moduleId: string;
  title: string;
  initialPositionSeconds?: number;
}

export function ModuleVideo({ moduleId, title, initialPositionSeconds = 0 }: ModuleVideoProps) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const { video, failed, reload, onError, onLoadedMetadata } = useLessonPlayer(videoRef, moduleId, initialPositionSeconds);

  if (failed) {
    return (
      <div className="empty-state flex-col gap-3 py-16" role="alert">
        <p className="text-sm text-muted-foreground">The video could not be loaded. Your place in it is saved.</p>
        <Button size="sm" variant="outline" onClick={reload}>Try again</Button>
      </div>
    );
  }
  if (!video) {
    return <output aria-label="Loading video" className="skeleton block aspect-video w-full rounded-lg" />;
  }
  return (
    // oxlint-disable-next-line jsx-a11y/media-has-caption -- the caption tracks come from the lesson, one per uploaded language
    <video
      controls
      playsInline
      aria-label={title}
      className="aspect-video w-full rounded-lg bg-muted"
      preload="metadata"
      ref={videoRef}
      src={video.url}
      onError={onError}
      onLoadedMetadata={onLoadedMetadata}
    >
      {video.captions.map((c) => (
        <track key={c.language} kind="subtitles" label={c.label} src={captionUrl(moduleId, c.language)} srcLang={c.language} />
      ))}
    </video>
  );
}
