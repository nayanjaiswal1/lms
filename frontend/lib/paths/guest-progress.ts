import {
  mergeDone,
  parseProgressFragment,
  refsAt,
  todayRange,
  type ProgressLink,
} from "@/lib/paths/progress-link";

// A signed-out visitor's progress on a public path: kept in this browser only, as a set of item refs
// (`topic_tag`s), under `mf:guest:v1:<kind>:<ref>`. Community counts are anonymous: the server only learns a
// signed random id and, when it changes, the visitor's progress percent on the path.

const DAY = 86_400_000;
const FORGET_AFTER = 365 * DAY;
const HEARTBEAT = 7 * DAY;
const PING_DELAY_MS = 2000;
const ID_KEY = "mf:guest:id:v1";

interface Stored {
  v: 1;
  done: string[];
  start: string | null;
  perDay: number | null;
  seen: number;
  sentPercent?: number;
  sentAt: number;
}

export interface GuestState {
  done: ReadonlySet<string>;
  start: string | null;
  perDay: number | null;
  /** False when the browser blocks storage: ticks work for this visit but will not be remembered. */
  persisted: boolean;
  /** A valid link from the address bar, waiting for the visitor to confirm or dismiss it. */
  pendingLink: { refs: string[]; link: ProgressLink } | null;
  linkError: string | null;
  /** Today's planned items (1-based, inclusive), when the visitor has a plan. */
  today: { from: number; to: number } | null;
}

const EMPTY: GuestState = {
  done: new Set(),
  start: null,
  perDay: null,
  persisted: true,
  pendingLink: null,
  linkError: null,
  today: null,
};

/** Progress as a whole percent, rounded down so only a finished path is 100; the backend derives the bucket from it. */
export function percentOf(done: number, total: number): number {
  if (total <= 0 || done <= 0) return 0;
  return Math.min(100, Math.floor((done * 100) / total));
}

function storageKey(kind: string, ref: string): string {
  return `mf:guest:v1:${kind}:${ref}`;
}

function read<T>(key: string): T | null {
  try {
    const raw = localStorage.getItem(key);
    return raw ? (JSON.parse(raw) as T) : null;
  } catch {
    return null;
  }
}

function write(key: string, value: unknown): boolean {
  try {
    localStorage.setItem(key, JSON.stringify(value));
    return true;
  } catch {
    return false;
  }
}

function remove(key: string): void {
  try {
    localStorage.removeItem(key);
  } catch {
    // storage blocked: nothing to remove
  }
}

function loadStored(kind: string, ref: string, now: number): Stored | null {
  const s = read<Stored>(storageKey(kind, ref));
  if (!s || s.v !== 1 || !Array.isArray(s.done)) return null;
  if (now - s.seen > FORGET_AFTER) {
    remove(storageKey(kind, ref));
    return null;
  }
  return s;
}

/** Every other path of this kind that has stored progress in this browser (its key and stored state). */
function otherStored(kind: string, ref: string): { key: string; stored: Stored }[] {
  const own = storageKey(kind, ref);
  const prefix = `mf:guest:v1:${kind}:`;
  const out: { key: string; stored: Stored }[] = [];
  try {
    for (let i = 0; i < localStorage.length; i++) {
      const key = localStorage.key(i);
      if (!key || !key.startsWith(prefix) || key === own || key.endsWith(":probe")) continue;
      const stored = read<Stored>(key);
      if (stored && stored.v === 1 && Array.isArray(stored.done)) out.push({ key, stored });
    }
  } catch {
    // storage blocked: nothing shared
  }
  return out;
}

/** The anonymous id this browser was issued, if any (also sent when its progress is imported into an account). */
export function readGuestId(): string | null {
  const s = read<{ id: string; at: number }>(ID_KEY);
  if (!s || typeof s.id !== "string") return null;
  if (Date.now() - s.at > FORGET_AFTER) {
    remove(ID_KEY);
    return null;
  }
  return s.id;
}

/** Refs this browser has marked done on a path, limited to refs that still belong to it. */
export function readGuestDone(kind: string, ref: string, refs: string[]): string[] {
  const known = new Set(refs);
  return (loadStored(kind, ref, Date.now())?.done ?? []).filter((r) => known.has(r));
}

/** Forget this browser's progress on a path and the anonymous id, after it was imported into an account. */
export function clearGuest(kind: string, ref: string): void {
  remove(storageKey(kind, ref));
  remove(ID_KEY);
}

/** POST to a public presence endpoint with this browser's anonymous id; the issued id is kept. Null when it failed. */
async function postPresence<T extends { id?: string }>(url: string, payload: Record<string, unknown>): Promise<T | null> {
  const post = (id: string | null) =>
    fetch(url, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ ...payload, ...(id ? { id } : {}) }) });
  try {
    let res = await post(readGuestId());
    if (res.status === 400) {
      // the stored id is not one this server signed (key rotated, or tampered with): drop it and get a fresh one
      remove(ID_KEY);
      res = await post(null);
    }
    if (!res.ok) return null;
    const data = ((await res.json()) as { data?: T }).data ?? ({} as T);
    if (data.id) write(ID_KEY, { id: data.id, at: Date.now() });
    return data;
  } catch {
    return null;
  }
}

async function sendPing(kind: string, ref: string, percent: number | null): Promise<boolean> {
  return (await postPresence("/api/public/presence", { kind, ref, ...(percent === null ? {} : { percent }) })) !== null;
}

/** One heartbeat on a public path: how many people are viewing it now, or null when it can't be told. */
export async function pingOnline(kind: string, ref: string): Promise<number | null> {
  return (await postPresence<{ online: number; id?: string }>("/api/public/presence/online", { kind, ref }))?.online ?? null;
}

/**
 * One public path's guest progress, as an external store for `useSyncExternalStore`. It loads from this
 * browser on first subscribe (the server render sees an empty state), saves on every change, and reports to
 * the community stats at most once per page load plus once, debounced, after the progress percent changes;
 * `refs` are the path's items in order.
 */
export class GuestStore {
  private state: GuestState = EMPTY;
  private listeners = new Set<() => void>();
  private started = false;
  private timer: ReturnType<typeof setTimeout> | null = null;

  constructor(
    private readonly kind: string,
    private readonly ref: string,
    private readonly refs: string[],
  ) {}

  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    if (!this.started) {
      this.started = true;
      this.load();
    }
    return () => this.listeners.delete(listener);
  };

  getSnapshot = (): GuestState => this.state;
  getServerSnapshot = (): GuestState => EMPTY;

  private set(next: Partial<GuestState>): void {
    const s = { ...this.state, ...next };
    // computed here, not in render: the clock is impure
    this.state = { ...s, today: s.start && s.perDay ? todayRange(s.start, s.perDay, this.refs.length, new Date()) : null };
    this.listeners.forEach((l) => l());
  }

  private load(): void {
    const now = Date.now();
    const known = new Set(this.refs);
    const stored = loadStored(this.kind, this.ref, now);
    const next: Partial<GuestState> = {
      // a problem ticked on any other sheet in this browser counts here too, like the account's shared progress
      done: new Set(
        [...(stored?.done ?? []), ...otherStored(this.kind, this.ref).flatMap((o) => o.stored.done)].filter((r) => known.has(r)),
      ),
      start: stored?.start ?? null,
      perDay: stored?.perDay ?? null,
      persisted: write(`${storageKey(this.kind, this.ref)}:probe`, 1),
    };
    remove(`${storageKey(this.kind, this.ref)}:probe`);
    if (window.location.hash.length > 1) {
      const parsed = parseProgressFragment(window.location.hash, this.refs.length);
      if (parsed.ok) next.pendingLink = { refs: refsAt(parsed.link.positions, this.refs), link: parsed.link };
      else next.linkError = parsed.error;
    }
    this.set(next);
    void this.ping(stored);
  }

  private persist(sent?: { percent: number; at: number }): void {
    const old = loadStored(this.kind, this.ref, Date.now());
    const s = this.state;
    const ok = write(storageKey(this.kind, this.ref), {
      v: 1,
      done: [...s.done],
      start: s.start,
      perDay: s.perDay,
      seen: Date.now(),
      sentPercent: sent?.percent ?? old?.sentPercent ?? 0,
      sentAt: sent?.at ?? old?.sentAt ?? 0,
    } satisfies Stored);
    if (ok !== s.persisted) this.state = { ...s, persisted: ok };
  }

  /** Marks one item done or not done; a no-op when it already is. */
  setDone(ref: string, done: boolean): void {
    if (this.state.done.has(ref) !== done) this.toggle(ref);
  }

  toggle(ref: string): void {
    const done = new Set(this.state.done);
    if (done.delete(ref)) this.forgetElsewhere(ref);
    else done.add(ref);
    this.commit({ done });
  }

  /** Unticking must stick: drop the ref from the other sheets' saved progress, or it would come back on reload. */
  private forgetElsewhere(ref: string): void {
    for (const { key, stored } of otherStored(this.kind, this.ref)) {
      if (stored.done.includes(ref)) write(key, { ...stored, done: stored.done.filter((r) => r !== ref) });
    }
  }

  /** Apply the waiting link: a union with what is already done, plus its plan. Never removes anything. */
  applyLink(): void {
    const pending = this.state.pendingLink;
    if (!pending) return;
    this.dismissLink({
      done: mergeDone(this.state.done, pending.refs),
      start: pending.link.start ?? this.state.start,
      perDay: pending.link.start ? pending.link.perDay : this.state.perDay,
    });
  }

  /** Close the link prompt (and drop the fragment from the address bar), optionally with changes to keep. */
  dismissLink(changes: Partial<GuestState> = {}): void {
    window.history.replaceState(null, "", window.location.pathname + window.location.search);
    this.commit({ ...changes, pendingLink: null, linkError: null });
  }

  private commit(changes: Partial<GuestState>): void {
    this.state = { ...this.state, ...changes };
    this.persist();
    this.set({});
    if (this.timer) clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.ping(loadStored(this.kind, this.ref, Date.now())), PING_DELAY_MS);
  }

  private async ping(stored: Stored | null): Promise<void> {
    const percent = percentOf(this.state.done.size, this.refs.length);
    const now = Date.now();
    const due = percent !== (stored?.sentPercent ?? 0) || (percent > 0 && now - (stored?.sentAt ?? 0) > HEARTBEAT);
    const ok = await sendPing(this.kind, this.ref, due ? percent : null);
    if (ok && due) this.persist({ percent, at: now });
  }
}
