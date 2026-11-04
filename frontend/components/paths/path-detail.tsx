import Link from "next/link";
import { Activity, Briefcase, CalendarDays, Gauge, TriangleAlert } from "lucide-react";
import { Button } from "@/components/ui/button";
import { DeleteRoadmapButton } from "@/components/paths/delete-roadmap-button";
import { ForkPathButton } from "@/components/paths/fork-path-button";
import { ForkRoadmapButton } from "@/components/paths/fork-roadmap-button";
import { DismissibleNotice } from "@/components/paths/dismissible-notice";
import { GeneratingNotice } from "@/components/paths/generating-notice";
import { BuddyInviteBanner } from "@/components/paths/buddy-invite-banner";
import { BuddyPanel } from "@/components/paths/buddy-panel";
import { PathDetailBody } from "@/components/paths/path-detail-body";
import { PresenceStrip } from "@/components/paths/presence-strip";
import { RoadmapActionsMenu } from "@/components/paths/roadmap-actions-menu";
import { RegenerateRoadmapButton } from "@/components/paths/regenerate-roadmap-button";
import { TrackPathButton } from "@/components/paths/track-path-button";
import { UseWithAi } from "@/components/paths/use-with-ai";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { ExpandableText } from "@/components/shared/expandable-text";
import { MetaChip } from "@/components/shared/meta-chip";
import { formatDuration } from "@/lib/paths/duration";
import ROUTES from "@/lib/routes";
import type { BuddyProgress, LearningPath, PathBuddy, PathItem, PathPreferences } from "@/lib/server/paths";
import type { PresenceStats } from "@/lib/server/presence";

const PATH_NOTICE_KEY = "mf:path-notice-dismissed";
/** The preview notice's name on the account (backend paths.PathNotices). */
const PREVIEW_NOTICE = "preview";

interface PathDetailProps {
  path: LearningPath;
  items: PathItem[];
  /** The caller's revision schedule ([] when they do not track it). */
  intervals: number[];
  /** owner / subscriber: on their account. viewer: signed in, not tracking it. guest: signed out. */
  access: "owner" | "subscriber" | "viewer" | "guest";
  saved: PathPreferences | null;
  /** Community stats, for a path the caller does not track. */
  stats: PresenceStats | null;
  /** Notices the signed-in caller closed on their account ([] for a guest). */
  dismissedNotices: string[];
  /** Site origin for the MCP URL and exported skill. */
  origin: string;
  /** The caller's study buddy on this path (null: none, or a guest). */
  buddy?: PathBuddy | null;
  buddyProgress?: BuddyProgress | null;
  /** Today's study log text for a tracked path. */
  dailyLog?: string;
}

/** /paths/<slug> for everyone: lists and roadmaps, signed in or out, share this page. Only the progress source and the actions differ. */
export function PathDetail({ path, items, intervals, access, saved, stats, dismissedNotices, origin, buddy = null, buddyProgress = null, dailyLog = "" }: PathDetailProps) {
  const tracked = access === "owner" || access === "subscriber";
  const owner = access === "owner";
  const isRoadmap = path.kind === "roadmap";
  const status = path.status ?? "active";
  const ready = status !== "generating" && !(status === "failed" && owner);

  // the "Use with your AI" button sits at the end of the title, for a path you do not track
  const ai = !tracked ? <UseWithAi key="ai" kind={path.kind} name={path.name} origin={origin} slug={path.slug} /> : null;

  const description = path.goal_description ?? path.description;
  const header = (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
        <h1 className="page-title">{path.name}</h1>
        {ai}
      </div>
      <div className="flex flex-wrap items-center gap-2 empty:hidden">
        {isRoadmap && owner && (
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
    </div>
  );

  // the owner's roadmap actions, top right of the page
  const menu =
    ready && isRoadmap && owner ? (
      <RoadmapActionsMenu archived={status === "archived"} isPublic={Boolean(path.is_public)} pathId={path.id} />
    ) : ready && !isRoadmap && !owner && access !== "guest" ? (
      <ForkPathButton pathId={path.id} />
    ) : null;

  // top of the page for someone who does not track the path: what to do about it, and who else is on it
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
            ) : isRoadmap ? (
              <ForkRoadmapButton pathId={path.id} title={path.name} refs={items.map((i) => i.topic_tag)} slug={path.slug} />
            ) : (
              <TrackPathButton name={path.name} pathId={path.id} />
            )}
          </div>
        </DismissibleNotice>
  ) : null;
  const notice = !tracked ? <PresenceStrip questions={items.length} stats={stats} /> : null;

  const invited = buddy?.status === "pending" && buddy.role === "invitee";
  // invitee: the banner answers the invite; owners and subscribers get the panel (viewers and guests never do)
  const buddyPanel = tracked && !invited ? <BuddyPanel buddy={buddy} pathId={path.id} progress={buddyProgress} /> : null;

  return (
    <main className="page-container">
      {banner}
      {invited && buddy && <BuddyInviteBanner buddyId={buddy.id} inviterName={(buddy.display_name ?? "")} pathId={path.id} pathName={path.name} />}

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
            {path.generation_error ?? "Something went wrong while generating this roadmap."}
          </p>
          <div className="flex flex-wrap gap-2">
            <RegenerateRoadmapButton label="Retry" pathId={path.id} />
            <DeleteRoadmapButton pathId={path.id} />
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
            medianProgress={stats?.visible ? stats.median_progress : null}
            notice={notice}
            path={path}
            saved={saved}
            tracked={tracked}
          />
        </div>
      )}
    </main>
  );
}
