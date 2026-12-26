import { CatalogPage } from "@/components/courses/catalog-page";
import { GuestCatalog } from "@/components/courses/guest-catalog";
import { ViewerSwitch } from "@/components/shared/viewer-switch";
import ROUTES from "@/lib/routes";
import { getI18n } from "@/lib/server/i18n";

export async function generateMetadata() {
  const { t } = await getI18n();
  return { title: t("Courses") };
}

type SearchParams = Promise<Record<string, string | undefined>>;

export default function CoursesPage({ searchParams }: { searchParams: SearchParams }) {
  return (
    <ViewerSwitch
      anonymous={<GuestCatalog basePath={ROUTES.COURSES} searchParams={searchParams} title="Courses" />}
      member={<CatalogPage basePath={ROUTES.COURSES} searchParams={searchParams} />}
    />
  );
}
