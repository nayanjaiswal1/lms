export const MAX_FRAGMENT_BYTES = 8 * 1024;

export interface ProgressLink {
  positions: number[];
  start: string | null;
  perDay: number | null;
}

type ParsedLink = { ok: true; link: ProgressLink } | { ok: false; error: string };

const DATE = /^\d{4}-\d{2}-\d{2}$/;
const MAX_PER_DAY = 100;

function decodePositions(raw: string, total: number): number[] | null {
  const out: number[] = [];
  for (const token of raw.split(",")) {
    const m = /^(\d{1,6})(?:-(\d{1,6}))?$/.exec(token);
    if (!m) return null;
    const from = Number(m[1]);
    const to = m[2] ? Number(m[2]) : from;
    for (let p = Math.max(from, 1); p <= Math.min(to, total); p++) out.push(p);
  }
  return out;
}

function validDate(s: string): boolean {
  if (!DATE.test(s)) return false;
  const [y, m, d] = s.split("-").map(Number);
  const dt = new Date(y, m - 1, d);
  return dt.getFullYear() === y && dt.getMonth() === m - 1 && dt.getDate() === d;
}

export function parseProgressFragment(hash: string, total: number): ParsedLink {
  const raw = hash.startsWith("#") ? hash.slice(1) : hash;
  if (raw.length > MAX_FRAGMENT_BYTES) return { ok: false, error: "This progress link is too large." };
  const q = new URLSearchParams(raw);
  const count = q.get("c");
  if (count !== null && Number(count) !== total) {
    return { ok: false, error: "This link was made for a different version of the path." };
  }
  const p = q.get("p");
  const positions = p === null ? [] : decodePositions(p, total);
  if (positions === null) return { ok: false, error: "This progress link is not valid." };
  const s = q.get("s");
  const n = Number(q.get("n"));
  const start = s !== null && validDate(s) ? s : null;
  const perDay = Number.isInteger(n) && n >= 1 && n <= MAX_PER_DAY ? n : null;
  if (positions.length === 0 && !start) return { ok: false, error: "This progress link has nothing to apply." };
  return { ok: true, link: { positions: [...new Set(positions)], start, perDay: start ? perDay : null } };
}

export function mergeDone(existing: Iterable<string>, incoming: Iterable<string>): Set<string> {
  return new Set([...existing, ...incoming]);
}

export function refsAt(positions: number[], refs: string[]): string[] {
  return positions.filter((p) => p >= 1 && p <= refs.length).map((p) => refs[p - 1]);
}

export function positionsOf(done: ReadonlySet<string>, refs: string[]): number[] {
  const out: number[] = [];
  refs.forEach((ref, i) => {
    if (done.has(ref)) out.push(i + 1);
  });
  return out;
}

export function todayRange(start: string, perDay: number, total: number, now: Date): { from: number; to: number } | null {
  const [y, m, d] = start.split("-").map(Number);
  const day = Math.round((new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime() - new Date(y, m - 1, d).getTime()) / 86_400_000);
  const from = day * perDay + 1;
  if (day < 0 || from > total) return null;
  return { from, to: Math.min(total, from + perDay - 1) };
}
