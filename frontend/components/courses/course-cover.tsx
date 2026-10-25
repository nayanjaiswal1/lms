import { cn } from "@/lib/utils";

interface CourseCoverProps {
  title: string;
  url: string | null;
  className?: string;
}

/** The course's thumbnail; nothing when the course has none. */
export function CourseCover({ title, url, className }: CourseCoverProps) {
  if (!url) return null;
  return (
    <div className={cn("relative aspect-video w-full shrink-0 overflow-hidden rounded-xl border border-border bg-muted", className)}>
      {/* eslint-disable-next-line @next/next/no-img-element -- dynamic remote cover, no known dimensions */}
      <img alt={title} className="h-full w-full object-cover" src={url} />
    </div>
  );
}
