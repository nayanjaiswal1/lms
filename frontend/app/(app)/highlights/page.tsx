import { requireAnyPermission } from "@/lib/server/permissions"
import { ACCESS } from "@/lib/auth/permission-codes"
import Link from "next/link"
import { BookmarkCheck } from "lucide-react"
import { HighlightList } from "./highlight-list"
import { getSavedHighlights } from "@/lib/server/highlights"
import { getCurrentUser } from "@/lib/server/auth"
import ROUTES from "@/lib/routes"
import { isPlatformStaff } from "@/lib/platform"
import { cn } from "@/lib/utils"
import { PageHeader } from "@/components/shared/page-header";

export const metadata = { title: "Saved Highlights" }

export default async function SavedHighlightsPage() {
  await requireAnyPermission(ACCESS.PRACTICE)
  const [firstPage, user] = await Promise.all([
    getSavedHighlights(),
    getCurrentUser(),
  ])
  const isStaff = isPlatformStaff(user)

  return (
    <main className="page-container-sm">
      <PageHeader icon={<BookmarkCheck aria-hidden className="size-6 text-primary" />} title="Saved Highlights">
        <span className="text-sm text-muted-foreground">
          {firstPage.items.length}
          {firstPage.next_cursor ? "+" : ""} saved
        </span>
      </PageHeader>

      {isStaff && (
        <div aria-label="Highlights view" className="flex gap-1 border-b border-border mb-6" role="tablist">
          <span
            aria-selected="true"
            className="px-3 py-2 text-sm font-medium border-b-2 border-primary text-foreground"
            role="tab"
          >
            My Saved
          </span>
          <Link
            aria-selected="false"
            className={cn(
              "px-3 py-2 text-sm font-medium border-b-2 -mb-px transition-colors",
              "border-transparent text-muted-foreground hover:text-foreground",
            )}
            href={ROUTES.PLATFORM_HIGHLIGHTS}
            role="tab"
          >
            Confusing Content (Platform)
          </Link>
        </div>
      )}

      {firstPage.items.length === 0 ? (
        <div className="empty-state py-16">
          <BookmarkCheck aria-hidden className="size-10 text-muted-foreground mb-4" />
          <p className="text-muted-foreground text-center">
            No saved highlights yet.
            <br />
            Select any text while studying and click &ldquo;Save for revision&rdquo;.
          </p>
        </div>
      ) : (
        <HighlightList page={firstPage} />
      )}
    </main>
  )
}
