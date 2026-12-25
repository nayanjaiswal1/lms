import { getI18n } from "@/lib/server/i18n"

interface ModuleProgressRailProps {
  children?: React.ReactNode;
}

export async function ModuleProgressRail({ children }: ModuleProgressRailProps) {
  const { t } = await getI18n()
  if (!children) return null;

  return (
    <aside
      aria-label={t("On this page")}
      className="mx-auto flex w-full max-w-3xl flex-col gap-6 xl:mx-0 xl:w-80 xl:max-w-none xl:shrink-0 xl:px-6 xl:pb-8 xl:sticky-rail xl:top-8 xl:max-h-[calc(100dvh-9rem)]"
    >
      {children}
    </aside>
  );
}
