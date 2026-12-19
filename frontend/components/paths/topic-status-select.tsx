"use client";

import Link from "next/link";
import { BookOpen } from "lucide-react";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { usePathCaps, useProgressQueue } from "@/components/paths/progress-sync-context";
import { PROGRESS_STATUSES, PROGRESS_STATUS_LABEL, type ProgressStatus } from "@/lib/paths/status";
import ROUTES from "@/lib/routes";
import type { PathItem } from "@/lib/server/paths";

interface TopicStatusSelectProps {
  item: PathItem;
}

export function TopicStatusSelect({ item }: TopicStatusSelectProps) {
  const queue = useProgressQueue();
  const { tracked } = usePathCaps();
  if (!tracked) return null;
  return (
    <div className="flex flex-wrap items-center gap-2 pl-6">
      <Select
        value={item.status}
        onValueChange={(status) => queue.enqueue(item.topic_tag, { type: "status", status: status as ProgressStatus })}
      >
        <SelectTrigger aria-label="Topic status" className="w-full sm:w-40">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {PROGRESS_STATUSES.map((s) => (
            <SelectItem key={s} value={s}>
              {PROGRESS_STATUS_LABEL[s]}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {item.subject && (
        <Link
          className="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-primary"
          href={ROUTES.learningConcept(item.subject, item.topic_tag)}
        >
          <BookOpen aria-hidden className="h-3.5 w-3.5" />
          Open in notebook
        </Link>
      )}
    </div>
  );
}
