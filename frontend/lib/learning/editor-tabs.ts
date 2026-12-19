export interface EditorTab {
  href: string;
  title: string;
}

const KEY = "mf-editor-tabs";
const MAX_TABS = 12;
const NONE: EditorTab[] = [];
const listeners = new Set<() => void>();
let cache: EditorTab[] | null = null;

const read = (): EditorTab[] => (cache ??= JSON.parse(sessionStorage.getItem(KEY) ?? "[]"));

function write(tabs: EditorTab[]) {
  cache = tabs;
  sessionStorage.setItem(KEY, JSON.stringify(tabs));
  listeners.forEach((l) => l());
}

export const subscribeTabs = (cb: () => void) => {
  listeners.add(cb);
  return () => listeners.delete(cb);
};
export const tabsSnapshot = read;
export const serverTabs = () => NONE;

export function openTab(tab: EditorTab) {
  const tabs = read();
  const found = tabs.find((t) => t.href === tab.href);
  if (found?.title === tab.title) return;
  write(found ? tabs.map((t) => (t.href === tab.href ? tab : t)) : [...tabs, tab].slice(-MAX_TABS));
}

export function closeTab(href: string) {
  write(read().filter((t) => t.href !== href));
}
