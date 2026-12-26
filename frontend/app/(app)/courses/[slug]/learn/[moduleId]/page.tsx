import type { GetSessionResponse, Lab } from "@/lib/labs";
import type { Metadata } from "next";
import Link from "next/link";
import { CourseTitleLink } from "@/components/courses/course-title-link";
import { cookies } from "next/headers";
import { notFound, redirect } from "next/navigation";
import { Clock, CheckCircle2, Lock, Terminal } from "lucide-react";
import { apiGet } from "@/lib/server/api";
import { cn } from "@/lib/utils";
import { getCourseDetailBySlug, getMyCheckProgress,getMyLessonNote, getPublicCourseTree, getModuleTranslations, getPublicModuleTranslations } from "@/lib/server/courses";
import { AnonLessonPage } from "@/components/courses/anon-lesson-page";
import { LessonLanguageSwitcher, pickTranslation } from "@/components/courses/lesson-language-switcher";
import { getMyFeedback } from "@/lib/server/feedback";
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
import { moduleKindLabel } from "@/lib/courses/module-types";
import { computeCompletion, minReadSecondsFor } from "@/lib/courses/progress";
import { withoutBodies } from "@/lib/courses/slim-tree";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { CourseCompletionPrompt } from "@/components/feedback/course-completion-prompt";
import { LessonHelpfulVote } from "@/components/courses/lesson-helpful-vote";
import { CourseSidebarRail } from "@/components/courses/course-sidebar-rail";
import { CourseSidebarDrawer } from "@/components/courses/course-sidebar-drawer";
import { LiveCourseProgressBar } from "@/components/courses/live-course-progress-bar";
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
import { formatMinutes } from "@/lib/courses/tracker";
import { getI18n } from "@/lib/server/i18n";

interface Props {
  params: Promise<{ slug: string; moduleId: string }>;
  searchParams: Promise<{ lang?: string }>;
}

interface ModuleContent {
  content_url?: string;
}

async function getModuleContent(moduleId: string): Promise<ModuleContent | null> {
  try {
    return await apiGet<ModuleContent>(`/api/modules/${moduleId}`);
  } catch {
    return null;
  }
}

function LabProviderWrapper({ children, lab, initialSession }: { children: React.ReactNode; lab: Lab | null; initialSession: GetSessionResponse | null }) {
  if (!lab) return <>{children}</>;
  return (
    <LessonLabProvider initialSession={initialSession} lab={lab}>
      {children}
    </LessonLabProvider>
  );
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug, moduleId } = await params;
  const signedIn = Boolean((await cookies()).get("access_token")?.value);
  if (signedIn) {
    const course = await getCourseDetailBySlug(slug).catch(() => null);
    const current = course?.sections.flatMap((s) => s.modules).find((m) => m.id === moduleId);
    return { title: course && current ? `${current.title} · ${course.title}` : (course?.title ?? "Lesson") };
  }
  const tree = await getPublicCourseTree(slug);
  const lesson = tree?.sections.flatMap((s) => s.modules).find((m) => m.id === moduleId);
  if (!tree || !lesson) return { title: `Learn ${slug}` };
  const description = plainSummary(lesson.content_body) || tree.description || undefined;
  return { title: `${lesson.title} · ${tree.title}`, description, openGraph: { type: "article", title: lesson.title, description } };
}

export default async function ModuleLearnPage({ params, searchParams }: Props) {
  const { t, text, rich } = await getI18n();
  const { slug, moduleId } = await params;
  const { lang } = await searchParams;

  const cookieStore = await cookies();
  if (!cookieStore.get("access_token")?.value) {
    const tree = await getPublicCourseTree(slug);
    if (!tree) redirect(`${ROUTES.LOGIN}?next=${encodeURIComponent(ROUTES.courseLearnModule(slug, moduleId))}`);
    const moduleExists = tree.sections.some((s) => s.modules.some((m) => m.id === moduleId));
    if (!moduleExists) {
      // a shared link to a lesson a guest cannot see: say so and offer sign-in, not a bare 404
      return (
        <div className="empty-state flex-col gap-2 py-24">
          <Lock aria-hidden className="h-10 w-10 text-muted-foreground" />
          <h1 className="page-title">{t("This lesson is for signed-in learners")}</h1>
          <p className="text-sm text-muted-foreground">{t("You need to sign in to open this page.")}</p>
          <Link className="text-sm font-medium text-primary underline underline-offset-2" href={`${ROUTES.LOGIN}?next=${encodeURIComponent(ROUTES.courseLearnModule(slug, moduleId))}`}>
            {t("Sign in to continue")}
          </Link>
        </div>
      );
    }
    const translations = await getPublicModuleTranslations(slug, moduleId);
    return <AnonLessonPage activeLocale={pickTranslation(translations, lang)?.locale ?? null} course={tree} currentModuleId={moduleId} translations={translations} />;
  }

  const [tree, content, translations] = await Promise.all([
    getCourseDetailBySlug(slug).catch(() => null),
    getModuleContent(moduleId),
    getModuleTranslations(moduleId),
  ]);
  if (!tree) notFound();

  const allModules = tree.sections.flatMap((s) => s.modules);
  const currentIndex = allModules.findIndex((m) => m.id === moduleId);
  const currentModule = allModules[currentIndex];
  if (!currentModule) notFound();

  const isLocked = currentModule.locked === true;
  const hasVideo = !isLocked && currentModule.type === "video" && Boolean(currentModule.storage_key);
  const canComplete = !isLocked && (currentModule.type === "notes" || (currentModule.type === "system_design" && Boolean(currentModule.content_body?.trim())));
  const sidebarTree = withoutBodies(tree);
  const slimModules = sidebarTree.sections.flatMap((s) => s.modules);
  const prevModule = currentIndex > 0 ? slimModules[currentIndex - 1] : null;
  const nextModule = currentIndex < slimModules.length - 1 ? slimModules[currentIndex + 1] : null;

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

  const requiredCheckIds = originalNotes && !tree.disable_knowledge_check
    ? originalNotes.segments.flatMap((s) => (s.type === "knowledge-check" ? s.questions.map((q) => q.id) : []))
    : [];
  const firstRunnableLanguage = notes && !tree.disable_code_run
    ? notes.segments
        .flatMap((s) => (s.type === "code" ? s.variants : []))
        .find((v) => isRunnableLanguage(v.language))?.language ?? null
    : null;
  const isNotes = currentModule.type === "notes";
  const [myCourseFeedback, passedCheckIds, initialNote, initialHighlights, moduleLab, myLessonVote] = await Promise.all([
    courseComplete ? getMyFeedback("course", tree.id).catch(() => null) : null,
    requiredCheckIds.length > 0 ? getMyCheckProgress(moduleId).catch(() => []) : [],
    notes ? getMyLessonNote(moduleId).catch(() => null) : null,
    notes ? getHighlightsForSource("lesson", moduleId).catch(() => []) : [],
    isNotes ? getModuleLab(moduleId) : null,
    isEnrolled && !isLocked ? getMyFeedback("module", moduleId, "helpful").catch(() => null) : null,
  ]);

  const isLabOpen = Boolean(
    moduleLab?.initialSession && isLabSessionActive(moduleLab.initialSession.session.status),
  );
  const hasUnstartedLab = Boolean(moduleLab?.lab) && !moduleLab?.initialSession;
  const hasInlineLabMarker = Boolean(notes?.segments.some((s) => s.type === "lab-launch"));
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
  const isWideLayout = currentModule.type === "lab";

  const moduleMeta = (
    <>
      <Badge className="gap-1.5 rounded-full border-border bg-transparent px-2.5 py-1 font-mono text-sm capitalize text-muted-foreground" variant="outline">
        {text(moduleKindLabel(currentModule.type, Boolean(currentModule.lab_id)))}
      </Badge>
      {currentModule.estimated_minutes && (
        <Badge className="gap-1.5 rounded-full px-2.5 py-1 font-mono text-sm" variant="secondary">
          <Clock aria-hidden className="h-3.5 w-3.5" />{formatMinutes(currentModule.estimated_minutes, t)}
        </Badge>
      )}
      {moduleProgress?.status === "completed" && (
        <Badge className="badge-success gap-1.5 rounded-full px-2.5 py-1 font-mono text-sm" variant="outline">
          <CheckCircle2 aria-hidden className="h-3.5 w-3.5" />{t("Completed")}
        </Badge>
      )}
      {hasUnstartedLab && moduleLab?.lab && (
        <Badge className="gap-1.5 rounded-full border-border bg-transparent px-2.5 py-1 font-mono text-sm capitalize text-muted-foreground" variant="outline">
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

      <CourseSidebarRail
        key={isLabOpen ? "lab" : "nav"}
        course={sidebarTree}
        currentModuleId={moduleId}
        defaultCollapsed={isLabOpen}
        isEnrolled={isEnrolled}
        progress={progressModules}
      />

      <div className="min-w-0 flex-1">
        <CourseSidebarDrawer
          course={sidebarTree}
          currentModuleId={moduleId}
          currentModuleTitle={currentModule.title}
          isEnrolled={isEnrolled}
          progress={progressModules}
        />

        <div className="mx-auto flex max-w-7xl flex-col gap-8 py-6 lg:py-8 xl:flex-row xl:items-start xl:gap-0">
        <LabProviderWrapper initialSession={moduleLab?.initialSession ?? null} lab={moduleLab?.lab ?? null}>
          <article className={cn("w-full min-w-0 flex-1", !isWideLayout && "mx-auto max-w-3xl")}>
            <CourseTitleLink slug={slug} title={tree.title} />
            {!isWideLayout && (
              <div className="mb-2 flex items-start justify-between gap-3">
                <h1 className="page-title min-w-0 flex-1 break-words">{currentModule.title}</h1>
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

            {hasVideo && (
              <ModuleVideo
                key={moduleId}
                initialPositionSeconds={moduleProgress?.last_position_seconds}
                moduleId={moduleId}
                title={currentModule.title}
              />
            )}
            {currentModule.type === "pdf" && content?.content_url && (
              <ModulePDF
                moduleId={moduleId}
                presignedUrl={content.content_url}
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
                disableCodeRun={tree.disable_code_run}
                disableKnowledgeCheck={tree.disable_knowledge_check}
                moduleId={moduleId}
                title={currentModule.title}
              />
            )}
            {isLocked && (
              <div className="empty-state py-16">
                <Lock aria-hidden className="h-6 w-6 text-muted-foreground" />
                <p className="text-sm text-muted-foreground">
                  {currentModule.lock_reason
                    ? text(currentModule.lock_reason)
                    : prevModule
                    ? rich("Complete {lesson} to unlock this lesson.", { lesson: <Link className="font-medium text-foreground underline" href={ROUTES.courseLearnModule(slug, prevModule.id)} key="lesson">{prevModule.title}</Link> })
                    : t("This lesson is locked.")}
                </p>
              </div>
            )}
            {!isLocked && !hasVideo && !content?.content_url && currentModule.type !== "notes" && currentModule.type !== "assessment" && currentModule.type !== "lab" && currentModule.type !== "system_design" && currentModule.type !== "coding" && (
              <div className="empty-state py-16">
                <p className="text-sm text-muted-foreground">{t("Content is not available yet.")}</p>
              </div>
            )}

            {isEnrolled && !isLocked && (
              <LessonHelpfulVote
                key={moduleId}
                initialComment={myLessonVote?.comment ?? ""}
                initialHelpful={myLessonVote?.helpful ?? null}
                moduleId={moduleId}
              />
            )}

            {isEnrolled && !isLocked && (
              <p className="mt-6 text-sm text-muted-foreground">
                {t("Stuck on this lesson?")}{" "}
                <Link className="font-medium text-primary underline underline-offset-2" href={`${ROUTES.courseDiscussions(slug)}?module_id=${moduleId}`}>
                  {t("Ask or read the discussions")}
                </Link>
              </p>
            )}

            <ModuleNavFooter
              courseSlug={slug}
              nextModule={nextModule}
              prevModule={prevModule}
            />
          </article>

          {!isWideLayout && (
            <ModuleProgressRail>
              <LiveCourseProgressBar className="hidden xl:flex" moduleIds={allModules.map((m) => m.id)} progress={progressModules} />
              {firstRunnableLanguage && <LessonCompilerToggle language={firstRunnableLanguage} />}
              {(notes || canComplete) && (
                <div className="flex items-start gap-2">
                  {canComplete && (
                    <ModuleCompleteButton
                      key={moduleId}
                      className="min-w-0 flex-1"
                      courseId={tree.id}
                      initialCompleted={moduleProgress?.status === "completed"}
                      minReadSeconds={minReadSecondsFor(currentModule.estimated_minutes)}
                      moduleId={moduleId}
                    />
                  )}
                  {notes && <LessonNotes initialContent={initialNote} moduleId={moduleId} />}
                </div>
              )}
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
      </div>
    </div>
    </ModuleGateProvider>
    </CourseProgressProvider>
  );
}
