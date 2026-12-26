import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { CourseCard } from "@/components/courses/course-card";
import { getCourses, getWishlistIds } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";
import styles from "./wishlist.module.css";
import { getI18n } from "@/lib/server/i18n";

export async function generateMetadata() {
  const { t } = await getI18n();
  return { title: t("Wishlist") };
}

export default async function WishlistPage() {
  const { t } = await getI18n();
  const [ids, courses] = await Promise.all([getWishlistIds(), getCourses()]);
  const wanted = new Set(ids);
  const saved = courses.filter((c) => wanted.has(c.id));

  return (
    <div className="page-container">
      <PageHeader description={t("Courses you saved for later.")} title={t("Wishlist")}>
        <Button asChild variant="outline">
          <Link href={ROUTES.COURSES}>
            <ArrowLeft aria-hidden className="me-2 h-4 w-4" />
            {t("Back to courses")}
          </Link>
        </Button>
      </PageHeader>
      {saved.length === 0 ? (
        <p className="py-16 text-center text-sm text-muted-foreground">{t("Nothing saved yet. Tap the heart on a course to add it.")}</p>
      ) : (
        <div className={`grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 ${styles.grid}`}>
          {saved.map((c) => (
            <CourseCard course={c} key={c.id} wishlisted />
          ))}
        </div>
      )}
    </div>
  );
}
