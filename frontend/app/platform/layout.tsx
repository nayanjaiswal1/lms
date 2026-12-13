import { requirePlatformStaff } from "@/lib/server/auth";
import { Sidebar } from "@/components/layout/sidebar";
import { ContentColumn } from "@/components/layout/content-column";
import { MAIN_CONTENT_ID, SkipToContent } from "@/components/layout/skip-to-content";
import { MobileNav } from "@/components/layout/mobile-nav";
import { TopBar } from "@/components/layout/top-bar";
import { TopNavBar } from "@/components/layout/top-nav-bar";

export default async function PlatformLayout({ children }: { children: React.ReactNode }) {
  const user = await requirePlatformStaff();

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
          <TopNavBar user={user} />
        </div>
        <main className="app-content focus:outline-none" id={MAIN_CONTENT_ID} tabIndex={-1}>
          <ContentColumn>{children}</ContentColumn>
        </main>
      </div>
    </div>
  );
}
