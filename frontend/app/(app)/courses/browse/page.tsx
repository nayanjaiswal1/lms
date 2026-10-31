import { CatalogPage } from "@/components/courses/catalog-page";
import { GuestCatalog } from "@/components/courses/guest-catalog";
import { ViewerSwitch } from "@/components/shared/viewer-switch";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Browse courses" };

export default function BrowseCoursesPage({
  searchParams,
}: {
  searchParams: Promise<Record<string, string | undefined>>;
}) {
  return (
    <ViewerSwitch
      anonymous={<GuestCatalog basePath={ROUTES.COURSES_BROWSE} searchParams={searchParams} title="Browse courses" />}
      member={<CatalogPage discovery={false} basePath={ROUTES.COURSES_BROWSE} searchParams={searchParams} title="Browse courses" />}
    />
  );
}
