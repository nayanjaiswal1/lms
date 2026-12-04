"use client"

import Link from "next/link"
import { BookmarkCheck, ExternalLink, FileX, Sparkles } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { InfiniteSentinel } from "@/components/shared/infinite-sentinel"
import type { Page } from "@/lib/pagination"
import type { Highlight } from "@/lib/server/highlights"
import { useInfinitePage } from "@/lib/use-infinite-page"
import { loadMoreHighlightsAction } from "./actions"

const SOURCE_LABEL: Record<string, string> = {
  wiki_page: "Wiki",
  lesson: "Lesson",
  problem: "Problem",
}

// Renders the context_snippet with the selected_text visually marked inside it.
// Falls back to just the selected text when no snippet was captured.
function ContextBlock({ highlight }: { highlight: Highlight }) {
  const snippet = highlight.context_snippet
  const selected = highlight.selected_text

  if (!snippet) {
    return (
      <blockquote className="text-sm font-medium leading-relaxed text-foreground">
        &ldquo;{selected}&rdquo;
      </blockquote>
    )
  }

  // Find the selected text within the snippet (case-insensitive).
  const lower = snippet.toLowerCase()
  const selLower = selected.toLowerCase()
  const idx = lower.indexOf(selLower)

  if (idx === -1) {
    // Selected text not found in snippet — show both separately.
    return (
      <div className="flex flex-col gap-2">
        <p className="text-xs text-muted-foreground leading-relaxed">{snippet}</p>
        <blockquote className="text-sm font-medium leading-relaxed text-foreground border-l-2 border-primary pl-3">
          &ldquo;{selected}&rdquo;
        </blockquote>
      </div>
    )
  }

  const before = snippet.slice(0, idx)
  const match = snippet.slice(idx, idx + selected.length)
  const after = snippet.slice(idx + selected.length)

  return (
    <p className="text-sm leading-relaxed text-foreground">
      <span className="text-muted-foreground">{before}</span>
      <mark className="bg-primary/15 text-foreground rounded-sm px-0.5 font-medium not-italic">
        {match}
      </mark>
      <span className="text-muted-foreground">{after}</span>
    </p>
  )
}

function HighlightCard({ highlight }: { highlight: Highlight }) {
  const sourceLabel = SOURCE_LABEL[highlight.source_type] ?? highlight.source_type

  return (
    <article className="card-base p-5 flex flex-col gap-4">
      <ContextBlock highlight={highlight} />

      {highlight.note && (
        <div className="rounded-lg border border-primary/30 bg-primary/5 p-3">
          <div className="flex items-center gap-1.5 mb-1">
            <BookmarkCheck aria-hidden className="size-3.5 text-primary shrink-0" />
            <span className="text-xs font-medium text-primary">Your note</span>
          </div>
          <p className="text-xs leading-relaxed text-foreground whitespace-pre-wrap">
            {highlight.note}
          </p>
        </div>
      )}

      {highlight.explanation && (
        <div className="ai-surface rounded-lg p-3">
          <div className="flex items-center gap-1.5 mb-2">
            <Sparkles aria-hidden className="size-3.5 text-ai shrink-0" />
            <span className="text-xs font-medium text-ai">AI Explanation</span>
          </div>
          <p className="text-xs leading-relaxed text-foreground">
            {highlight.explanation.explanation}
          </p>
        </div>
      )}

      <div className="flex-between gap-3 flex-wrap">
        <div className="flex items-center gap-2">
          <Badge className="text-xs" variant="secondary">
            {sourceLabel}
          </Badge>
          <time
            className="text-xs text-muted-foreground"
            dateTime={highlight.created_at}
          >
            {new Date(highlight.created_at).toLocaleDateString("en-US", {
              month: "short",
              day: "numeric",
              year: "numeric",
            })}
          </time>
        </div>

        {highlight.source_orphaned ? (
          <Badge
            aria-label="Source content was deleted"
            className="gap-1 text-xs text-muted-foreground"
            variant="secondary"
          >
            <FileX aria-hidden className="size-3" />
            Source deleted
          </Badge>
        ) : highlight.source_url ? (
          <Button
            asChild
            className="gap-1.5 text-xs h-7 px-2 touch-target text-muted-foreground hover:text-foreground"
            size="sm"
            variant="ghost"
          >
            <Link href={highlight.source_url}>
              <ExternalLink aria-hidden className="size-3" />
              Go to {sourceLabel.toLowerCase()}
            </Link>
          </Button>
        ) : null}
      </div>
    </article>
  )
}

interface HighlightListProps {
  page: Page<Highlight>
}

export function HighlightList({ page }: HighlightListProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreHighlightsAction)

  return (
    <div className="flex flex-col gap-4">
      {items.map((h) => (
        <HighlightCard highlight={h} key={h.id} />
      ))}
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </div>
  )
}
