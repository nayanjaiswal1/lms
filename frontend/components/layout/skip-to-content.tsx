import { getI18n } from "@/lib/server/i18n"

export const MAIN_CONTENT_ID = "main-content";

export async function SkipToContent() {
  const { t } = await getI18n()
  return (
    <a
      className="sr-only focus:not-sr-only focus:fixed focus:start-3 focus:top-3 focus:z-toast focus:shadow-raised focus:ring-2 focus:ring-ring focus:rounded-md focus:bg-background focus:p-3"
      href={`#${MAIN_CONTENT_ID}`}
    >
      {t("Skip to content")}
    </a>
  );
}
