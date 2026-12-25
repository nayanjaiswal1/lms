"use client";

import { HoverPrefetchLink } from "@/components/layout/hover-prefetch-link";
import { usePathname } from "next/navigation";
import { AccessGate } from "@/components/shared/access-gate";
import { NavLinkHint } from "@/components/layout/nav-link-hint";
import { LEARN_HUB_GROUPS, useVisibleNavGroups, withPlatformGroups } from "@/lib/nav";
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";
import { useI18n } from "@/lib/i18n/context";

interface Props {
  onNavigate?: () => void;
  collapsed?: boolean;
  user?: AuthUser | null;
  drawer?: boolean;
}

export function SidebarNavContent({ onNavigate, collapsed = false, user, drawer = false }: Props) {
  const { text } = useI18n();
  const groups = useVisibleNavGroups();
  const learnGroups = useVisibleNavGroups(LEARN_HUB_GROUPS);
  const pathname = usePathname();

  const visibleGroups = withPlatformGroups(drawer ? [groups[0], ...learnGroups, ...groups.slice(1)].filter(Boolean) : groups, user);

  return (
    <div className="flex flex-col gap-6 flex-1 min-h-0 overflow-y-auto px-3 py-6 me-1">
      {visibleGroups.map((group, i) => (
        <div className="flex flex-col gap-1" key={group.label ?? `group-${i}`}>
          {group.label && !collapsed && (
            <p className="px-3 text-xs font-semibold text-muted-foreground uppercase tracking-widest mb-1">
              {text(group.label)}
            </p>
          )}
          {group.items.map((item) => {
            const isActive = item.exact
              ? pathname === item.href
              : pathname.startsWith(item.href);

            const link = (
              <HoverPrefetchLink
                aria-current={isActive ? "page" : undefined}
                aria-label={collapsed ? text(item.label) : undefined}
                className={cn(
                  "flex items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors",
                  drawer && "min-h-11",
                  collapsed && "justify-center px-0",
                  item.feature && !collapsed && "flex-1 min-w-0",
                  isActive
                    ? "bg-accent text-accent-foreground font-medium"
                    : "text-sidebar-foreground hover:bg-accent/60 hover:text-accent-foreground",
                )}
                href={item.href}
                key={item.href}
                title={collapsed ? text(item.label) : undefined}
                onClick={onNavigate}
              >
                <span className="relative inline-flex shrink-0">
                  <item.icon aria-hidden className="h-4 w-4 scale-90" />
                  {collapsed && <NavLinkHint className="absolute -end-0.5 -top-0.5" />}
                </span>
                {!collapsed && (
                  <>
                    {text(item.label)}
                    <NavLinkHint className="ms-auto" />
                  </>
                )}
              </HoverPrefetchLink>
            );

            if (!item.feature) return link;

            return (
              <AccessGate collapsed={collapsed} feature={item.feature} key={item.href} mode={item.mode ?? "badge"}>
                {link}
              </AccessGate>
            );
          })}
        </div>
      ))}
    </div>
  );
}
