import Link from "next/link";
import { ACCESS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";
import { Segmented } from "@/components/shared/segmented";
import { fetchMyProfile } from "@/lib/profile/server";
import { requireOrgFeature } from "@/lib/server/features";
import { getKnowledgeClusters, getKnowledgePoints, POINTS_PAGE_SIZE, type KnowledgeCluster } from "@/lib/server/knowledge";
import { requireAnyPermission } from "@/lib/server/permissions";
import { PointList } from "./point-list";
import { ReviewCap } from "./review-cap";

const DEFAULT_REVIEW_CAP = 20; // knowledge.DefaultPrefs
const STATUSES = [
  { value: "", label: "All" },
  { value: "gap", label: "Gaps" },
  { value: "stuck", label: "Stuck" },
  { value: "learning", label: "Learning" },
  { value: "mastered", label: "Mastered" },
  { value: "known", label: "Known" },
  { value: "suppressed", label: "Hidden" },
] as const;

type Params = Promise<{ cluster?: string; status?: string; offset?: string }>;

const href = (q: { cluster?: string; status?: string; offset?: number }) => {
  const p = new URLSearchParams();
  if (q.cluster) p.set("cluster", q.cluster);
  if (q.status) p.set("status", q.status);
  if (q.offset) p.set("offset", String(q.offset));
  const s = p.toString();
  return s ? `${ROUTES.LEARNING_KNOWLEDGE}?${s}` : ROUTES.LEARNING_KNOWLEDGE;
};

function ClusterCard({ c, active, status }: { c: KnowledgeCluster; active: boolean; status: string }) {
  const pct = c.n_pts ? Math.round((c.mastered / c.n_pts) * 100) : 0;
  return (
    <li>
      <Link
        aria-current={active ? "true" : undefined}
        className={`card-base block p-3 hover:border-primary ${active ? "border-primary" : ""}`}
        href={href({ cluster: active ? "" : c.k, status })}
      >
        <p className="truncate font-medium">{c.k}</p>
        <div aria-hidden className="my-2 h-1.5 overflow-hidden rounded-full bg-muted">
          <div className="h-full bg-primary" style={{ width: `${pct}%` }} />
        </div>
        <p className="text-xs text-muted-foreground">{c.mastered} of {c.n_pts} mastered{c.gaps > 0 ? ` · ${c.gaps} to work on` : ""}</p>
      </Link>
    </li>
  );
}

/** What the learner knows: mastery per topic, then the points behind it with per-point edits. */
export default async function KnowledgePage({ searchParams }: { searchParams: Params }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  await requireOrgFeature(FEATURES.KNOWLEDGE_MEMORY);
  const q = await searchParams;
  const status = STATUSES.some((s) => s.value === q.status) ? (q.status ?? "") : "";
  const cluster = q.cluster ?? "";
  const parsed = Number.parseInt(q.offset ?? "0", 10);
  const offset = Number.isFinite(parsed) && parsed > 0 ? parsed : 0;
  const [clusters, { points, hasMore }, profile] = await Promise.all([
    getKnowledgeClusters(),
    getKnowledgePoints({ cluster, status, offset }),
    fetchMyProfile(),
  ]);
  const cap = (profile as { learning?: { daily_review_cap?: number } } | null)?.learning?.daily_review_cap || DEFAULT_REVIEW_CAP;

  return (
    <div className="flex flex-col gap-4">
      {clusters.length > 0 && (
        <ul className="grid gap-2 sm:grid-cols-2">
          {clusters.map((c) => <ClusterCard active={c.k === cluster} c={c} key={c.k} status={status} />)}
        </ul>
      )}
      <div className="overflow-x-auto">
        <Segmented
          ariaLabel="Show points"
          options={STATUSES.map((s) => ({ ...s, href: href({ cluster, status: s.value }) }))}
          showLabels
          value={status}
        />
      </div>
      <PointList key={`${cluster}|${status}|${offset}`} points={points} />
      <nav aria-label="Pages" className="flex items-center justify-between text-sm">
        {offset > 0 ? <Link className="text-primary hover:underline" href={href({ cluster, status, offset: Math.max(0, offset - POINTS_PAGE_SIZE) })}>Previous</Link> : <span />}
        {hasMore && <Link className="text-primary hover:underline" href={href({ cluster, status, offset: offset + POINTS_PAGE_SIZE })}>Next</Link>}
      </nav>
      <ReviewCap saved={cap} />
    </div>
  );
}
