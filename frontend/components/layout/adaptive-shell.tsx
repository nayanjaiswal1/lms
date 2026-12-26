import { GuestShell } from "@/components/layout/guest-shell";
import { MobileNav } from "@/components/layout/mobile-nav";
import { PublicShell } from "@/components/layout/public-shell";
import { Sidebar } from "@/components/layout/sidebar";
import { TopBar } from "@/components/layout/top-bar";
import { TopNavBar } from "@/components/layout/top-nav-bar";
import { ContentColumn } from "@/components/layout/content-column";
import { MAIN_CONTENT_ID, SkipToContent } from "@/components/layout/skip-to-content";
import { getFeatureConfig } from "@/lib/server/features";
import { FEATURES } from "@/lib/features";
import type { AuthUser } from "@/lib/server/auth";

export async function AdaptiveShell({ user, children }: { user: AuthUser | null; children: React.ReactNode }) {
  if (!user) {
    return (
      <GuestShell publicShell={<PublicShell>{children}</PublicShell>}>
        <div className="app-shell">
          <SkipToContent />
          <main className="app-main app-content focus:outline-none" id={MAIN_CONTENT_ID} tabIndex={-1}>
            {children}
          </main>
        </div>
      </GuestShell>
    );
  }
  const { orgFeatures, entitlements } = await getFeatureConfig();
  const notebook = orgFeatures.includes(FEATURES.KNOWLEDGE_MEMORY) && entitlements.includes(FEATURES.KNOWLEDGE_MEMORY);
  return (
    <div className="app-shell">
      <SkipToContent />
      <div className="nav-side-only contents">
        <Sidebar user={user} />
      </div>
      <div className="app-main">
        <MobileNav user={user} />
        <div className="nav-side-only contents">
          <TopBar user={user} />
        </div>
        <div className="nav-top-only contents">
          <TopNavBar notebook={notebook} user={user} />
        </div>
        <main className="app-content focus:outline-none" id={MAIN_CONTENT_ID} tabIndex={-1}>
          <ContentColumn>{children}</ContentColumn>
        </main>
      </div>
    </div>
  );
}
