import { notFound } from "next/navigation";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { BundleEditor } from "@/components/bundles/bundle-editor";
import { getManagedBundleBySlug, getPickableCourses } from "@/lib/server/bundles";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";


interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const bundle = await getManagedBundleBySlug((await params).slug).catch(() => null);
  return { title: bundle ? `Edit ${bundle.title}` : "Edit bundle" };
}

export default async function EditBundlePage({ params }: Props) {
  const { slug } = await params;
  const permissions = await getMyPermissions();
  if (!permissions.includes(PERMISSIONS.COURSES.CREATE)) permissionDenied();

  const [bundle, courses] = await Promise.all([getManagedBundleBySlug(slug), getPickableCourses()]);
  if (!bundle) notFound();

  return (
    <div className="page-container">
      <Breadcrumb
        items={[
          { label: "Courses", href: ROUTES.COURSES },
          { label: bundle.title, href: ROUTES.bundle(bundle.slug) },
          { label: "Edit" },
        ]}
      />
      <PageHeader title="Edit bundle" />
      <BundleEditor bundle={bundle} courses={courses} />
    </div>
  );
}
