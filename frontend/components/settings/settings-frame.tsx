import type { ReactNode } from "react";
import { BuildVersion } from "@/components/shared/build-version";
import { SettingsDesktopNav, SettingsMobileNav } from "@/app/(app)/settings/_components/settings-nav";
import { getI18n } from "@/lib/server/i18n";

export async function SettingsFrame({ children }: { children: ReactNode }) {
  const { t } = await getI18n();
  return (
    <div className="page-container min-h-dvh">
      <div className="pb-6 lg:pb-10">
        <header className="mb-6 space-y-1 lg:mb-8">
          <h1 className="page-title text-foreground">{t("Settings")}</h1>
          <p className="page-description">{t("Manage your profile, sign-in security, privacy and connected tools.")}</p>
        </header>

        <SettingsMobileNav />

        <div className="lg:flex lg:items-start lg:gap-10">
          <SettingsDesktopNav />

          <div className="min-w-0 flex-1">{children}</div>
        </div>

        <BuildVersion />
      </div>
    </div>
  );
}
