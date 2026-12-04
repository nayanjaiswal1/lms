"use client";

import * as React from "react";
import { useQueryState } from "nuqs";
import { toast } from "sonner";
import { Users, Link, Copy } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { selectedGroupsParam } from "@/app/(app)/assessments/[id]/edit/selected-groups-param";
import { cn } from "@/lib/utils";
import type { Assessment } from "@/lib/assessments/types";
import type { Group } from "@/lib/server/groups";

interface GroupsPanelProps {
  assessment: Assessment;
  groups: Group[];
}

export function GroupsPanel({ assessment, groups }: GroupsPanelProps) {
  const [selected, setSelected] = useQueryState("selected", selectedGroupsParam);

  const toggleGroup = (id: string, on: boolean) =>
    setSelected(on ? [...selected, id] : selected.filter((b) => b !== id));

  return (
    <div className="flex flex-col gap-8">
      {assessment.parent_type === "hiring" && assessment.short_code && (
        <PublicLinkCard published={assessment.status !== "draft"} shortCode={assessment.short_code} />
      )}

      {groups.length === 0 ? (
        <p className="text-sm text-muted-foreground">Create a group first to assign this assessment to its members.</p>
      ) : (
        <div className="grid-responsive-2">
          {groups.map((b) => {
            const isSelected = selected.includes(b.id);
            return (
              <Label
                className={cn(
                  "card-interactive relative flex cursor-pointer flex-col items-stretch gap-3 p-6 font-normal",
                  isSelected && "border-primary bg-primary/5 shadow-raised",
                )}
                key={b.id}
              >
                <Checkbox
                  checked={isSelected}
                  className="absolute right-4 top-4"
                  onCheckedChange={(c) => toggleGroup(b.id, Boolean(c))}
                />
                <span className="pr-8 text-base font-semibold leading-tight text-foreground">{b.name}</span>
                <p className="line-clamp-2 text-sm text-muted-foreground">
                  {b.description || "No description."}
                </p>
                <div className="mt-auto flex-between border-t border-border pt-3 text-xs text-muted-foreground">
                  <span className="flex items-center gap-1.5">
                    <Users aria-hidden className="h-3.5 w-3.5" />
                    {b.member_count} member{b.member_count !== 1 ? "s" : ""}
                  </span>
                  <span className="capitalize">{b.status}</span>
                </div>
              </Label>
            );
          })}
        </div>
      )}
    </div>
  );
}

function PublicLinkCard({ shortCode, published }: { shortCode: string; published: boolean }) {
  const [open, setOpen] = React.useState(false);
  const base = process.env.NEXT_PUBLIC_APP_URL ?? "";
  const url = `${base}/hire/${shortCode}`;

  const copyLink = () => {
    void navigator.clipboard.writeText(url).then(() => toast.success("Link copied."));
  };

  if (!open) {
    return (
      <Button className="w-fit" variant="outline" onClick={() => setOpen(true)}>
        <Link aria-hidden className="h-4 w-4" /> Show candidate link
      </Button>
    );
  }

  return (
    <section className="flex flex-col gap-3">
      <Button className="flex items-center gap-2 text-left"
        type="button"
        variant="unstyled"
        onClick={() => setOpen(false)}
      >
        <Link aria-hidden className="h-5 w-5 text-primary" />
        <h2 className="section-title">Public candidate link</h2>
      </Button>
      <div className="card-base flex flex-col gap-4 p-6">
        {!published ? (
          <p className="text-sm text-muted-foreground">
            Publish this assessment to activate the public link. Candidates won&apos;t be able to access it until it&apos;s published.
          </p>
        ) : (
          <p className="text-sm text-muted-foreground">
            Share this link with candidates. They enter their name and email then take the test — no account required.
          </p>
        )}
        <div className="flex items-center gap-2 rounded-lg border border-border bg-muted px-3 py-2">
          <span className="flex-1 truncate font-mono text-sm text-foreground">{url}</span>
          <Button
            aria-label="Copy link"
            disabled={!published}
            size="icon"
            variant="ghost"
            onClick={copyLink}
          >
            <Copy aria-hidden className="h-4 w-4" />
          </Button>
        </div>
        {published && (
          <a
            className="text-sm font-medium text-primary hover:underline"
            href={url}
            rel="noopener noreferrer"
            target="_blank"
          >
            Open link →
          </a>
        )}
      </div>
    </section>
  );
}
