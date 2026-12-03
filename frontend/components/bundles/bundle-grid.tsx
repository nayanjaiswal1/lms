import Link from "next/link";
import { Library } from "lucide-react";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { Badge } from "@/components/ui/badge";
import { getBundles, getManagedBundles } from "@/lib/server/bundles";
import ROUTES from "@/lib/routes";
import { LastOpenedItem } from "@/components/shared/last-opened-item";
import { LAST_OPENED_SCOPE } from "@/lib/paths/last-opened-scope";

interface BundleGridProps {
  canManage: boolean;
}

// Bundles strip on /courses. Instructors see drafts too so they can find
// what they're still building; renders nothing when there are no bundles.
export function BundleGridSkeleton() {
  return (
    <div className="mb-8">
      <Skeleton className="mb-4 h-6 w-24" />
      <div className="card-grid">
        {Array.from({ length: 3 }).map((_, i) => (
          <Skeleton className="h-28 rounded-lg" key={i} />
        ))}
      </div>
    </div>
  );
}

export async function BundleGrid({ canManage }: BundleGridProps) {
  const bundles = await (canManage ? getManagedBundles() : getBundles()).catch(() => []);
  if (bundles.length === 0) return null;

  return (
    <section aria-labelledby="bundles-heading" className="mb-8">
      <h2 className="section-title mb-4" id="bundles-heading">Bundles</h2>
      <div className="card-grid">
        {bundles.map((bundle) => (
          <LastOpenedItem as="article" className="card-interactive relative flex flex-col gap-2 p-6" id={bundle.id} key={bundle.id} scope={LAST_OPENED_SCOPE.BUNDLES}>
            <div className="flex items-center gap-2 text-xs text-muted-foreground">
              <Library aria-hidden className="h-4 w-4 text-primary" />
              <span>
                {bundle.course_count} course{bundle.course_count === 1 ? "" : "s"}
              </span>
              {bundle.status === "draft" && <Badge variant="outline">Draft</Badge>}
            </div>
            <Link
              className="line-clamp-2 font-semibold leading-snug after:absolute after:inset-0 after:content-['']"
              href={ROUTES.bundle(bundle.slug)}
            >
              {bundle.title}
            </Link>
            {bundle.description && (
              <p className="line-clamp-2 text-sm text-muted-foreground">{bundle.description}</p>
            )}
          </LastOpenedItem>
        ))}
      </div>
    </section>
  );
}
