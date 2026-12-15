import { ALL_NAV_ITEMS, type NavGroup } from "@/lib/nav";
import ROUTES from "@/lib/routes";

type Item = NavGroup["items"][number];

export interface StripMenu {
  label: string;
  sections: NavGroup[];
}

export interface NavStrip {
  pinned: Item[];
  menus: StripMenu[];
  links: Item[];
  learn: StripMenu | null;
}

interface StripInput {
  main: NavGroup[];
  learn: NavGroup[];
  platform: NavGroup[];
}

const PINNED_HREFS: readonly string[] = [ROUTES.DASHBOARD, ROUTES.COURSES, ROUTES.PATHS];
const OFF_STRIP = new Set<string>([ROUTES.GROUPS, ROUTES.USERS, ROUTES.TEACH, ROUTES.LEARN]);
const LEARN_GROUP_LABEL = "Learn";
const PLATFORM_MENU_LABEL = "Platform";
const MORE_LABEL = "More";
const MAX_LINKS = 3;

const items = (groups: NavGroup[]) => groups.flatMap((g) => g.items);
const pinnedFrom = (pool: Item[]) => PINNED_HREFS.flatMap((href) => pool.filter((i) => i.href === href).slice(0, 1));

export function buildNavStrip({ main, learn, platform }: StripInput): NavStrip {
  const pool = [...items(main), ...items(learn)];
  const candidates = pinnedFrom(pool);
  const pinnedHrefs = new Set(candidates.map((i) => i.href));
  // An item the Learn menu already lists is not pinned beside it as well.
  const inLearn = new Set(items(learn).map((i) => i.href));
  const pinned = candidates.filter((i) => !inLearn.has(i.href));

  const menus: StripMenu[] = [];
  const links: Item[] = [];
  const everyday: Item[] = [];
  for (const group of main) {
    const rest = group.items.filter((i) => !pinnedHrefs.has(i.href) && !OFF_STRIP.has(i.href));
    if (!group.label || group.label === LEARN_GROUP_LABEL) everyday.push(...rest);
    else if (rest.length > 1) menus.push({ label: group.label, sections: [{ ...group, items: rest }] });
    else links.push(...rest);
  }

  let learnMenu: StripMenu | null = null;
  if (learn.length > 0) {
    const listed = new Set(items(learn).map((i) => i.href));
    const more = everyday.filter((i) => !listed.has(i.href));
    learnMenu = { label: ALL_NAV_ITEMS.learn_hub.label, sections: more.length > 0 ? [...learn, { label: MORE_LABEL, items: more }] : learn };
    menus.unshift(learnMenu);
  } else {
    links.unshift(...everyday);
  }

  if (platform.length > 0) menus.push({ label: PLATFORM_MENU_LABEL, sections: platform });

  const overflow = links.length > MAX_LINKS + 1 ? links.splice(MAX_LINKS) : [];
  if (overflow.length > 0) menus.push({ label: MORE_LABEL, sections: [{ items: overflow }] });

  return { pinned, menus, links, learn: learnMenu };
}

export function primaryNavItems(main: NavGroup[], learn: NavGroup[]): Item[] {
  // The bottom bar has no Learn menu to open, so it keeps every pinned shortcut.
  const pinned = pinnedFrom([...items(main), ...items(learn)]);
  const rest = items(main).filter((i) => !i.hideFromBottomNav);
  const ordered = [...pinned, ...rest.filter((i) => i.href === ROUTES.LEARN), ...rest];
  return ordered.filter((item, i) => ordered.findIndex((o) => o.href === item.href) === i);
}
