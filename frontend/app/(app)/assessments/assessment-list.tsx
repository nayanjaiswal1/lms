"use client";

import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { useInfinitePage, type LoadMorePage } from "@/lib/use-infinite-page";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import Link from "next/link";
import { LastOpenedItem } from "@/components/shared/last-opened-item";
import { LAST_OPENED_SCOPE } from "@/lib/paths/last-opened-scope";
import { parseAsStringLiteral, useQueryState } from "nuqs";
import { BarChart3, Briefcase, GraduationCap } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from "@nayanjaiswal1/kit/ui/accordion";
import { AssessmentCardMenu } from "@/app/(app)/assessments/assessment-card-menu";
import { ListSearch } from "@/components/shared/list-search";
import { ASSESSMENT_PARENT_TYPE, ASSESSMENT_STATUS_OPTIONS } from "@/lib/constants";
import type { Assessment } from "@/lib/assessments/types";
import type { Group } from "@/lib/server/groups";
import ROUTES from "@/lib/routes";

interface Props {
  assessments: Assessment[];
  targetGroups: Group[];
}

const STATUS_VARIANT: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  draft: "outline",
  published: "default",
  scheduled: "secondary",
  active: "default",
  completed: "secondary",
  archived: "destructive",
};

const STATUS_FILTERS = ["all", ...ASSESSMENT_STATUS_OPTIONS.map((o) => o.value)] as const;
const STATUS_FILTER_LABEL: Record<string, string> = {
  all: "All statuses",
  ...Object.fromEntries(ASSESSMENT_STATUS_OPTIONS.map((o) => [o.value, o.label])),
};

const GROUP_MODES = ["course", "none"] as const;
const GROUP_MODE_LABEL: Record<(typeof GROUP_MODES)[number], string> = {
  course: "Group by course",
  none:   "Flat list",
};

const STANDALONE_GROUP = "__standalone";
const HIRING_GROUP = "__hiring";

export function AssessmentList({ page, loadMore, ...props }: Omit<Props, "assessments"> & { page: Page<Assessment>; loadMore: LoadMorePage<Assessment> }) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMore);
  return (
    <>
      <AssessmentListView {...props} assessments={items} hasMore={hasMore} />
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}

const byTitle = new Intl.Collator(undefined, { numeric: true, sensitivity: "base" });

function AssessmentListView({ assessments, targetGroups, hasMore }: Props & { hasMore: boolean }) {
  const [status, setStatus] = useQueryState("status", parseAsStringLiteral(STATUS_FILTERS).withDefault("all"));
  const [group, setGroup] = useQueryState("group", parseAsStringLiteral(GROUP_MODES).withDefault("course"));

  const filtered = (status === "all" ? assessments : assessments.filter((a) => a.status === status)).toSorted((a, b) =>
    byTitle.compare(a.title, b.title),
  );

  const controls = (
    <div className="flex items-center gap-2 flex-wrap">
      <ListSearch label="Search assessments by title" param="search" />
      <Select value={status} onValueChange={(v) => void setStatus(v as (typeof STATUS_FILTERS)[number])}>
        <SelectTrigger aria-label="Filter by status" className="w-40">
          <SelectValue>{STATUS_FILTER_LABEL[status]}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          {STATUS_FILTERS.map((f) => (
            <SelectItem key={f} value={f}>{STATUS_FILTER_LABEL[f]}</SelectItem>
          ))}
        </SelectContent>
      </Select>
      <Select value={group} onValueChange={(v) => void setGroup(v as (typeof GROUP_MODES)[number])}>
        <SelectTrigger aria-label="Group by" className="w-44">
          <SelectValue>{GROUP_MODE_LABEL[group]}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          {GROUP_MODES.map((g) => (
            <SelectItem key={g} value={g}>{GROUP_MODE_LABEL[g]}</SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );

  const countLabel = `${filtered.length}${hasMore ? "+" : ""} assessment${filtered.length === 1 && !hasMore ? "" : "s"}${hasMore ? " loaded · scroll for more" : ""}`;

  if (filtered.length === 0) {
    return (
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-3">
          <p className="text-sm text-muted-foreground">0 assessments</p>
          {controls}
        </div>
        <p className="py-6 text-center text-sm text-muted-foreground">No assessments match these filters.</p>
      </div>
    );
  }

  if (group === "none") {
    return (
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-3">
          <p className="text-sm text-muted-foreground">{countLabel}</p>
          {controls}
        </div>
        <section className="card-grid">
          {filtered.map((a) => (
            <AssessmentCard assessment={a} groups={targetGroups} key={a.id} />
          ))}
        </section>
      </div>
    );
  }

  const grouped = new Map<string, { label: string; items: Assessment[] }>();
  for (const a of filtered) {
    const key = a.course_id ?? (a.parent_type === ASSESSMENT_PARENT_TYPE.HIRING ? HIRING_GROUP : STANDALONE_GROUP);
    const label = a.course_title ?? (a.parent_type === ASSESSMENT_PARENT_TYPE.HIRING ? "Hiring / Recruitment" : "Standalone");
    const entry = grouped.get(key) ?? { label, items: [] };
    entry.items.push(a);
    grouped.set(key, entry);
  }
  const rank = (k: string) => (k === STANDALONE_GROUP ? 2 : k === HIRING_GROUP ? 1 : 0);
  const groups = [...grouped.entries()]
    .map(([key, entry]) => ({ key, ...entry }))
    .sort((a, b) => rank(a.key) - rank(b.key) || a.label.localeCompare(b.label));
  const groupKeys = groups.map((g) => g.key);

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-3">
        <p className="text-sm text-muted-foreground">
          {countLabel} in {groupKeys.length} group{groupKeys.length === 1 ? "" : "s"}
        </p>
        {controls}
      </div>
      <Accordion defaultValue={groupKeys} type="multiple">
        {groups.map(({ key, label, items }) => {
          return (
            <AccordionItem key={key} value={key}>
              <AccordionTrigger>
                <span className="flex items-center gap-2 normal-case tracking-normal text-foreground">
                  {key !== STANDALONE_GROUP && key !== HIRING_GROUP && (
                    <GraduationCap aria-hidden className="h-4 w-4 text-primary" />
                  )}
                  {label}
                  <Badge variant="secondary">{items.length}</Badge>
                </span>
              </AccordionTrigger>
              <AccordionContent>
                <section className="card-grid">
                  {items.map((a) => (
                    <AssessmentCard assessment={a} groups={targetGroups} key={a.id} />
                  ))}
                </section>
              </AccordionContent>
            </AccordionItem>
          );
        })}
      </Accordion>
    </div>
  );
}

function AssessmentCard({ assessment: a, groups }: { assessment: Assessment; groups: Group[] }) {
  return (
    <LastOpenedItem as="article" className="card-interactive flex flex-col gap-3 p-6" id={a.id} scope={LAST_OPENED_SCOPE.ASSESSMENTS}>
      <div className="flex items-start justify-between gap-2">
        <Link className="text-base font-semibold hover:underline" href={ROUTES.assessmentEdit(a.id)}>
          {a.title}
        </Link>
        <div className="flex shrink-0 items-center gap-1.5">
          {a.parent_type === ASSESSMENT_PARENT_TYPE.HIRING && (
            <Badge variant="secondary">
              <Briefcase /> Hiring
            </Badge>
          )}
          <Badge variant={STATUS_VARIANT[a.status] ?? "outline"}>{a.status}</Badge>
          <AssessmentCardMenu assessment={a} groups={groups} />
        </div>
      </div>
      <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
        <span>{a.type}</span>
        <span>{a.question_count} questions</span>
        <span>{a.duration_minutes} min</span>
        <span>{a.total_points} pts</span>
      </div>
      <div className="mt-auto flex gap-2">
        <Button asChild size="sm" variant="outline">
          <Link href={ROUTES.assessmentEdit(a.id)}>Manage questions</Link>
        </Button>
        <Button asChild size="sm" variant="ghost">
          <Link href={ROUTES.assessmentResults(a.id)}>
            <BarChart3 /> Results
          </Link>
        </Button>
      </div>
    </LastOpenedItem>
  );
}
