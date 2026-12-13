import { appendOp, type ProgressOp, type ProgressUpdate } from "@/lib/paths/progress-ops";
import type { PathItem } from "@/lib/server/paths";

export type SendBatch = (updates: ProgressUpdate[]) => Promise<{ ok: boolean; error?: string; items?: PathItem[] }>;

interface SaveQueueOptions {
  delayMs?: number;
  maxWaitMs?: number;
  onError?: (message: string) => void;
  confirmedMs?: number;
}

const NONE: readonly ProgressOp[] = Object.freeze([]);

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

  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    if (this.listeners.size === 1) this.attachGlobals();
    return () => {
      this.listeners.delete(listener);
      if (this.listeners.size === 0) {
        this.detachGlobals();
        void this.flush();
      }
    };
  };

  getVersion = (): number => this.version;

  opsFor = (topicTag: string): readonly ProgressOp[] => {
    const cached = this.cache.get(topicTag);
    if (cached) return cached;
    const ops = [...(this.inflight.get(topicTag) ?? NONE), ...(this.pending.get(topicTag) ?? NONE)];
    const value = ops.length === 0 ? NONE : ops;
    this.cache.set(topicTag, value);
    return value;
  };

  confirmedFor = (topicTag: string): PathItem | undefined => this.confirmed.get(topicTag);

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

  private confirm(items: PathItem[]): void {
    for (const item of items) this.confirmed.set(item.topic_tag, item);
    this.changed();
    if (items.length === 0) return;
    const tags = items.map((i) => i.topic_tag);
    const answered = new Map(items.map((i) => [i.topic_tag, i]));
    setTimeout(() => {
      let dropped = false;
      for (const tag of tags) {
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

  private onHide = () => {
    if (document.visibilityState === "hidden") void this.flush();
  };
  private onUnload = (e: BeforeUnloadEvent) => {
    if (this.pending.size === 0) return;
    void this.flush();
    if (this.pending.size > 0) e.preventDefault();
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
