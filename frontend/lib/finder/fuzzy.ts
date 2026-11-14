// Typo-tolerant matching for the finder: "pyhton", "sql mastry", "dashbord" and "pth" (for Paths) all find their page.
// Every word of the query must match somewhere in the text (AND); the score says how well, higher is better.

const EXACT = 100;
const WORD_START = 90;
const TYPO = 60; // minus 15 per edit
const TYPO_STEP = 15;
const SUBSEQUENCE = 30;
const MIN_SUBSEQUENCE_CHARS = 3;

const normalize = (s: string) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
const words = (s: string) => s.split(/[^\p{L}\p{N}]+/u).filter(Boolean);

/** Edits allowed for a word this long: short words must be exact, or "sql" would match "sum". */
const allowedTypos = (len: number) => (len <= 3 ? 0 : len <= 6 ? 1 : 2);

/** Optimal string alignment distance: insert, delete, replace or swap two neighbours (the usual typing slip). */
function editDistance(a: string, b: string): number {
  const prev2: number[] = [];
  let prev = Array.from({ length: b.length + 1 }, (_, j) => j);
  for (let i = 1; i <= a.length; i++) {
    const cur = [i];
    for (let j = 1; j <= b.length; j++) {
      const cost = a[i - 1] === b[j - 1] ? 0 : 1;
      cur[j] = Math.min(prev[j] + 1, cur[j - 1] + 1, prev[j - 1] + cost);
      if (i > 1 && j > 1 && a[i - 1] === b[j - 2] && a[i - 2] === b[j - 1]) cur[j] = Math.min(cur[j], (prev2[j - 2] ?? Infinity) + 1);
    }
    prev2.splice(0, prev2.length, ...prev);
    prev = cur;
  }
  return prev[b.length];
}

/** Letters of `token` appear in order in `text` ("pth" in "paths"); tighter runs score higher. */
function subsequenceScore(token: string, text: string): number {
  let at = -1;
  let gaps = 0;
  for (const ch of token) {
    const next = text.indexOf(ch, at + 1);
    if (next < 0) return 0;
    if (at >= 0) gaps += next - at - 1;
    at = next;
  }
  return Math.max(SUBSEQUENCE - gaps, 1);
}

function tokenScore(token: string, text: string, textWords: string[]): number {
  if (textWords.some((w) => w.startsWith(token))) return WORD_START;
  if (text.includes(token)) return EXACT - 20;
  const typos = allowedTypos(token.length);
  if (typos > 0) {
    let best = Infinity;
    for (const w of textWords) best = Math.min(best, editDistance(token, w.slice(0, token.length)), editDistance(token, w));
    if (best <= typos) return TYPO - best * TYPO_STEP;
  }
  return token.length >= MIN_SUBSEQUENCE_CHARS ? subsequenceScore(token, text) : 0;
}

/** How well `query` matches `text`: 0 for no match, otherwise higher is better. Every query word must match. */
export function fuzzyScore(query: string, text: string): number {
  const tokens = words(normalize(query));
  if (tokens.length === 0) return 0;
  const t = normalize(text);
  const textWords = words(t);
  let total = 0;
  for (const token of tokens) {
    const s = tokenScore(token, t, textWords);
    if (s === 0) return 0;
    total += s;
  }
  return total / tokens.length;
}
