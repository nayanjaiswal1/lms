import { StatusBadge } from "@/components/shared/status-badge";
import { notFound } from "next/navigation";
import Link from "next/link";
import { Plus, Sparkles, Users, Wrench } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { getAllStudentProgress, getAttachableLabOptions, getCourseTree, getCourseDetailBySlug, type StudentProgressRow } from "@/lib/server/courses";
import { getWikiSpaces } from "@/lib/server/wiki";
import { getFeatureConfig } from "@/lib/server/features";
import { FEATURES } from "@/lib/features";
import { LessonVideoManager } from "@/components/courses/lesson-video-manager";
import { CourseArchiveButton } from "@/components/courses/course-archive-button";
import { ModuleEditor } from "@/components/courses/module-editor";
import { ModuleLabAttach } from "@/components/courses/module-lab-attach";
import { ModuleLabRequiredToggle } from "@/components/courses/module-lab-required-toggle";
import { SectionLibraryMenu } from "@/components/courses/section-library-menu";
import { CourseDocsToggle } from "@/components/courses/course-docs-toggle";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { isAIDraftingAvailable } from "@/lib/ai-drafts/server";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  const course = await getCourseDetailBySlug(slug).catch(() => undefined);
  return { title: course ? course.title : "Course" };
}

export default async function InstructorCourseDetailPage({ params }: Props) {
  const { slug } = await params;
  const [myPerms, course] = await Promise.all([
    getMyPermissions(),
    getCourseDetailBySlug(slug).catch(() => undefined),
  ]);
  if (!myPerms.includes(PERMISSIONS.COURSES.EDIT)) permissionDenied();
  if (!course) notFound();
  const id = course.id;

  const [tree, wikiSpaces, progress, labOptions, { entitlements }] = await Promise.all([
    getCourseTree(id).catch(() => null),
    getWikiSpaces().catch(() => []),
    getAllStudentProgress(id).catch(() => [] as StudentProgressRow[]),
    getAttachableLabOptions(),
    getFeatureConfig(),
  ]);
  if (!tree) notFound();
  const docsSpace = wikiSpaces.find((s) => s.course_id === id) ?? null;
  const canDraftQuestions = myPerms.includes(PERMISSIONS.ASSESSMENTS.MANAGE_QUESTIONS) && (await isAIDraftingAvailable().catch(() => false));
  const canComposeLabs = myPerms.includes(PERMISSIONS.LABAUTHOR.COMPOSE);

  const totalStudents = progress.length;
  const completed = progress.filter((r) => r.total > 0 && r.completed === r.total).length;
  const completionPct = totalStudents > 0 ? Math.round((completed / totalStudents) * 100) : 0;

  return (
    <div className="page-container">
      <Breadcrumb items={[{ label: "Teach", href: ROUTES.TEACH }, { label: tree.title }]} />

      <PageHeader
        title={tree.title}
        meta={
          <>
          {tree.status !== "published" && (
            <StatusBadge status={tree.status} />
          )}
          </>}>
        <nav aria-label="Course management" className="flex flex-wrap items-center gap-6 text-sm">
          {tree.status !== "archived" && (
            <Link className="font-semibold text-primary underline underline-offset-4" href={ROUTES.courseEditSettings(slug)}>
              Course settings
            </Link>
          )}
          <Link className="text-muted-foreground transition-colors hover:text-foreground" href={ROUTES.courseEditAnalytics(slug)}>
            View analytics
          </Link>
          <Link className="text-muted-foreground transition-colors hover:text-foreground" href={ROUTES.courseEditRevision(slug)}>
            Revision content
          </Link>
          {tree.status === "published" && (
            <Link
              className="text-muted-foreground transition-colors hover:text-foreground"
              href={ROUTES.course(tree.slug)}
              rel="noopener noreferrer"
              target="_blank"
            >
              Preview as student
            </Link>
          )}
          {entitlements.includes(FEATURES.WIKI) && (
            <CourseDocsToggle courseId={id} courseTitle={tree.title} existingSpaceSlug={docsSpace?.slug ?? null} />
          )}
          {myPerms.includes(PERMISSIONS.COURSES.DELETE) && (
            <CourseArchiveButton archived={tree.status === "archived"} courseId={id} title={tree.title} />
          )}
        </nav>
      </PageHeader>

      <div className="flex flex-col gap-8">
        {tree.sections.length === 0 ? (
          <div className="empty-state py-16">
            <p className="text-sm text-muted-foreground">No sections yet. Add the first section to build your course.</p>
          </div>
        ) : (
          <ol aria-label="Course sections" className="flex flex-col gap-6">
            {tree.sections.map((section, si) => (
              <li className="flex flex-col gap-2" key={section.id}>
                <div className="flex-between">
                  <h2 className="section-title">
                    Section {si + 1}: {section.title}
                  </h2>
                  <span className="section-label">
                    {section.modules.length} module{section.modules.length === 1 ? "" : "s"}
                  </span>
                </div>
                <div className="card-base overflow-hidden p-0">
                  {section.modules.length > 0 && (
                    <ul className="flex flex-col divide-y divide-border">
                      {section.modules.map((mod, mi) => (
                        <li className="flex flex-wrap items-center gap-3 px-6 py-3 text-sm" key={mod.id}>
                          <span className="w-6 shrink-0 font-mono text-xs text-muted-foreground">
                            {String(mi + 1).padStart(2, "0")}
                          </span>
                          <span className="min-w-0 flex-1 truncate">{mod.title}</span>
                          {mod.type === "video" && (
                            <LessonVideoManager hasVideo={Boolean(mod.storage_key)} moduleId={mod.id} moduleTitle={mod.title} />
                          )}
                          {mod.type === "lab" && mod.lab_id && (
                            <Badge className="shrink-0" variant="secondary">Linked</Badge>
                          )}
                          {mod.type === "notes" && mod.copied_from_module_id && (
                            <Badge className="shrink-0" variant="secondary">Copied from library</Badge>
                          )}
                          {mod.type === "notes" && canDraftQuestions && (
                            <Link
                              aria-label={`Draft questions from ${mod.title} with AI`}
                              className="flex items-center gap-1.5 text-xs font-bold text-primary hover:underline"
                              href={ROUTES.aiDraftForLesson(mod.id, mod.title)}
                            >
                              <Sparkles aria-hidden className="h-3.5 w-3.5" />
                              Draft questions
                            </Link>
                          )}
                          {mod.type === "notes" && (
                            <ModuleLabAttach currentLabId={mod.lab_id ?? null} moduleId={mod.id} options={labOptions} />
                          )}
                          {mod.type === "lab" && (
                            <ModuleLabRequiredToggle initialRequired={mod.lab_is_required ?? false} moduleId={mod.id} />
                          )}
                          <span className="rounded-full border border-border px-2.5 py-0.5 text-xs capitalize text-muted-foreground">
                            {mod.type}
                          </span>
                          <span className="w-10 shrink-0 text-end text-xs text-muted-foreground">
                            {mod.estimated_minutes ? `${mod.estimated_minutes}m` : "—"}
                          </span>
                        </li>
                      ))}
                    </ul>
                  )}
                  <div className="flex flex-wrap items-center gap-4 px-6 py-3">
                    <details className="flex-1">
                      <summary className="flex cursor-pointer list-none items-center gap-1.5 text-xs font-bold text-primary hover:underline [&::-webkit-details-marker]:hidden">
                        <Plus aria-hidden className="h-3.5 w-3.5" />
                        Add module
                      </summary>
                      <div className="mt-3 rounded-lg border border-border p-4">
                        <ModuleEditor courseId={id} sectionId={section.id} />
                      </div>
                    </details>
                    <SectionLibraryMenu sectionId={section.id} />
                    {canComposeLabs && (
                      <Link
                        className="flex items-center gap-1.5 text-xs font-bold text-primary hover:underline"
                        href={ROUTES.labBuilderNew(id, section.id)}
                      >
                        <Wrench aria-hidden className="h-3.5 w-3.5" />
                        Create debug lab here
                      </Link>
                    )}
                  </div>
                </div>
              </li>
            ))}
          </ol>
        )}

        <div className="card-raised flex flex-col gap-4 bg-foreground text-background sm:flex-row sm:items-center sm:justify-between">
          <div className="flex flex-col gap-1">
            <div className="flex items-center gap-2 text-sm font-semibold">
              <Users aria-hidden className="h-4 w-4" />
              Student progress overview
            </div>
            <p className="text-sm text-background/70">
              {totalStudents > 0
                ? `${totalStudents} student${totalStudents === 1 ? "" : "s"} enrolled · ${completionPct}% have completed the course.`
                : "No students have enrolled yet."}
            </p>
          </div>
          <Button asChild size="sm" variant="secondary">
            <Link href={ROUTES.courseEditAnalytics(slug)}>View full analytics</Link>
          </Button>
        </div>
      </div>
    </div>
  );
}
