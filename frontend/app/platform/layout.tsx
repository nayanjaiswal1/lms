import { redirect } from "next/navigation";
import { getCurrentUser } from "@/lib/server/auth";
import { Sidebar } from "@/components/layout/sidebar";
import { ContentColumn } from "@/components/layout/content-column";
import { MobileNav } from "@/components/layout/mobile-nav";
import { TopBar } from "@/components/layout/top-bar";
import { TopNavBar } from "@/components/layout/top-nav-bar";
import ROUTES from "@/lib/routes";

export default async function PlatformLayout({ children }: { children: React.ReactNode }) {
  const user = await getCurrentUser();
  if (!user || user.platform_role !== "super_admin") redirect(ROUTES.DASHBOARD);

  return (
    <div className="app-shell">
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
