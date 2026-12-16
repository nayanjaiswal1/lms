export const MCQ_DISTRACTORS = 3;

function hash(s: string): number {
  let h = 0;
  for (let i = 0; i < s.length; i += 1) h = (h * 31 + s.charCodeAt(i)) | 0;
  return h;
}

interface OptionCard {
  id: string;
  back: string;
  front?: string;
}

const STOP = new Set(["about", "after", "also", "because", "before", "being", "between", "could", "does", "each", "from", "have", "into", "just", "like", "more", "most", "only", "other", "over", "same", "should", "some", "such", "than", "that", "their", "them", "then", "there", "these", "they", "this", "those", "through", "under", "used", "uses", "using", "very", "what", "when", "where", "which", "while", "with", "would", "your"]);

const terms = (c: OptionCard) =>
  new Set(`${c.front ?? ""} ${c.back}`.toLowerCase().match(/[a-z0-9_+#.]{4,}/g)?.filter((w) => !STOP.has(w)) ?? []);

/**
 * Correct answer plus wrong choices from related cards, or null to fall back to self-rating.
 * A wrong choice must share a key term with the card (same topic, in practice) and be of similar
 * length, so the odd one out does not give the answer away.
 * ponytail: term overlap stands in for "same topic"; pass the card's concept if cards ever carry it.
 */
export function buildOptions(card: OptionCard, pool: OptionCard[]): string[] | null {
  const correct = card.back.trim();
  const mine = terms(card);
  const seen = new Set([correct]);
  const scored: { back: string; score: number }[] = [];
  for (const c of pool) {
    const back = c.back.trim();
    if (c.id === card.id || back === "" || seen.has(back)) continue;
    seen.add(back);
    const ratio = back.length / Math.max(1, correct.length);
    if (ratio < 0.4 || ratio > 2.5) continue;
    let shared = 0;
    for (const t of terms(c)) if (mine.has(t)) shared += 1;
    if (shared > 0) scored.push({ back, score: shared });
  }
  if (scored.length < MCQ_DISTRACTORS) return null;
  const distractors = scored
    .sort((a, b) => b.score - a.score || hash(card.id + a.back) - hash(card.id + b.back))
    .slice(0, MCQ_DISTRACTORS)
    .map((d) => d.back);
  return [correct, ...distractors].sort((a, b) => hash(card.id + a) - hash(card.id + b));
}
