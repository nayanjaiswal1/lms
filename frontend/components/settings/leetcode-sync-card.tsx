"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { AlertTriangle, Code2, Loader2, RefreshCw } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { LeetcodeImportForm } from "@/components/settings/leetcode-import-form";
import { LeetcodeLinkForm } from "@/components/settings/leetcode-link-form";
import { formatOptionalDate } from "@/components/settings/format-optional-date";
import { syncLeetcodeAction, unlinkLeetcodeAction } from "@/app/(app)/settings/integrations/actions";
import { LEETCODE_PROFILE_URL, syncSummary, type LeetcodeAccount } from "@/lib/validation/leetcode";

interface LeetcodeSyncCardProps {
  account: LeetcodeAccount | null;
}

/** Settings card: link a LeetCode account so problems solved there are marked done on every path. */
export function LeetcodeSyncCard({ account }: LeetcodeSyncCardProps) {
  const [editing, setEditing] = useState(false);
  const [isPending, startTransition] = useTransition();

  function handleSync() {
    startTransition(async () => {
      const result = await syncLeetcodeAction();
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Couldn't sync with LeetCode.");
        return;
      }
      toast.success(syncSummary(result.data));
    });
  }

  function handleUnlink() {
    startTransition(async () => {
      const result = await unlinkLeetcodeAction();
      if (result.error) {
        toast.error(result.error);
        return;
      }
      toast.success("LeetCode unlinked. Problems it marked stay done.");
    });
  }

  return (
    <section aria-labelledby="leetcode-heading" className="card-base p-6 space-y-5">
      <div>
        <h2 className="text-lg font-semibold text-foreground" id="leetcode-heading">
          LeetCode
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Problems you solve on LeetCode are marked done on every sheet and path that contains them. Your
          own progress here is never overwritten.
        </p>
      </div>

      {!account || editing ? (
        <LeetcodeLinkForm defaultUsername={account?.username} onDone={() => setEditing(false)} />
      ) : (
        <div className="space-y-3 rounded-lg border border-border p-4">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="min-w-0 flex items-start gap-3">
              <Code2 aria-hidden className="mt-1 h-8 w-8 flex-shrink-0 text-primary" />
              <div className="min-w-0">
                <a
                  className="block truncate text-sm font-medium text-foreground hover:underline"
                  href={`${LEETCODE_PROFILE_URL}${encodeURIComponent(account.username)}/`}
                  rel="noopener noreferrer"
                  target="_blank"
                >
                  @{account.username}
                </a>
                <p className="text-xs text-muted-foreground">
                  Last synced {formatOptionalDate(account.last_synced_at)} · {account.last_marked} marked then · Full
                  history imported {formatOptionalDate(account.last_full_import_at)}
                </p>
              </div>
            </div>
            <div className="flex flex-wrap gap-2">
              <Button className="touch-target" disabled={isPending} size="sm" onClick={handleSync}>
                {isPending ? <Loader2 aria-hidden className="animate-spin" /> : <RefreshCw aria-hidden />}
                Sync now
              </Button>
              <Button className="touch-target" disabled={isPending} size="sm" variant="outline" onClick={() => setEditing(true)}>
                Change
              </Button>
              <Button className="touch-target" disabled={isPending} size="sm" variant="outline" onClick={handleUnlink}>
                Unlink
              </Button>
            </div>
          </div>
          {account.last_error && (
            <p className="flex items-start gap-2 text-sm text-destructive">
              <AlertTriangle aria-hidden className="mt-0.5 h-4 w-4 flex-shrink-0" />
              {account.last_error}
            </p>
          )}
          <p className="text-xs text-muted-foreground">
            Syncs automatically every few hours. LeetCode only shares your 20 most recent accepted solves
            publicly, so import your full history once below.
          </p>
        </div>
      )}

      <details className="group rounded-lg border border-border p-4">
        <summary className="cursor-pointer text-sm font-medium text-foreground">
          Import full history (every problem you ever solved)
        </summary>
        <div className="mt-4">
          <LeetcodeImportForm />
        </div>
      </details>
    </section>
  );
}
