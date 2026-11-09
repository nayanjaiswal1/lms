// One look for every clickable piece of the top bar (menus, links and breadcrumb crumbs), so they read as a
// single toolbox. Selected = neutral ink tint (never the accent: navigation stays put when the accent changes); hover/focus = neutral accent, so the two never look alike.
export const NAV_PILL = "flex items-center gap-1.5 whitespace-nowrap rounded-md px-3 py-1.5 text-sm transition-colors";
export const NAV_PILL_IDLE = "text-muted-foreground hover:bg-accent hover:text-foreground";
export const NAV_PILL_SELECTED = "bg-foreground/10 font-medium text-foreground";
