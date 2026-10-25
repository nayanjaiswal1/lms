import { headers } from "next/headers";
import { MobileNav } from "@/components/layout/mobile-nav";
import { PublicShell } from "@/components/layout/public-shell";
import { Sidebar } from "@/components/layout/sidebar";
import { TopBar } from "@/components/layout/top-bar";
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
      <Sidebar user={user} />
      <div className="app-main">
        <MobileNav user={user} />
        <TopBar />
        <main className="app-content">{children}</main>
      </div>
    </div>
  );
}
