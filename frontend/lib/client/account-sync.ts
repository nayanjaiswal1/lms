const CHANNEL_NAME = "mindforge-account";
const ACCOUNT_META = 'meta[name="account-id"]';

export interface StaleAccount {
  name: string | null;
}

let stale: StaleAccount | null = null;
let switching: string | null = null;
let manageOpen = false;
let channel: BroadcastChannel | null = null;
const listeners = new Set<() => void>();

export function renderedAccountId(): string | null {
  return document.querySelector<HTMLMetaElement>(ACCOUNT_META)?.content || null;
}

export function markAccountStale(next: StaleAccount): void {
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
