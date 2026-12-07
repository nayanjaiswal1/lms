import Link from "next/link";
import { Segmented } from "@nayanjaiswal1/kit/ui/segmented";
import { PointList } from "@/app/(app)/learning/knowledge/point-list";
import { ReviewCap } from "@/app/(app)/learning/knowledge/review-cap";
import { TimelineStrip } from "@/components/learning/timeline/timeline-strip";
import { fetchMyProfile } from "@/lib/profile/server";
import ROUTES from "@/lib/routes";
import { getKnowledgePoints, POINTS_PAGE_SIZE } from "@/lib/server/knowledge";

const DEFAULT_REVIEW_CAP = 20;
const STATUSES = [
  { value: "", label: "All" },
  { value: "gap", label: "Gaps" },
  { value: "stuck", label: "Stuck" },
  { value: "learning", label: "Learning" },
  { value: "mastered", label: "Mastered" },
  { value: "known", label: "Known" },
  { value: "suppressed", label: "Hidden" },
] as const;

const href = (status: string, offset = 0) => {
  const p = new URLSearchParams();
  if (status) p.set("status", status);
  if (offset) p.set("offset", String(offset));
  const s = p.toString();
  return s ? `${ROUTES.LEARNING_SUBJECTS}?${s}` : ROUTES.LEARNING_SUBJECTS;
};

export default async function NotebookPage({ searchParams }: { searchParams: Promise<{ status?: string; offset?: string }> }) {
  const q = await searchParams;
  const status = STATUSES.some((s) => s.value === q.status) ? (q.status ?? "") : "";
  const parsed = Number.parseInt(q.offset ?? "0", 10);
  const offset = Number.isFinite(parsed) && parsed > 0 ? parsed : 0;
  const [{ points, hasMore }, profile] = await Promise.all([getKnowledgePoints({ status, offset }), fetchMyProfile()]);
  const cap = (profile as { learning?: { daily_review_cap?: number } } | null)?.learning?.daily_review_cap || DEFAULT_REVIEW_CAP;

  return (
    <div className="flex flex-col gap-4">
      <TimelineStrip />
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="overflow-x-auto">
          <Segmented ariaLabel="Show points" options={STATUSES.map((s) => ({ ...s, href: href(s.value) }))} showLabels value={status} />
        </div>
        <Link className="text-sm text-primary hover:underline" href={ROUTES.HIGHLIGHTS}>Saved highlights</Link>
      </div>
      <PointList key={`${status}|${offset}`} points={points} />
      <nav aria-label="Pages" className="flex items-center justify-between text-sm">
        {offset > 0 ? <Link className="text-primary hover:underline" href={href(status, Math.max(0, offset - POINTS_PAGE_SIZE))}>Previous</Link> : <span />}
        {hasMore && <Link className="text-primary hover:underline" href={href(status, offset + POINTS_PAGE_SIZE)}>Next</Link>}
      </nav>
      <ReviewCap saved={cap} />
    </div>
  );
}
