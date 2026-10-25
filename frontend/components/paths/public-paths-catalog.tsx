import { Suspense } from "react";
import Link from "next/link";
import { Compass } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { PathRowCard } from "@/components/paths/path-row-card";
import { PageHeader } from "@/components/shared/page-header";
import { listPublicListsAnon, listPublicRoadmapsAnon } from "@/lib/server/paths-public";
import ROUTES from "@/lib/routes";

async function CatalogList() {
  const [lists, roadmaps] = await Promise.all([listPublicListsAnon(), listPublicRoadmapsAnon()]);
  const paths = [...lists, ...roadmaps];

  if (paths.length === 0) {
    return (
      <div className="empty-state py-16">
        <Compass aria-hidden className="h-12 w-12 text-muted-foreground" />
        <p className="mt-3 text-sm text-muted-foreground">No public paths yet.</p>
      </div>
    );
  }

  return (
    <ol aria-label="Public paths" className="card-grid-2">
      {paths.map((path) => (
        <PathRowCard key={path.id} path={path}>
          <Button asChild size="sm" variant="secondary">
            <Link href={ROUTES.learningPath(path.slug)}>{path.kind === "list" ? "View list" : "View roadmap"}</Link>
          </Button>
        </PathRowCard>
      ))}
    </ol>
  );
}

/** /paths for a signed-out visitor: the public lists and roadmaps, free to open. */
export function PublicPathsCatalog() {
  return (
    <main className="page-container">
      <PageHeader
        title="Paths"
        description={
          <p className="page-description">
            Problem lists and learning roadmaps, free to view. Tick items off right here, or{" "}
            <Link className="underline" href={ROUTES.REGISTER}>
              sign up
            </Link>{" "}
            to keep your progress on your account.
          </p>
        }
      />
      <Suspense fallback={<div className="card-grid-2">
          {Array.from({ length: 4 }, (_, i) => (
            <Skeleton key={i} className="h-40 rounded-lg" />
          ))}
        </div>}>
        <CatalogList />
      </Suspense>
    </main>
  );
}
