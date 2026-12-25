import { getI18n } from "@/lib/server/i18n"

const VERSION = process.env.NEXT_PUBLIC_APP_VERSION;

export async function BuildVersion() {
  const { t } = await getI18n()
  if (!VERSION) return null;
  const release = VERSION.replace(/^v/, "").split(/[-+]/)[0];
  return (
    <p className="mt-10 truncate text-xs text-muted-foreground" title={VERSION}>
      {t("Version {number}", { number: release })}
    </p>
  );
}
