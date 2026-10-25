import { headers } from "next/headers";
import { MobileNav } from "@/components/layout/mobile-nav";
import { PublicShell } from "@/components/layout/public-shell";
import { Sidebar } from "@/components/layout/sidebar";
import { TopBar } from "@/components/layout/top-bar";
import { TopNavBar } from "@/components/layout/top-nav-bar";
import { ContentColumn } from "@/components/layout/content-column";
import { GUEST_SHELL_HEADER } from "@/lib/constants";
import type { AuthUser } from "@/lib/server/auth";

/**
 * The page frame for the viewer: the app shell (sidebar, header, bottom nav) when signed in, the slim public
 * shell on a route the proxy opened to anonymous visitors (lib/public-view.ts). Layouts use this; pages never
 * pick a shell themselves.
 */
export async function AdaptiveShell({ user, children }: { user: AuthUser | null; children: React.ReactNode }) {
  if (!user && (await headers()).get(GUEST_SHELL_HEADER)) return <PublicShell>{children}</PublicShell>;
  return (
    <div className="app-shell">
      {/* Sidebar or top-bar navigation: both render, the account preference (data-nav on <html>) shows one */}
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
