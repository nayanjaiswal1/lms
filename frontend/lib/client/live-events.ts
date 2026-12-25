export interface LiveEvent {
  kind: "sync" | "notifications" | "messages" | "typing" | "lab_share";
  thread?: string;
}

const RECONNECT_MS = 30_000;
const listeners = new Set<(event: LiveEvent) => void>();
let source: EventSource | null = null;
let retry: ReturnType<typeof setTimeout> | null = null;

function connect() {
  const stream = new EventSource("/api/me/events", { withCredentials: true });
  source = stream;
  stream.onmessage = (message: MessageEvent<string>) => {
    const event = JSON.parse(message.data) as LiveEvent;
    listeners.forEach((listener) => listener(event));
  };
  stream.onerror = () => {
    if (stream.readyState !== EventSource.CLOSED) return;
    retry = setTimeout(connect, RECONNECT_MS);
  };
}

export function subscribeLiveEvents(listener: (event: LiveEvent) => void): () => void {
  listeners.add(listener);
  if (listeners.size === 1) connect();
  return () => {
    listeners.delete(listener);
    if (listeners.size > 0) return;
    if (retry) clearTimeout(retry);
    source?.close();
    source = null;
    retry = null;
  };
}
