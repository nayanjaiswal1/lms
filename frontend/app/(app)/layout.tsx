import { getCurrentUser } from "@/lib/server/auth";
import { Sidebar } from "@/components/layout/sidebar";
import { TopBar } from "@/components/layout/top-bar";
import { TopNavBar } from "@/components/layout/top-nav-bar";
import { ContentColumn } from "@/components/layout/content-column";
import { MobileNav } from "@/components/layout/mobile-nav";
import { AnonProgressMigrator } from "@/components/courses/anon-progress-migrator";

export default async function AppLayout({ children }: { children: React.ReactNode }) {
  const user = await getCurrentUser();
  return (
    <div className="app-shell">
      <AnonProgressMigrator user={user} />
      <div className="nav-side-only contents">
        <Sidebar user={user} />
      </div>
      <div className="app-main">
        <MobileNav user={user} />
        <div className="nav-side-only contents">
          <TopBar />
        </div>
        <div className="nav-top-only contents">
          <TopNavBar user={user} />
        </div>
        <main className="app-content">
          <ContentColumn>{children}</ContentColumn>
        </main>
      </div>
    </div>
  );
}
