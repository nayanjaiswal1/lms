import Link from "next/link";
import { CircleCheck } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import ROUTES from "@/lib/routes";
import { getWeakSpots, WEAK_SPOT_PAGE_SIZE, type WeakSpot, type WeakSpotView } from "@/lib/server/mistakes";
import { cn } from "@/lib/utils";

const STATUS_BADGE: Record<string, { label: string; className: string }> = {
  new: { label: "New", className: "badge-muted" },
  recurring: { label: "Keeps happening", className: "badge-warning" },
  improving: { label: "Improving", className: "badge-success" },
  resolved: { label: "Mastered", className: "badge-success" },
};

const EMPTY_COPY: Record<WeakSpotView, string> = {
  open: "No weak spots yet. Mistakes you log, in a path or in a chat with Claude, are grouped here.",
  improving: "Nothing is improving yet. Spots show up here once they stop repeating as often.",
  resolved: "No mastered spots yet. A spot is mastered once its revision card is retained for 3 weeks.",
};

const formatDay = (iso: string) => new Date(iso).toLocaleDateString(undefined, { month: "short", day: "numeric" });

function pageHref(basePath: string, offset: number) {
  return offset > 0 ? `${basePath}${basePath.includes("?") ? "&" : "?"}offset=${offset}` : basePath;
}

function SpotCard({ spot }: { spot: WeakSpot }) {
  const badge = STATUS_BADGE[spot.status] ?? STATUS_BADGE.new;
  return (
    <li className="card-base flex flex-col gap-3 p-4">
      <div className="flex flex-wrap items-center gap-2">
        <h2 className="subsection-title min-w-0 flex-1 break-words">{spot.topic || spot.category}</h2>
        <Badge className={cn("border", badge.className)} variant="outline">{badge.label}</Badge>
      </div>
      <p className="text-xs text-muted-foreground">
        {spot.topic && !spot.topic.startsWith(spot.category) && <>{spot.category} · </>}
        {spot.total} {spot.total === 1 ? "time" : "times"} · last {formatDay(spot.last_seen)}
        {spot.subjects.length > 0 && ` · ${spot.subjects.join(", ")}`}
      </p>
      <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1.5 text-sm leading-relaxed">
        <dt className="text-xs font-medium uppercase text-muted-foreground">Wrong</dt>
        <dd className="min-w-0 break-words line-through decoration-muted-foreground/60">{spot.original_text}</dd>
        <dt className="text-xs font-medium uppercase text-muted-foreground">Right</dt>
        <dd className="min-w-0 break-words">{spot.corrected_text}</dd>
      </dl>
    </li>
  );
}

export async function WeakSpotList({ view, basePath, offset }: { view: WeakSpotView; basePath: string; offset: number }) {
  const { spots, has_more } = await getWeakSpots({ view, offset });
  if (spots.length === 0 && offset === 0) {
    return (
      <div className="empty-state">
        <CircleCheck aria-hidden className="empty-state-icon" />
        <p className="font-medium">{EMPTY_COPY[view]}</p>
      </div>
    );
  }
  return (
    <div className="flex flex-col gap-4">
      <ul className="flex flex-col gap-3">
        {spots.map((s) => <SpotCard key={s.key} spot={s} />)}
      </ul>
      <nav aria-label="Pages" className="flex items-center justify-between text-sm">
        {offset > 0 ? <Link className="text-primary hover:underline" href={pageHref(basePath, Math.max(0, offset - WEAK_SPOT_PAGE_SIZE))}>Previous</Link> : <span />}
        {has_more && <Link className="text-primary hover:underline" href={pageHref(basePath, offset + WEAK_SPOT_PAGE_SIZE)}>Next</Link>}
      </nav>
      <p className="text-center text-xs text-muted-foreground">
        Practise these in <Link className="text-primary hover:underline" href={ROUTES.REVIEW}>Revision</Link>.
      </p>
    </div>
  );
}
