import "server-only"
import ROUTES from "@/lib/routes"
import { ACCESS } from "@/lib/auth/permission-codes"
import { getCourseTree } from "@/lib/server/courses"
import { getMyPermissions } from "@/lib/server/permissions"
import { apiGet } from "@/lib/server/api"

export interface ResultOrigin {
  href: string
  label: string
}

export async function getResultOrigin(moduleId: string | null | undefined): Promise<ResultOrigin> {
  if (moduleId) {
    const { module } = await apiGet<{ module: { course_id: string } }>(`/api/modules/${moduleId}`)
    const course = await getCourseTree(module.course_id)
    return { href: ROUTES.courseLearnModule(course.slug, moduleId), label: course.title }
  }
  const held = await getMyPermissions()
  if (ACCESS.LABS.some((c) => held.includes(c))) return { href: ROUTES.LABS_CATALOG, label: "Labs" }
  return { href: ROUTES.DASHBOARD, label: "Dashboard" }
}
