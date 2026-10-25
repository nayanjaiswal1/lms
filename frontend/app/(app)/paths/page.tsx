import type { Metadata } from "next";
import Link from "next/link";
import { ListChecks, Map as MapIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";

import ROUTES from "@/lib/routes";
import { ACCESS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";
import { getPublicPaths, getUserPaths } from "@/lib/server/paths";
import { DiscoverPathRow } from "@/components/paths/discover-path-row";
import { PathCardMenu } from "@/components/paths/path-card-menu";
import { PathsToolbar } from "@/components/paths/paths-toolbar";
import { PathsKindToggle, type KindFilter } from "@/components/paths/paths-kind-toggle";
import { ProgressRing } from "@/components/shared/progress-ring";
import { PageHeader } from "@/components/shared/page-header";

export const metadata: Metadata = { title: "Paths" };

const KINDS: readonly KindFilter[] = ["all", "list", "roadmap"];

// Decorative rotation so cards read as distinct at a glance — cycles by
// position, not tied to any business meaning (unlike primary/ai/success).
const CARD_ACCENTS = [
  { icon: "bg-path-accent-1/10 text-path-accent-1", ring: "stroke-path-accent-1" },
  { icon: "bg-path-accent-2/10 text-path-accent-2", ring: "stroke-path-accent-2" },
  { icon: "bg-path-accent-3/10 text-path-accent-3", ring: "stroke-path-accent-3" },
  { icon: "bg-path-accent-4/10 text-path-accent-4", ring: "stroke-path-accent-4" },
];

export default async function PathsPage({ searchParams }: { searchParams: Promise<{ kind?: string }> }) {
  const { kind: kindParam } = await searchParams;
  const kind: KindFilter = KINDS.find((k) => k === kindParam) ?? "all";
  const [perms, userPaths, publicPaths] = await Promise.all([
    getMyPermissions(),
    getUserPaths(kind === "all" ? undefined : kind),
    kind === "roadmap" ? [] : getPublicPaths(),
  ]);
  const trackedIds = new Set(userPaths.map((s) => s.id));
  const discoverPaths = publicPaths.filter((s) => !trackedIds.has(s.id));

  return (
    <main className="page-container">
      <PageHeader title="Paths" description="Track problem lists and AI-built learning roadmaps, with notes and spaced revision on every item.">
        <PathsToolbar canGenerate={ACCESS.PRACTICE.some((c) => perms.includes(c))} />
      </PageHeader>
      <PathsKindToggle basePath={ROUTES.PATHS} kind={kind} />

      {userPaths.length === 0 ? (
        <div className="empty-state">
          <ListChecks aria-hidden className="empty-state-icon" />
          <p className="text-muted-foreground font-medium">
            {kind === "roadmap" ? "You have no roadmaps yet." : "You\u2019re not tracking any path yet."}
          </p>
          <p className="text-sm text-muted-foreground">
            {kind === "roadmap"
              ? "State a goal and AI will build a personalized phase-by-phase learning path."
              : "Start with a built-in path like Striver\u2019s A2Z or NeetCode 150, or create your own."}
          </p>
        </div>
      ) : (
        <>
          <div className="flex-between mb-3">
            <h2 className="section-title text-lg">{kind === "roadmap" ? "My Roadmaps" : kind === "list" ? "My Paths" : "Mine"}</h2>
            <span className="text-sm text-muted-foreground">{userPaths.length} total</span>
          </div>
          <ul className="card-grid">
            {userPaths.map((path, i) => {
              const accent = CARD_ACCENTS[i % CARD_ACCENTS.length];
              const isRoadmap = path.kind === "roadmap";
              const KindIcon = isRoadmap ? MapIcon : ListChecks;
              const pct = path.item_count === 0 ? 0 : Math.round((path.solved_count / path.item_count) * 100);
              return (
                <li className="card-interactive relative flex flex-col gap-4" key={path.id}>
                  <Link className="after:absolute after:inset-0 after:content-['']" href={ROUTES.learningPath(path.slug)}>
                    <div className="flex flex-col gap-1 pr-8">
                      <div className="flex items-center gap-3">
                        <div className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-md ${accent.icon}`}>
                          <KindIcon aria-hidden className="h-5 w-5" />
                        </div>
                        <div className="flex min-w-0 flex-1 items-center gap-2">
                          <span className="truncate text-base font-semibold text-foreground">{path.name}</span>
                          {isRoadmap && path.status && path.status !== "active" && (
                            <Badge className="shrink-0" variant="outline">{path.status}</Badge>
                          )}
                          {isRoadmap && path.is_behind && path.status === "active" && (
                            <Badge className="shrink-0" variant="outline">behind plan</Badge>
                          )}
                          {path.category && (
                            <span className="badge-muted shrink-0 rounded-sm border px-2 py-0.5 text-xs font-medium">
                              {path.category}
                            </span>
                          )}
                        </div>
                      </div>
                      {path.description && (
                        <p className="line-clamp-2 pl-12 text-sm leading-snug text-muted-foreground">{path.description}</p>
                      )}
                    </div>
                  </Link>

                  <div className="mt-auto flex items-center justify-end gap-2">
                    <ProgressRing className={accent.ring} pct={pct} size={18} />
                    <span className="shrink-0 text-xs text-muted-foreground">
                      {path.item_count} {isRoadmap ? "module" : "question"}{path.item_count === 1 ? "" : "s"}
                    </span>
                  </div>

                  {/* a roadmap is managed from its own page (archive, share, regenerate, delete) */}
                  {!isRoadmap && (
                    <div className="absolute right-3 top-3 z-dropdown">
                      <PathCardMenu path={path} />
                    </div>
                  )}
                </li>
              );
            })}
          </ul>
        </>
      )}

      {kind !== "roadmap" && discoverPaths.length > 0 && (
        <div className="mt-8">
          <h2 className="section-title mb-1 text-lg">Discover more paths</h2>
          <p className="mb-3 text-sm text-muted-foreground">Built-in lists you haven&apos;t started tracking yet.</p>
          <ul className="card-grid">
            {discoverPaths.map((path) => (
              <DiscoverPathRow key={path.id} path={path} />
            ))}
          </ul>
        </div>
      )}
    </main>
  );
}
