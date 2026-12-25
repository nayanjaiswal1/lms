"use client";

import { useRef, useState, useTransition } from "react";
import Link from "next/link";
import { Clock, Compass, Loader2, Star } from "lucide-react";
import { toast } from "sonner";
import { DurationChip } from "@/components/shared/duration-chip";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { getNextTopicAction } from "@/lib/courses/actions";
import type { NextTopic, NextTopicReason } from "@/lib/server/courses";
import type { MessageKey } from "@/lib/i18n/messages/en";
import ROUTES from "@/lib/routes";
import { formatHours } from "@/lib/courses/tracker";
import { useI18n } from "@/lib/i18n/context";

interface NextTopicCardProps {
  initialTopic: NextTopic | null;
}

const REASON_LABEL: Record<NextTopicReason, MessageKey> = {
  continue: "Pick up where you left off",
  start: "Enrolled, not started yet",
  interest: "Matches your interests",
  level: "Next step for your level",
};

export function NextTopicCard({ initialTopic }: NextTopicCardProps) {
  const { t, text } = useI18n();
  const [topic, setTopic] = useState(initialTopic);
  const [pending, startTransition] = useTransition();
  const shown = useRef<string[]>(initialTopic ? [initialTopic.course.id] : []);

  function handleNext() {
    startTransition(async () => {
      let result = await getNextTopicAction(shown.current);
      if (!result.data) {
        shown.current = [];
        result = await getNextTopicAction([]);
      }
      if (result.error || !result.data) {
        toast.error(text(result.error ?? "No other courses to suggest yet."));
        return;
      }
      shown.current.push(result.data.course.id);
      setTopic(result.data);
    });
  }

  if (!topic) {
    return (
      <div className="card-base flex items-center gap-3 p-4">
        <Compass aria-hidden className="h-5 w-5 shrink-0 text-muted-foreground" />
        <p className="text-sm text-muted-foreground">{t("You are all caught up. Nothing new to suggest.")}</p>
      </div>
    );
  }

  const { course } = topic;

  return (
    <div className="card-base flex flex-col gap-3 p-4">
      <div aria-busy={pending} className="flex min-w-0 flex-col gap-1.5">
        <div className="flex items-center gap-1.5">
          <Compass aria-hidden className="h-4 w-4 text-primary" />
          <span className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
            {t(REASON_LABEL[topic.reason])}
          </span>
        </div>

        <Link className="line-clamp-1 text-base font-semibold leading-snug hover:underline" href={ROUTES.course(course.slug)}>
          {course.title}
        </Link>

        <div className="flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
          <span className={`difficulty-${course.difficulty} rounded-full border px-2 py-0.5 font-medium capitalize`}>
            {text(course.difficulty)}
          </span>
          {course.estimated_hours && (
            <span className="flex items-center gap-1">
              <Clock aria-hidden className="h-3.5 w-3.5" />
              {formatHours(course.estimated_hours, t)}
            </span>
          )}
          <DurationChip days={course.duration_days} />
          {course.avg_rating !== null && (
            <span className="flex items-center gap-1">
              <Star aria-hidden className="h-3.5 w-3.5 fill-primary text-primary" />
              {course.avg_rating.toFixed(1)}
            </span>
          )}
        </div>

        {topic.progress && (
          <div className="progress-track">
            <span className="sr-only">{t("{pct}% complete", { pct: Math.round(topic.progress.pct) })}</span>
            <div className="progress-fill" style={{ "--progress": `${Math.round(topic.progress.pct)}%` } as React.CSSProperties} />
          </div>
        )}
      </div>

      <div className="flex flex-wrap gap-2">
        <Button asChild className="h-7 px-3 text-xs" size="sm">
          <Link href={ROUTES.course(course.slug)}>
            {topic.reason === "continue" ? t("Continue") : t("Start learning")}
          </Link>
        </Button>
        <Button className="h-7 px-3 text-xs" disabled={pending} size="sm" variant="outline" onClick={handleNext}>
          {pending ? <Loader2 aria-hidden className="me-1.5 h-3.5 w-3.5 animate-spin" /> : <Compass aria-hidden className="me-1.5 h-3.5 w-3.5" />}
          {t("Show another")}
        </Button>
      </div>
    </div>
  );
}
