import { BUDDY_COPY } from "@/lib/constants";

/** Initial in a circle plus the full name, so each row says who it is at a glance. */
export function Person({ name }: { name: string | null }) {
  const shown = name?.trim() || BUDDY_COPY.unknownName;
  return (
    <span className="flex min-w-0 items-center gap-2">
      <span aria-hidden className="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-medium">
        {shown.slice(0, 1).toUpperCase()}
      </span>
      <span className="min-w-0 truncate text-sm font-medium">{shown}</span>
    </span>
  );
}
