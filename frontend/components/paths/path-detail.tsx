import Link from "next/link";
import { Activity, Briefcase, CalendarDays, Gauge, TriangleAlert } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { DeletePathButton } from "@/components/paths/delete-path-button";
import { ForkPathButton } from "@/components/paths/fork-path-button";
import { StartPathButton } from "@/components/paths/start-path-button";
import { DismissibleNotice } from "@/components/paths/dismissible-notice";
import { GeneratingNotice } from "@/components/paths/generating-notice";
import { BuddyMarksProvider } from "@/components/paths/buddy-marks-context";
import { BuddyPanel } from "@/components/paths/buddy-panel";
import { PathDetailBody } from "@/components/paths/path-detail-body";
import { CohortStrip } from "@/components/paths/cohort-strip";
import { OnlineNow } from "@/components/paths/online-now";
import { PresenceStrip } from "@/components/paths/presence-strip";
import { PathActionsMenu } from "@/components/paths/path-actions-menu";
import { RegeneratePathButton } from "@/components/paths/regenerate-path-button";
import { TrackPathButton } from "@/components/paths/track-path-button";
import { UseWithAi } from "@/components/paths/use-with-ai";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { ExpandableText } from "@nayanjaiswal1/kit/ui/expandable-text";
import { MetaChip } from "@nayanjaiswal1/kit/ui/meta-chip";
import { formatDuration } from "@/lib/paths/duration";
import { isGenerated } from "@/lib/paths/generated";
import ROUTES from "@/lib/routes";
import type { BuddyLink, BuddyProgress, LearningPath, PathBuddy, PathCohort, PathItem, PathPreferences } from "@/lib/server/paths";
import type { PathMistake } from "@/lib/server/mistakes";
import type { PresenceStats } from "@/lib/server/presence";

const PATH_NOTICE_KEY = "mf:path-notice-dismissed";
const PREVIEW_NOTICE = "preview";

interface PathDetailProps {
  path: LearningPath;
  items: PathItem[];
  intervals: number[];
  access: "owner" | "subscriber" | "viewer" | "guest";
  saved: PathPreferences | null;
  stats: PresenceStats | null;
  dismissedNotices: string[];
  origin: string;
  placement?: React.ReactNode;
  buddies?: PathBuddy[];
  buddyLink?: BuddyLink;
  buddyProgress?: BuddyProgress[];
  dailyLog?: string;
  mistakes?: PathMistake[];
  cohort?: PathCohort | null;
}

export function PathDetail({ path, items, intervals, access, saved, stats, dismissedNotices, origin, placement = null, buddies = [], buddyLink = { enabled: false }, buddyProgress = [], dailyLog = "", mistakes = [], cohort = null }: PathDetailProps) {
  const tracked = access === "owner" || access === "subscriber";
  const owner = access === "owner";
  const generated = isGenerated(path);
  const status = path.status;
  const ready = status !== "generating" && !(status === "failed" && owner);

  const ai = !tracked ? <UseWithAi key="ai" generated={generated} name={path.name} origin={origin} slug={path.slug} /> : null;

  const description = path.goal_description ?? path.description;
  const header = (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
        <h1 className="page-title">{path.name}</h1>
        {ai}
      </div>
      <div className="flex flex-wrap items-center gap-2 empty:hidden">
        {owner && status !== "active" && (
          <MetaChip className="capitalize" icon={Activity}>
            {status}
          </MetaChip>
        )}
        {path.duration_days ? <MetaChip icon={CalendarDays}>{formatDuration(path.duration_days)}</MetaChip> : null}
        {path.target_role && <MetaChip icon={Briefcase}>{path.target_role}</MetaChip>}
        {path.skill_level && (
          <MetaChip className="capitalize" icon={Gauge}>
            {path.skill_level}
          </MetaChip>
        )}
      </div>
      {description && <ExpandableText className="max-w-3xl text-sm text-muted-foreground" text={description} />}
      {cohort && <CohortStrip cohort={cohort} />}
      {path.is_public && <OnlineNow showCount={access !== "guest"} slug={path.slug} />}
    </div>
  );

  const menu =
    ready && owner ? (
      <PathActionsMenu generated={generated} path={path} />
    ) : ready && !owner && access !== "guest" ? (
      <ForkPathButton pathId={path.id} />
    ) : null;

  const banner = !tracked ? (
        <DismissibleNotice
          account={access === "guest" ? null : { dismissed: dismissedNotices.includes(PREVIEW_NOTICE) }}
          className="mb-6"
          guestStorageKey={`${PATH_NOTICE_KEY}:${access}`}
          notice={PREVIEW_NOTICE}
        >
          <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border bg-muted/40 p-4">
            <span className="text-sm text-muted-foreground">
              {access === "guest"
                ? "Tick items off as you go; it stays in this browser. Sign up to track it on your account and keep your progress."
                : "Previewing. Ticks stay in this browser; track it to keep progress, notes and revision on your account."}
            </span>
            {access === "guest" ? (
              <Button asChild size="sm">
                <Link href={ROUTES.REGISTER}>Sign up free</Link>
              </Button>
            ) : generated ? (
              <StartPathButton pathId={path.id} title={path.name} refs={items.map((i) => i.topic_tag)} slug={path.slug} />
            ) : (
              <TrackPathButton name={path.name} pathId={path.id} />
            )}
          </div>
        </DismissibleNotice>
  ) : null;
  const notice = !tracked ? <PresenceStrip questions={items.length} stats={stats} /> : null;

  const buddyPanel = tracked ? (
    <BuddyPanel buddies={buddies} link={buddyLink} pathId={path.id} />
  ) : null;

  return (
    <BuddyMarksProvider progress={tracked ? buddyProgress : []} saved={saved?.show_buddies ?? null}>
    <div className="page-container">
      {banner}

      {access !== "guest" && <Breadcrumb items={[{ href: ROUTES.PATHS, label: "Paths" }, { label: path.name }]} />}

      {!ready && header}

      {status === "generating" && <GeneratingNotice owner={owner} pathId={path.id} />}

      {status === "failed" && owner && (
        <div className="flex flex-col gap-3 rounded-lg border border-destructive/30 bg-destructive/10 p-6" role="alert">
          <div className="flex items-center gap-2 text-destructive">
            <TriangleAlert aria-hidden className="h-5 w-5" />
            <span className="font-medium">Generation failed</span>
          </div>
          <p className="text-sm text-muted-foreground">
            {path.generation_error ?? "Something went wrong while generating this path."}
          </p>
          <div className="flex flex-wrap gap-2">
            <RegeneratePathButton label="Retry" pathId={path.id} />
            <DeletePathButton pathId={path.id} />
          </div>
        </div>
      )}

      {ready && (
        <div className="flex flex-col gap-6">
          <PathDetailBody
            buddy={buddyPanel}
            dailyLog={dailyLog}
            header={header}
            menu={menu}
            intervals={intervals}
            isOwner={owner}
            items={items}
            mistakes={mistakes}
            medianProgress={stats?.visible ? stats.median_progress : null}
            notice={notice}
            placement={placement}
            path={path}
            saved={saved}
            tracked={tracked}
          />
        </div>
      )}
    </div>
    </BuddyMarksProvider>
  );
}
