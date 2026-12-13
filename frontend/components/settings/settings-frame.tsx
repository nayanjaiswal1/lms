import type { ReactNode } from "react";
import { BuildVersion } from "@/components/shared/build-version";
import { SettingsDesktopNav, SettingsMobileNav } from "@/app/(app)/settings/_components/settings-nav";

export function SettingsFrame({ children }: { children: ReactNode }) {
  return (
    <div className="page-container min-h-dvh">
      <div className="py-6 lg:py-10">
        <header className="mb-6 space-y-1 lg:mb-8">
          <h1 className="page-title text-foreground">Settings</h1>
          <p className="page-description">Manage your profile, sign-in security, privacy and connected tools.</p>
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
