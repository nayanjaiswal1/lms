import type { GetSessionResponse, Lab } from "@/lib/labs";
import type { Metadata } from "next";
import Link from "next/link";
import { cookies } from "next/headers";
import { notFound, redirect } from "next/navigation";
import { Clock, CheckCircle2, Brain, Lock, Terminal } from "lucide-react";
import { apiGet } from "@/lib/server/api";
import { cn } from "@/lib/utils";
import { getCourseDetailBySlug, getMyCheckProgress,getMyLessonNote, getPublicCourseTree, getModuleTranslations, getPublicModuleTranslations } from "@/lib/server/courses";
import { AnonLessonPage } from "@/components/courses/anon-lesson-page";
import { LessonLanguageSwitcher, pickTranslation } from "@/components/courses/lesson-language-switcher";
import { getMyFeedback } from "@/lib/server/feedback";
import { getDueCards } from "@/lib/server/srs";
import { getModuleLab } from "@/lib/server/labs";
import { isLabSessionActive } from "@/lib/labs";
import { renderModuleMarkdown } from "@/lib/courses/markdown";
import { isRunnableLanguage } from "@/lib/courses/runnable-languages";
import { LessonCompilerToggle } from "@/components/courses/lesson-compiler-toggle";
import { CourseProgressProvider } from "@/components/courses/course-progress-provider";
import { ModuleGateProvider } from "@/components/courses/module-gate-provider";
import { HighlightProvider } from "@/components/highlights/highlight-provider";
import { LessonLabProvider } from "@/components/courses/lesson-lab-provider";
import { LessonLabHero } from "@/components/courses/lesson-lab-hero";
import { getHighlightsForSource } from "@/lib/server/highlights";
import { MODULE_TYPE_LABEL } from "@/lib/courses/module-types";
import { computeCompletion } from "@/lib/courses/progress";
import { withoutBodies } from "@/lib/courses/slim-tree";
import { Badge } from "@/components/ui/badge";
import { CourseCompletionPrompt } from "@/components/feedback/course-completion-prompt";
import { CourseSidebarRail } from "@/components/courses/course-sidebar-rail";
import { CourseSidebarDrawer } from "@/components/courses/course-sidebar-drawer";
import { CourseProgressBar } from "@/components/courses/course-progress-bar";
import { ModuleCompleteButton } from "@/components/courses/module-complete-button";
import { ModuleProgressRail } from "@/components/courses/module-progress-rail";
import { ModuleToc } from "@/components/courses/module-toc";
import { ModuleNavFooter } from "@/components/courses/module-nav-footer";
import { ModuleVideo } from "@/components/courses/module-video";
import { ModulePDF } from "@/components/courses/module-pdf";
import type { Segment } from "@/lib/courses/markdown";
import { ModuleNotes } from "@/components/courses/module-notes";
import { LessonNotes } from "@/components/courses/lesson-notes";
import { ModuleAssessment } from "@/components/courses/module-assessment";
import { ModuleLab } from "@/components/courses/module-lab";
import { ModuleCodingPractice } from "@/components/courses/module-coding-practice";
import { PracticeCourseMenu } from "@/components/courses/practice-course-menu";
import { TopUserMenu } from "@/components/layout/top-user-menu";
import { getCurrentUser } from "@/lib/server/auth";
import { ModuleSystemDesign } from "@/components/courses/module-system-design";
import { LessonMoreMenu } from "@/components/courses/lesson-more-menu";
import { plainSummary } from "@/lib/seo";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ slug: string; moduleId: string }>;
  searchParams: Promise<{ lang?: string }>;
}

interface ModuleContent {
  module_id: string;
  presigned_url?: string;
}

async function getModuleContent(moduleId: string): Promise<ModuleContent | null> {
  try {
    return await apiGet<ModuleContent>(`/api/modules/${moduleId}/content`);
  } catch {
    return null;
  }
}

// LessonLabProvider needs a non-null lab, so it can't wrap unconditionally —
// the no-lab branch is a Fragment stand-in with the same `{children}` shape
// for modules with no attached lab, letting the JSX below wrap once instead of
// duplicating the whole article+rail block per branch.
function LabProviderWrapper({ children, lab, initialSession }: { children: React.ReactNode; lab: Lab | null; initialSession: GetSessionResponse | null }) {
  if (!lab) return <>{children}</>;
  return (
    <LessonLabProvider initialSession={initialSession} lab={lab}>
      {children}
    </LessonLabProvider>
  );
}

// A public lesson is what search engines index, so it gets its own title and summary; the lookup is the same
// cached public-tree fetch the page makes. Signed-in visitors keep the plain title.
export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug, moduleId } = await params;
  const tree = (await cookies()).get("access_token")?.value ? null : await getPublicCourseTree(slug);
  const lesson = tree?.sections.flatMap((s) => s.modules).find((m) => m.id === moduleId);
  if (!tree || !lesson) return { title: `Learn ${slug}` };
  const description = plainSummary(lesson.content_body) || tree.description || undefined;
  return { title: `${lesson.title} — ${tree.title}`, description, openGraph: { type: "article", title: lesson.title, description } };
}

export default async function ModuleLearnPage({ params, searchParams }: Props) {
  const { slug, moduleId } = await params;
  const { lang } = await searchParams;

  const cookieStore = await cookies();
  if (!cookieStore.get("access_token")?.value) {
    const tree = await getPublicCourseTree(slug);
    if (!tree) redirect(`${ROUTES.LOGIN}?next=${encodeURIComponent(ROUTES.courseLearnModule(slug, moduleId))}`);
    const moduleExists = tree.sections.some((s) => s.modules.some((m) => m.id === moduleId));
    if (!moduleExists) notFound();
    const translations = await getPublicModuleTranslations(slug, moduleId);
    return <AnonLessonPage activeLocale={pickTranslation(translations, lang)?.locale ?? null} course={tree} currentModuleId={moduleId} translations={translations} />;
  }

  // One call resolves slug → tree + enrollment + progress (was catalog list +
  // enrollments + tree + progress across two serial rounds).
  const [tree, content, dueRevisions, translations] = await Promise.all([
    getCourseDetailBySlug(slug).catch(() => null),
    getModuleContent(moduleId),
    getDueCards().catch(() => ({ cards: [] })),
    getModuleTranslations(moduleId),
  ]);
  if (!tree) notFound();

  const allModules = tree.sections.flatMap((s) => s.modules);
  const currentIndex = allModules.findIndex((m) => m.id === moduleId);
  const currentModule = allModules[currentIndex];
  if (!currentModule) notFound();

  const isLocked = currentModule.locked === true;
  const canComplete = !isLocked && (currentModule.type === "notes" || currentModule.type === "system_design");
  const sidebarTree = withoutBodies(tree);
  const slimModules = sidebarTree.sections.flatMap((s) => s.modules);
  const prevModule = currentIndex > 0 ? slimModules[currentIndex - 1] : null;
  const nextModule = currentIndex < slimModules.length - 1 ? slimModules[currentIndex + 1] : null;

  // Coding practice is its own full-screen page: none of the lesson chrome below.
  if (currentModule.type === "coding" && !isLocked) {
    const user = await getCurrentUser();
    return (
      <ModuleCodingPractice
        account={user && <TopUserMenu user={user} />}
        courseSlug={slug}
        menu={
          <PracticeCourseMenu
            course={sidebarTree}
            currentModuleId={moduleId}
            isEnrolled={tree.is_enrolled}
            progress={tree.progress?.modules ?? []}
          />
        }
        moduleId={moduleId}
        nextModuleId={nextModule?.id ?? null}
      />
    );
  }

  const isEnrolled = tree.is_enrolled;
  const progressModules = tree.progress?.modules ?? [];
  const moduleProgress = progressModules.find((p) => p.module_id === moduleId);
  const { completed: completedCount, total: totalCount } = computeCompletion(allModules.map((m) => m.id), progressModules);

  const courseComplete = isEnrolled && totalCount > 0 && completedCount === totalCount;

  const translation = pickTranslation(translations, lang);
  const originalNotes = currentModule.type === "notes" && currentModule.content_body
    ? renderModuleMarkdown(currentModule.content_body)
    : null;
  const notes = translation && originalNotes ? renderModuleMarkdown(translation.content_body) : originalNotes;

  // Quiz gating always keys off the ORIGINAL body: the server's answer key
  // belongs to it, so a translation can't add or drop required checks.
  const requiredCheckIds = originalNotes && !tree.disable_knowledge_check
    ? originalNotes.segments.flatMap((s) => (s.type === "knowledge-check" ? s.questions.map((q) => q.id) : []))
    : [];
  // First runnable-language snippet in the lesson, if any — surfaced as a
  // standalone scratch compiler in the right rail (LessonCompilerToggle) so
  // a reader doesn't have to scroll back to a specific code block to try
  // the language. Inline per-block runners (LessonCodeRunner) are unaffected.
  // Suppressed entirely when the course locks code execution — this toggle
  // opens a live Piston sandbox independent of any lesson code block, so it
  // has to honor the same course-level kill switch (courses.disable_code_run).
  const firstRunnableLanguage = notes && !tree.disable_code_run
    ? notes.segments
        .flatMap((s) => (s.type === "code" ? s.variants : []))
        .find((v) => isRunnableLanguage(v.language))?.language ?? null
    : null;
  const isNotes = currentModule.type === "notes";
  // One parallel round instead of six serial cross-region hops.
  const [myCourseFeedback, passedCheckIds, initialNote, initialHighlights, moduleLab] = await Promise.all([
    courseComplete ? getMyFeedback("course", tree.id).catch(() => null) : null,
    requiredCheckIds.length > 0 ? getMyCheckProgress(moduleId).catch(() => []) : [],
    notes ? getMyLessonNote(moduleId).catch(() => null) : null,
    notes ? getHighlightsForSource("lesson", moduleId).catch(() => []) : [],
    isNotes ? getModuleLab(moduleId) : null,
  ]);

  // True once a lab linked to this notes lesson is actually running — its
  // terminal then docks to the bottom of the window (see LessonLabWorkspacePane);
  // the left nav, lesson and right rail stay put.
  const isLabOpen = Boolean(
    moduleLab?.initialSession && isLabSessionActive(moduleLab.initialSession.session.status),
  );
  // True before the student has ever started a lab attached to this lesson —
  // the Launch Lab hero (badges, title, button) then renders in the right
  // rail below instead of inline in the lesson body (see ModuleNotes).
  const hasUnstartedLab = Boolean(moduleLab?.lab) && !moduleLab?.initialSession;
  // Whether the rail should keep hosting <LessonLabHero> at all — not just
  // "not started" (hasUnstartedLab) but also mid-provisioning: once the
  // student clicks Launch Lab the session isn't running yet (isLabOpen is
  // still false, since isLabSessionActive excludes "provisioning"), so the
  // layout hasn't switched to the wide no-rail treatment yet either. Gating
  // this on hasUnstartedLab alone made the rail's End Lab / provisioning
  // status disappear the instant the student clicked Launch Lab, with
  // nothing replacing it until isLabOpen flips true — this keeps
  // LessonLabHero mounted through that gap so its own provisioning-card
  // branch has somewhere to render. Once running/paused, isLabOpen goes
  // true and the hero leaves the rail, so it never doubles up with the
  // End Lab in the docked console's header.
  // An authored [[lab]] marker puts the hero in the lesson body instead.
  const hasInlineLabMarker = Boolean(notes?.segments.some((s) => s.type === "lab-launch"));
  // A lab attached to a lesson that places no markers of its own still gets
  // its launch card and per-task progress on this page, after the body.
  const lessonSegments: Segment[] = notes
    ? moduleLab?.lab && !hasInlineLabMarker && !notes.segments.some((s) => s.type === "lab-task")
      ? [
          ...notes.segments,
          { type: "lab-launch" },
          ...moduleLab.lab.tasks.map((t): Segment => ({ type: "lab-task", position: t.position })),
        ]
      : notes.segments
    : [];
  const hasKnowledgeChecks = !tree.disable_knowledge_check && lessonSegments.some((s) => s.type === "knowledge-check");
  const showLabInRail = Boolean(moduleLab?.lab) && !isLabOpen && !lessonSegments.some((s) => s.type === "lab-launch");
  // system_design uses the default layout: its view is a compact guidance card like any other module, and the
  // whiteboard opens in its own fixed-position overlay that already escapes
  // this page's layout — so it gets the same right rail (progress bar,
  // badges) and bottom nav footer (Mark as Complete, next module) as every
  // other module type.
  const isWideLayout = currentModule.type === "lab";

  const moduleMeta = (
    <>
      <Badge className="gap-1.5 rounded-full border-primary/20 bg-accent px-2.5 py-1 font-mono text-sm capitalize text-primary" variant="outline">
        {MODULE_TYPE_LABEL[currentModule.type] ?? currentModule.type}
      </Badge>
      {currentModule.estimated_minutes && (
        <Badge className="gap-1.5 rounded-full px-2.5 py-1 font-mono text-sm" variant="secondary">
          <Clock aria-hidden className="h-3.5 w-3.5" />{currentModule.estimated_minutes} min
        </Badge>
      )}
      {moduleProgress?.status === "completed" && (
        <Badge className="badge-success gap-1.5 rounded-full px-2.5 py-1 font-mono text-sm" variant="outline">
          <CheckCircle2 aria-hidden className="h-3.5 w-3.5" />Completed
        </Badge>
      )}
      {dueRevisions.cards.length > 0 && (
        <Link href={ROUTES.REVIEW}>
          <Badge className="badge-warning gap-1.5 rounded-full px-2.5 py-1 font-mono text-sm" variant="outline">
            <Brain aria-hidden className="h-3.5 w-3.5" />
            {dueRevisions.cards.length} due for revision
          </Badge>
        </Link>
      )}
      {/* Lab type moved here from <LessonLabHero>'s own badge row — that row
          was cramming 4 badges into the w-80 rail card and wrapping.
          Duration stays out of here deliberately: this row already has the
          lesson's own estimated_minutes clock badge, and the lab's
          max_duration is a different number that happens to coincide with
          it in most fixtures — two identical clock badges side by side
          reads as a duplicate, not two facts. Duration, task count, and
          points all stay on the lab card itself. */}
      {hasUnstartedLab && moduleLab?.lab && (
        <Badge className="gap-1.5 rounded-full border-primary/20 bg-accent px-2.5 py-1 font-mono text-sm capitalize text-primary" variant="outline">
          <Terminal aria-hidden className="h-3.5 w-3.5" />{moduleLab.lab.lab_type}
        </Badge>
      )}
    </>
  );

  return (
    <CourseProgressProvider courseId={tree.id} slug={slug}>
    <ModuleGateProvider
      initialPassedIds={passedCheckIds}
      labCompleted={moduleLab?.initialSession?.session.status === "completed"}
      labRequired={Boolean(moduleLab?.lab)}
      requiredIds={requiredCheckIds}
    >
    <div className="flex flex-col gap-6 lg:flex-row lg:items-start">
      {courseComplete && !myCourseFeedback && <CourseCompletionPrompt courseId={tree.id} />}

      {/* Collapsed while a lab runs, expanded again when it ends: the key remounts the rail on each change. */}
      <CourseSidebarRail
        key={isLabOpen ? "lab" : "nav"}
        course={sidebarTree}
        currentModuleId={moduleId}
        defaultCollapsed={isLabOpen}
        isEnrolled={isEnrolled}
        progress={progressModules}
      />

      <main className="min-w-0 flex-1">
        <CourseSidebarDrawer
          course={sidebarTree}
          currentModuleId={moduleId}
          currentModuleTitle={currentModule.title}
          isEnrolled={isEnrolled}
          progress={progressModules}
        />

        {/* No gap-* / justify-* on this row: article's own mx-auto (below)
            splits 100% of the row's leftover width evenly as its left/right
            margins, so article ends up centered between the nav edge and
            the rail, with the rail flush to the row's right edge (mirrors
            the nav sidebar pinned to the left — no dead strip past the
            rail). A gap-* here would sit on top of that auto-margin split
            rather than replace it, making the article-to-rail side bigger
            than the nav-to-article side by the gap amount — exactly the
            lopsided spacing this replaced. No effect on the isWideLayout
            case (article alone, no max-w cap, already fills the row).
            Below xl the row stacks (flex-col) so the rail's tools — Launch
            Lab, My notes, compiler — sit under the article instead of
            vanishing with the side column.
            No px-* here (unlike .page-container elsewhere): this column
            already sits inside <main class="app-content">'s own edge
            padding, so adding a second edge gutter here would just push the
            rail further from the page edge for no reason. */}
        <div className="mx-auto flex max-w-7xl flex-col gap-8 py-6 lg:py-8 xl:flex-row xl:items-start xl:gap-0">
        <LabProviderWrapper initialSession={moduleLab?.initialSession ?? null} lab={moduleLab?.lab ?? null}>
          <article className={cn("w-full min-w-0 flex-1", !isWideLayout && "mx-auto max-w-3xl")}>
            {!isWideLayout && (
              <div className="mb-2 flex items-start justify-between gap-3">
                <h2 className="min-w-0 flex-1 break-words text-2xl font-bold tracking-tight">{currentModule.title}</h2>
                <LessonMoreMenu hasKnowledgeChecks={hasKnowledgeChecks} moduleId={moduleId} />
              </div>
            )}
            <div className="mb-6 flex flex-wrap items-center gap-2">
              {moduleMeta}
              {notes && (
                <LessonLanguageSwitcher
                  activeLocale={translation?.locale ?? null}
                  basePath={ROUTES.courseLearnModule(slug, moduleId)}
                  translations={translations}
                />
              )}
            </div>

            {currentModule.type === "video" && content?.presigned_url && (
              <ModuleVideo
                initialPositionSeconds={moduleProgress?.last_position_seconds}
                moduleId={moduleId}
                presignedUrl={content.presigned_url}
              />
            )}
            {currentModule.type === "pdf" && content?.presigned_url && (
              <ModulePDF
                moduleId={moduleId}
                presignedUrl={content.presigned_url}
                title={currentModule.title}
              />
            )}
            {currentModule.type === "notes" && notes && (
              <HighlightProvider
                initialHighlights={initialHighlights}
                lessonUrl={ROUTES.courseLearnModule(slug, moduleId)}
                moduleTitle={currentModule.title}
                sourceId={moduleId}
                sourceType="lesson"
              >
                <ModuleNotes
                  disableCodeRun={tree.disable_code_run}
                  disableKnowledgeCheck={tree.disable_knowledge_check}
                  highlights={initialHighlights}
                  initialSession={moduleLab?.initialSession ?? null}
                  lab={moduleLab?.lab ?? null}
                  moduleId={moduleId}
                  segments={lessonSegments}
                />
              </HighlightProvider>
            )}
            {currentModule.type === "assessment" && currentModule.assessment_id && (
              <ModuleAssessment
                assessmentId={currentModule.assessment_id}
                moduleId={moduleId}
              />
            )}
            {currentModule.type === "lab" && (
              <ModuleLab moduleId={moduleId} title={currentModule.title} />
            )}
            {currentModule.type === "system_design" && (
              <ModuleSystemDesign
                contentBody={currentModule.content_body ?? null}
                moduleId={moduleId}
                title={currentModule.title}
              />
            )}
            {isLocked && (
              <div className="empty-state py-16">
                <Lock aria-hidden className="h-6 w-6 text-muted-foreground" />
                <p className="text-sm text-muted-foreground">
                  {prevModule
                    ? <>Complete <Link className="font-medium text-foreground underline" href={ROUTES.courseLearnModule(slug, prevModule.id)}>{prevModule.title}</Link> to unlock this lesson.</>
                    : "This lesson is locked."}
                </p>
              </div>
            )}
            {!isLocked && !content?.presigned_url && currentModule.type !== "notes" && currentModule.type !== "assessment" && currentModule.type !== "lab" && currentModule.type !== "system_design" && currentModule.type !== "coding" && (
              <div className="empty-state py-16">
                <p className="text-sm text-muted-foreground">Content is not available yet.</p>
              </div>
            )}

            <ModuleNavFooter
              courseSlug={slug}
              nextModule={nextModule}
              prevModule={prevModule}
            />
          </article>

          {!isWideLayout && (
            <ModuleProgressRail>
              <CourseProgressBar className="hidden xl:flex" completed={completedCount} total={totalCount} />
              {/* Mark as Complete sits beside My notes below; Delete lesson / Report live in
                  <LessonMoreMenu> next to the title above. */}
              {firstRunnableLanguage && <LessonCompilerToggle language={firstRunnableLanguage} />}
              {(notes || canComplete) && (
                <div className="flex items-center gap-2">
                  {canComplete && (
                    <ModuleCompleteButton
                      className="h-11 w-auto flex-1 whitespace-normal py-2 leading-tight sm:w-auto"
                      courseId={tree.id}
                      initialCompleted={moduleProgress?.status === "completed"}
                      moduleId={moduleId}
                    />
                  )}
                  {notes && <LessonNotes initialContent={initialNote} moduleId={moduleId} />}
                </div>
              )}
              {/* Launch Lab card (and its provisioning/End Lab states) for a
                  lesson's attached lab — lives here instead of inline in the
                  lesson body (see ModuleNotes) so it doesn't interrupt the
                  reading flow. showLabInRail (not hasUnstartedLab) keeps it
                  mounted through the provisioning gap — see that variable's
                  comment above. */}
              {showLabInRail && <LessonLabHero pageTitle={currentModule.title} />}
              {notes && (
                <div className="hidden min-h-0 flex-1 overflow-y-auto xl:block">
                  <ModuleToc entries={notes.toc} />
                </div>
              )}
            </ModuleProgressRail>
          )}
        </LabProviderWrapper>
        </div>
      </main>
    </div>
    </ModuleGateProvider>
    </CourseProgressProvider>
  );
}
