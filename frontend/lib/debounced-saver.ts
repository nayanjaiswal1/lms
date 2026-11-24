/** Sends one merged set of changes; resolves with whether the server saved them. */
export type SendChanges<T> = (changes: Partial<T>) => Promise<{ ok: boolean; error?: string }>;

interface DebouncedSaverOptions<T> {
  /** Quiet time after the last change before it is sent. */
  delayMs?: number;
  /** The longest the first change waits, however busy the user keeps it. */
  maxWaitMs?: number;
  /** A send was rejected; the saver forgets what it believed was saved. `failed` is what that request held. */
  onError?: (message: string, failed: Partial<T>) => void;
}

/**
 * Saves a settings-like record with the fewest requests: changes made in quick succession are merged (the last
 * value of each field wins) and sent once after a quiet moment, a field that already holds the value is not
 * sent at all, and only one request is in flight at a time. Fields not in a change are left as they were on
 * the server, so it suits a partial `PUT`.
 */
export class DebouncedSaver<T extends object> {
  private pending: Partial<T> = {};
  private sent: Partial<T> = {};
  private timer: ReturnType<typeof setTimeout> | null = null;
  private firstAt: number | null = null;
  private sending: Promise<void> | null = null;
  private readonly delayMs: number;
  private readonly maxWaitMs: number;

  constructor(
    private readonly send: SendChanges<T>,
    private readonly options: DebouncedSaverOptions<T> = {},
  ) {
    this.delayMs = options.delayMs ?? 400;
    this.maxWaitMs = options.maxWaitMs ?? 2000;
  }

  /**
   * Queues `changes`. `saved` is what the server is known to hold (e.g. from the page load): a field equal to
   * it, or to what this saver last sent, is dropped, and a change back to that value cancels a queued one.
   */
  queue(changes: Partial<T>, saved: Partial<T> = {}): void {
    for (const key of Object.keys(changes) as (keyof T)[]) {
      const known = key in this.sent ? this.sent[key] : saved[key];
      if (changes[key] === known) {
        this.pending = Object.fromEntries(Object.entries(this.pending).filter(([k]) => k !== key)) as Partial<T>;
      } else {
        this.pending[key] = changes[key];
      }
    }
    if (Object.keys(this.pending).length === 0) {
      this.disarm();
      this.firstAt = null;
      return;
    }
    this.firstAt ??= Date.now();
    this.arm();
  }

  /** Sends what is queued now; resolves when it and any request already on its way are settled. */
  flush(): Promise<void> {
    this.disarm();
    if (this.sending) return this.sending;
    this.sending = this.drain().finally(() => {
      this.sending = null;
    });
    return this.sending;
  }

  /**
   * Flushes whenever the page is hidden (tab switch, close, navigating away), since a hidden page may not get
   * another chance to send what is waiting. Returns the unsubscribe, so it fits a `useEffect`. Browser only.
   */
  flushWhenHidden(): () => void {
    const onHide = () => {
      if (document.visibilityState === "hidden") void this.flush();
    };
    document.addEventListener("visibilitychange", onHide);
    return () => document.removeEventListener("visibilitychange", onHide);
  }

  private async drain(): Promise<void> {
    while (Object.keys(this.pending).length > 0) {
      const changes = this.pending;
      this.pending = {};
      this.firstAt = null;
      let result: { ok: boolean; error?: string };
      try {
        result = await this.send(changes);
      } catch {
        result = { ok: false, error: "Couldn't reach the server." };
      }
      if (result.ok) {
        this.sent = { ...this.sent, ...changes };
      } else {
        // Not saved: the server's value is unknown again, so the next change is sent whatever it is.
        this.sent = {};
        // Changes queued while it was in flight are separate edits: they still go out.
        this.options.onError?.(result.error ?? "Couldn't save your changes.", changes);
      }
    }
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
}
