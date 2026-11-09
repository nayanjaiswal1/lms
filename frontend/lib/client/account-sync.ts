// Cross-tab account sync. One account is active per browser, so a switch in one
// tab leaves every other tab rendered for the previous account. The switching
// tab broadcasts; other tabs (and any API call answered 409 by the backend's
// X-Account-Id check) flag themselves stale and show a blocking reload screen.

const CHANNEL_NAME = "mindforge-account";
const ACCOUNT_META = 'meta[name="account-id"]';

export interface StaleAccount {
  /** Name of the account now active, when known (a 409 does not say). */
  name: string | null;
}

let stale: StaleAccount | null = null;
/** Name of the account a switch is in flight to; the overlay stays up until the page unloads. */
let switching: string | null = null;
/** Manage-accounts dialog; its trigger lives in a menu that unmounts on select, so the open flag lives here. */
let manageOpen = false;
let channel: BroadcastChannel | null = null;
const listeners = new Set<() => void>();

/** The account this page was rendered for (see AccountSyncGuard). */
export function renderedAccountId(): string | null {
  return document.querySelector<HTMLMetaElement>(ACCOUNT_META)?.content || null;
}

export function markAccountStale(next: StaleAccount): void {
  // The tab doing the switch is about to navigate; its own broadcast (same-context channels
  // hear each other) or a 409 from an in-flight call must not pop the reload dialog over the overlay.
  if (switching !== null) return;
  stale = next;
  listeners.forEach((l) => l());
}

export function beginAccountSwitch(name: string): void {
  switching = name;
  listeners.forEach((l) => l());
}

export function endAccountSwitch(): void {
  switching = null;
  listeners.forEach((l) => l());
}

export function setManageAccountsOpen(open: boolean): void {
  manageOpen = open;
  listeners.forEach((l) => l());
}

export function manageAccountsOpenSnapshot(): boolean {
  return manageOpen;
}

export function switchingSnapshot(): string | null {
  return switching;
}

export function announceAccountSwitch(userId: string, name: string): void {
  const sender = new BroadcastChannel(CHANNEL_NAME);
  sender.postMessage({ userId, name });
  sender.close();
}

export function subscribeAccountSync(listener: () => void): () => void {
  listeners.add(listener);
  if (!channel) {
    channel = new BroadcastChannel(CHANNEL_NAME);
    channel.onmessage = (e: MessageEvent<{ userId?: string; name?: string }>) => {
      const { userId, name } = e.data ?? {};
      if (userId && userId !== renderedAccountId()) markAccountStale({ name: name ?? null });
    };
  }
  return () => {
    listeners.delete(listener);
    if (listeners.size === 0) {
      channel?.close();
      channel = null;
    }
  };
}

export function staleAccountSnapshot(): StaleAccount | null {
  return stale;
}
