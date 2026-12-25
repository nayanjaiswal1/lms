import { apiFetch } from "@/lib/client/api";
import { subscribeLiveEvents } from "@/lib/client/live-events";

const TYPING_VISIBLE_MS = 5_000;
const TYPING_SEND_MS = 3_000;
const REFRESH_WAIT_MS = 250;

type UnreadThreads = Readonly<Record<string, number>>;

const NONE: UnreadThreads = {};
let unread: UnreadThreads = NONE;
let stop: (() => void) | null = null;
const listeners = new Set<() => void>();

async function loadUnread() {
  const res = await apiFetch<{ threads: Record<string, number> }>("/me/threads/unread");
  if (!res) return;
  unread = res.threads;
  listeners.forEach((listener) => listener());
}

export function subscribeUnreadThreads(listener: () => void): () => void {
  listeners.add(listener);
  if (listeners.size === 1) {
    void loadUnread();
    stop = subscribeLiveEvents((event) => {
      if (event.kind === "messages" || event.kind === "sync") void loadUnread();
    });
  }
  return () => {
    listeners.delete(listener);
    if (listeners.size > 0) return;
    stop?.();
    stop = null;
  };
}

export const getUnreadThreads = (): UnreadThreads => unread;
export const getServerUnreadThreads = (): UnreadThreads => NONE;

let lastTypingSent = 0;

export function sendTyping(threadId: string) {
  if (Date.now() - lastTypingSent < TYPING_SEND_MS) return;
  lastTypingSent = Date.now();
  void apiFetch(`/me/threads/${threadId}/typing`, { method: "POST" });
}

export function createThreadStore(threadId: string, refresh: () => void) {
  let typing = false;
  let typingTimer: ReturnType<typeof setTimeout> | undefined;
  let refreshTimer: ReturnType<typeof setTimeout> | undefined;

  function markRead() {
    if (document.visibilityState === "visible") void apiFetch(`/me/threads/${threadId}/read`, { method: "POST" });
  }

  return {
    getTyping: () => typing,
    subscribe: (listener: () => void) => {
      function setTyping(next: boolean) {
        clearTimeout(typingTimer);
        if (next) typingTimer = setTimeout(() => setTyping(false), TYPING_VISIBLE_MS);
        if (typing === next) return;
        typing = next;
        listener();
      }
      const stopEvents = subscribeLiveEvents((event) => {
        if (event.thread !== threadId) return;
        if (event.kind === "typing") setTyping(true);
        if (event.kind !== "messages") return;
        setTyping(false);
        clearTimeout(refreshTimer);
        refreshTimer = setTimeout(() => {
          refresh();
          markRead();
        }, REFRESH_WAIT_MS);
      });
      document.addEventListener("visibilitychange", markRead);
      markRead();
      return () => {
        stopEvents();
        document.removeEventListener("visibilitychange", markRead);
        clearTimeout(typingTimer);
        clearTimeout(refreshTimer);
      };
    },
  };
}
