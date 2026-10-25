import { appendOp, type ProgressOp, type ProgressUpdate } from "@/lib/paths/progress-ops";
import type { PathItem } from "@/lib/server/paths";

/** Sends one batch of updates; resolves with whether the server saved them all. */
export type SendBatch = (updates: ProgressUpdate[]) => Promise<{ ok: boolean; error?: string; items?: PathItem[] }>;

interface SaveQueueOptions {
  /** Quiet time after the last change before the batch is sent. */
  delayMs?: number;
  /** The longest the first change waits, however busy the user keeps the queue. */
  maxWaitMs?: number;
  /** A batch was rejected: its changes (and anything queued after) are dropped. */
  onError?: (message: string) => void;
  /** How long the server's answer to a save stays on screen while the refreshed page data is on its way. */
  confirmedMs?: number;
}

const NONE: readonly ProgressOp[] = Object.freeze([]);

/**
 * Collects a user's progress changes and saves them together: one request per burst instead of one per click.
 * Changes wait `delayMs` of quiet (at most `maxWaitMs`), then go out as a single batch, oldest first.
 *
 * It is also a store for `useSyncExternalStore`: `opsFor(topic)` is what is still on its way for a problem
 * (sent but not yet confirmed, then queued), so the page can show the result before the save lands, and
 * `confirmedFor(topic)` is the server's answer to the last save, kept on screen for a moment so the view never
 * steps back to the old values in the gap before the refreshed page data arrives (that gap was the flicker).
 * The global listeners (hide the tab, close it) only exist while something is subscribed.
 */
export class SaveQueue {
  private pending = new Map<string, ProgressOp[]>();
  private inflight = new Map<string, ProgressOp[]>();
  private confirmed = new Map<string, PathItem>();
  private listeners = new Set<() => void>();
  private cache = new Map<string, readonly ProgressOp[]>();
  private version = 0;
  private timer: ReturnType<typeof setTimeout> | null = null;
  private firstAt: number | null = null;
  private sending: Promise<void> | null = null;
  private readonly delayMs: number;
  private readonly maxWaitMs: number;
  private readonly confirmedMs: number;

  constructor(
    private readonly send: SendBatch,
    private readonly options: SaveQueueOptions = {},
  ) {
    this.delayMs = options.delayMs ?? 500;
    this.maxWaitMs = options.maxWaitMs ?? 3000;
    this.confirmedMs = options.confirmedMs ?? 4000;
  }

  /** `useSyncExternalStore` subscribe: also arms the tab-hide and unload handlers while anyone is listening. */
  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    if (this.listeners.size === 1) this.attachGlobals();
    return () => {
      this.listeners.delete(listener);
      if (this.listeners.size === 0) {
        this.detachGlobals();
        void this.flush(); // leaving the page: send whatever is still waiting
      }
    };
  };

  /** Changes whenever any queued or in-flight change does. */
  getVersion = (): number => this.version;

  /** What is still on its way for one problem; the same array until that problem's changes change. */
  opsFor = (topicTag: string): readonly ProgressOp[] => {
    const cached = this.cache.get(topicTag);
    if (cached) return cached;
    const ops = [...(this.inflight.get(topicTag) ?? NONE), ...(this.pending.get(topicTag) ?? NONE)];
    const value = ops.length === 0 ? NONE : ops;
    this.cache.set(topicTag, value);
    return value;
  };

  /** The server's answer to the latest save of a problem, for a few seconds after it; undefined otherwise. */
  confirmedFor = (topicTag: string): PathItem | undefined => this.confirmed.get(topicTag);

  /** Drops the server's recent answers, so fresh page data (after a sheet reset) shows at once. */
  forget(): void {
    this.confirmed.clear();
    this.changed();
  }

  hasPending(): boolean {
    return this.pending.size > 0 || this.inflight.size > 0;
  }

  enqueue(topicTag: string, op: ProgressOp): void {
    this.pending.set(topicTag, appendOp(this.pending.get(topicTag) ?? [], op));
    this.changed();
    this.firstAt ??= Date.now();
    this.arm();
  }

  /** Sends everything queued now; resolves when it and any batch already on its way are settled. */
  flush(): Promise<void> {
    this.disarm();
    if (this.sending) return this.sending;
    this.sending = this.drain().finally(() => {
      this.sending = null;
    });
    return this.sending;
  }

  private async drain(): Promise<void> {
    while (this.pending.size > 0) {
      const batch = this.pending;
      this.pending = new Map();
      this.inflight = batch;
      this.firstAt = null;
      this.changed();
      const updates: ProgressUpdate[] = [...batch].map(([topic_tag, ops]) => ({ topic_tag, ops }));
      let result: { ok: boolean; error?: string; items?: PathItem[] };
      try {
        result = await this.send(updates);
      } catch {
        result = { ok: false, error: "Couldn't reach the server. Your last changes were not saved." };
      }
      this.inflight = new Map();
      if (!result.ok) {
        // Later changes were made on top of the rejected ones, so they go too; the page shows the saved state again.
        this.pending = new Map();
        this.firstAt = null;
        this.confirmed.clear();
        this.changed();
        this.options.onError?.(result.error ?? "Couldn't save your changes.");
        return;
      }
      this.confirm(result.items ?? []);
    }
  }

  // Keep the server's answer on screen until the refreshed page data has had time to arrive, then let it go.
  private confirm(items: PathItem[]): void {
    for (const item of items) this.confirmed.set(item.topic_tag, item);
    this.changed();
    if (items.length === 0) return;
    const tags = items.map((i) => i.topic_tag);
    const answered = new Map(items.map((i) => [i.topic_tag, i]));
    setTimeout(() => {
      let dropped = false;
      for (const tag of tags) {
        // a newer save has replaced it: that one's own timer will clear it
        if (this.confirmed.get(tag) === answered.get(tag)) dropped = this.confirmed.delete(tag) || dropped;
      }
      if (dropped) this.changed();
    }, this.confirmedMs);
  }

  private arm(): void {
    this.disarm();
    const waited = Date.now() - (this.firstAt ?? Date.now());
    this.timer = setTimeout(() => void this.flush(), Math.max(0, Math.min(this.delayMs, this.maxWaitMs - waited)));
  }

  private disarm(): void {
    if (this.timer) clearTimeout(this.timer);
    this.timer = null;
  }

  private changed(): void {
    this.version += 1;
    this.cache.clear();
    for (const listener of this.listeners) listener();
  }

  // A hidden tab may never get another chance to save; closing with changes unsaved asks first.
  private onHide = () => {
    if (document.visibilityState === "hidden") void this.flush();
  };
  private onUnload = (e: BeforeUnloadEvent) => {
    if (!this.hasPending()) return;
    void this.flush();
    e.preventDefault();
  };

  private attachGlobals(): void {
    if (typeof document === "undefined") return;
    document.addEventListener("visibilitychange", this.onHide);
    window.addEventListener("beforeunload", this.onUnload);
  }

  private detachGlobals(): void {
    if (typeof document === "undefined") return;
    document.removeEventListener("visibilitychange", this.onHide);
    window.removeEventListener("beforeunload", this.onUnload);
  }
}
