import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Pencil } from "lucide-react";

import { requireAccess } from "@/lib/server/features";
import { FEATURES } from "@/lib/features";
import { getCurrentUser } from "@/lib/server/auth";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getWikiSpace, getWikiPage, getWikiTemplates, resolvePageIdFromPath } from "@/lib/server/wiki";
import { WikiSidebarTree } from "@/components/wiki/wiki-sidebar-tree";
import { WikiSidebarDrawer } from "@/components/wiki/wiki-sidebar-drawer";
import { WikiEditor } from "@/components/wiki/wiki-editor";
import { WikiVersionHistory } from "@/components/wiki/wiki-version-history";
import { WikiCommentsPanel } from "@/components/wiki/wiki-comments-panel";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Breadcrumb, type BreadcrumbItem } from "@/components/shared/breadcrumb";
import { ReportContentButton } from "@/components/shared/report-content-button";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ spaceSlug: string; path: string[] }>;
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { path } = await params;
  return { title: path[path.length - 1]?.replace(/-[a-f0-9]{8}$/, "") ?? "Wiki" };
}

export default async function WikiPagePage({ params }: Props) {
  await requireAccess(FEATURES.WIKI);
  const { spaceSlug, path } = await params;

  const [space, templates, perms, currentUser] = await Promise.all([
    getWikiSpace(spaceSlug),
    getWikiTemplates(),
    getMyPermissions(),
    getCurrentUser(),
  ]);
  const canManage = perms.includes(PERMISSIONS.WIKI.MANAGE_SPACES);

  const pageId = resolvePageIdFromPath(space.tree, path);
  if (!pageId) notFound();

  const page = await getWikiPage(pageId);

  const breadcrumbItems: BreadcrumbItem[] = [
    { label: "Wiki", href: ROUTES.WIKI },
    { label: page.space_name, href: ROUTES.wikiSpace(spaceSlug) },
    ...page.breadcrumb.slice(0, -1).map((b, i) => ({
      label: b.title,
      href: ROUTES.wikiPage(spaceSlug, ...page.breadcrumb.slice(0, i + 1).map((a) => a.slug)),
    })),
  ];

  return (
    <main className="page-container">
      <Breadcrumb items={breadcrumbItems} />

      <div className="flex flex-col items-start gap-6 lg:flex-row">
        <div className="hidden shrink-0 lg:block lg:w-64">
          <WikiSidebarTree
            canManage={canManage}
            currentPath={path}
            spaceId={space.id}
            spaceSlug={spaceSlug}
            templates={templates}
            tree={space.tree}
          />
        </div>

        <article className="min-w-0 flex-1">
          <WikiSidebarDrawer
            canManage={canManage}
            currentPath={path}
            currentTitle={page.title}
            spaceId={space.id}
            spaceSlug={spaceSlug}
            templates={templates}
            tree={space.tree}
          />

          <div className="mb-4 flex flex-wrap items-center justify-end gap-2">
            <ReportContentButton contentId={page.id} contentType="wiki_page" />
            <WikiVersionHistory canRestore={canManage} pageId={page.id} />
            {canManage && (
              <Button asChild size="sm">
                <Link href={ROUTES.wikiEdit(spaceSlug, ...path)}>
                  <Pencil aria-hidden className="mr-2 h-4 w-4" />
                  Edit
                </Link>
              </Button>
            )}
          </div>

          <WikiEditor editable={false} initialContent={page.content} initialTitle={page.title} pageId={page.id} />

          <WikiCommentsPanel
            canModerate={perms.includes(PERMISSIONS.MODERATION.MANAGE)}
            currentUserId={currentUser?.id ?? ""}
            initialThreads={page.comments}
            pageId={page.id}
          />
        </article>
      </div>
    </main>
  );
}
