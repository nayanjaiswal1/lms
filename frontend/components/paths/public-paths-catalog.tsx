import { Suspense } from "react";
import Link from "next/link";
import { Compass } from "lucide-react";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { PathCtaLink } from "@/components/paths/path-cta-link";
import { PathRowCard } from "@/components/paths/path-row-card";
import { PageHeader } from "@/components/shared/page-header";
import { listPublicListsAnon, listDiscoverPathsAnon } from "@/lib/server/paths-public";
import ROUTES from "@/lib/routes";

async function CatalogList() {
  const [lists, shared] = await Promise.all([listPublicListsAnon(), listDiscoverPathsAnon()]);
  const paths = [...lists, ...shared];

  if (paths.length === 0) {
    return (
      <div className="empty-state py-16">
        <Compass aria-hidden className="h-12 w-12 text-muted-foreground" />
        <p className="mt-3 text-sm text-muted-foreground">No public paths yet.</p>
      </div>
    );
  }

  return (
    <ol aria-label="Public paths" className="card-grid-2 gap-4">
      {paths.map((path) => (
        <PathRowCard key={path.id} path={path}>
          <PathCtaLink href={ROUTES.learningPath(path.slug)}>View path</PathCtaLink>
        </PathRowCard>
      ))}
    </ol>
  );
}

/** /paths for a signed-out visitor: the public paths, free to open. */
export function PublicPathsCatalog() {
  return (
    <main className="page-container">
      <PageHeader
        title="Paths"
        description={
          <p className="page-description">
            Problem lists and learning paths, free to view. Tick items off right here, or{" "}
            <Link className="underline" href={ROUTES.REGISTER}>
              sign up
            </Link>{" "}
            to keep your progress on your account.
          </p>
        }
      />
      <Suspense fallback={<div className="card-grid-2 gap-4">
          {Array.from({ length: 4 }, (_, i) => (
            <Skeleton key={i} className="h-40 rounded-lg" />
          ))}
        </div>}>
        <CatalogList />
      </Suspense>
    </main>
  );
}
