// Multiple-choice options for a review card: its own answer plus answers of other cards as distractors.

export const MCQ_DISTRACTORS = 3;

function hash(s: string): number {
  let h = 0;
  for (let i = 0; i < s.length; i += 1) h = (h * 31 + s.charCodeAt(i)) | 0;
  return h;
}

interface OptionCard {
  id: string;
  back: string;
}

/**
 * Returns the card's answer shuffled in among distractors, or null when the other cards
 * can't supply enough distinct wrong answers (the caller falls back to flashcard mode).
 * The order is a pure function of the card id, so server and client render the same list.
 */
export function buildOptions(card: OptionCard, pool: OptionCard[]): string[] | null {
  const correct = card.back.trim();
  const distractors = [...new Set(pool.filter((c) => c.id !== card.id).map((c) => c.back.trim()))]
    .filter((back) => back !== "" && back !== correct)
    .sort((a, b) => hash(card.id + a) - hash(card.id + b))
    .slice(0, MCQ_DISTRACTORS);
  if (distractors.length < MCQ_DISTRACTORS) return null;
  return [correct, ...distractors].sort((a, b) => hash(card.id + a) - hash(card.id + b));
}
