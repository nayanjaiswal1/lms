import Link from "next/link";

import { PathRowCard } from "@/components/paths/path-row-card";
import { PageHeader } from "@/components/shared/page-header";
import { Button } from "@/components/ui/button";
import ROUTES from "@/lib/routes";
import { DEMO_DISCOVER_PATHS, DEMO_PATHS } from "@/app/demo/tour/mock-data";

// The real /paths index (cards, CTA, Discover) fed mock paths; the cards link to the public path pages.
export function PathsDemo() {
  return (
    <>
      <PageHeader title="Paths" description="Track problem lists and AI-built learning roadmaps, with notes and spaced revision on every item." />
      <p className="mb-4 text-sm text-muted-foreground">{DEMO_PATHS.length} total</p>
      <ul className="card-grid-2">
        {DEMO_PATHS.map(({ solved, ...path }) => (
          <PathRowCard key={path.id} path={path} solvedCount={solved}>
            <Button asChild size="sm">
              <Link href={ROUTES.learningPath(path.slug)}>{solved > 0 ? "Continue" : "Start"}</Link>
            </Button>
          </PathRowCard>
        ))}
      </ul>

      <div className="mt-8">
        <h2 className="section-title mb-1 text-lg">Discover more paths</h2>
        <p className="mb-3 text-sm text-muted-foreground">Lists and roadmaps you haven&apos;t started yet.</p>
        <ul className="card-grid-2">
          {DEMO_DISCOVER_PATHS.map((path) => (
            <PathRowCard key={path.id} path={path}>
              <Button asChild size="sm" variant="outline">
                <Link href={ROUTES.learningPath(path.slug)}>View</Link>
              </Button>
            </PathRowCard>
          ))}
        </ul>
      </div>
    </>
  );
}
