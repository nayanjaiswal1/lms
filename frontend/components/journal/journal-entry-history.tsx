"use client";

import { useTransition } from "react";
import { History } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { restoreJournalEntryVersionAction } from "@/app/(app)/journal/actions";
import type { JournalEntryVersion } from "@/lib/server/entries";

const WHEN = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

export function JournalEntryHistory({ entryId, versions }: { entryId: string; versions: JournalEntryVersion[] }) {
  const [isPending, startTransition] = useTransition();
  if (versions.length === 0) return null;

  function restore(v: JournalEntryVersion) {
    startTransition(async () => {
      const result = await restoreJournalEntryVersionAction(entryId, v.id);
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't restore this version.");
        return;
      }
      toast.success("Version restored. The text it replaced is kept here too.");
      window.location.reload();
    });
  }

  return (
    <section aria-labelledby="entry-history" className="mt-8">
      <h2 className="mb-3 flex items-center gap-2 text-sm font-semibold" id="entry-history">
        <History aria-hidden className="size-4 text-muted-foreground" />
        Earlier versions
      </h2>
      <ul className="flex flex-col gap-2">
        {versions.map((v) => (
          <li className="card-base p-3" key={v.id}>
            <details>
              <summary className="flex cursor-pointer flex-wrap items-center justify-between gap-2 text-sm">
                <span className="min-w-0">
                  <span className="font-medium">{v.snapshot.title}</span>
                  <span className="text-muted-foreground">
                    {" "}· {WHEN.format(new Date(v.created_at))}
                    {v.source === "mcp" ? " · before an AI edit" : v.action === "restore" ? " · before a restore" : ""}
                  </span>
                </span>
                <Button
                  disabled={isPending}
                  size="sm"
                  type="button"
                  variant="outline"
                  onClick={(e) => {
                    e.preventDefault();
                    restore(v);
                  }}
                >
                  Restore
                </Button>
              </summary>
              <pre className="mt-2 max-h-64 overflow-auto whitespace-pre-wrap break-words font-sans text-sm text-muted-foreground">
                {v.snapshot.content}
              </pre>
            </details>
          </li>
        ))}
      </ul>
    </section>
  );
}
