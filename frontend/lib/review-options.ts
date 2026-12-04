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

export function buildOptions(card: OptionCard, pool: OptionCard[]): string[] | null {
  const correct = card.back.trim();
  const distractors = [...new Set(pool.filter((c) => c.id !== card.id).map((c) => c.back.trim()))]
    .filter((back) => back !== "" && back !== correct)
    .sort((a, b) => hash(card.id + a) - hash(card.id + b))
    .slice(0, MCQ_DISTRACTORS);
  if (distractors.length < MCQ_DISTRACTORS) return null;
  return [correct, ...distractors].sort((a, b) => hash(card.id + a) - hash(card.id + b));
}
