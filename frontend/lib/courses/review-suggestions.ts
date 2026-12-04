type Tone = "high" | "mid" | "low";

const SUGGESTIONS: Record<"finished" | "started", Record<Tone, string[]>> = {
  finished: {
    high: ["Clear explanations and a good pace.", "The labs made it click.", "I finished it and can use this at work.", "I would recommend it to a friend."],
    mid: ["Good content, but some lessons felt rushed.", "Useful overall; more examples would help.", "The labs were good, the reading less so."],
    low: ["Some lessons were hard to follow.", "It needs more examples and exercises.", "The pace was uneven."],
  },
  started: {
    high: ["Clear explanations so far.", "Well structured and easy to follow.", "The hands-on labs are useful.", "Looking forward to the rest."],
    mid: ["Useful so far; more examples would help.", "Some lessons feel rushed.", "Good start, still deciding."],
    low: ["Hard to follow in places.", "It needs more examples.", "Not what I expected from the description."],
  },
};

const tone = (rating: number): Tone => (rating >= 4 ? "high" : rating === 3 ? "mid" : "low");

export function reviewSuggestions(rating: number, courseComplete: boolean): string[] {
  if (rating < 1 || rating > 5) return [];
  return SUGGESTIONS[courseComplete ? "finished" : "started"][tone(rating)];
}

const ALL = new Set(Object.values(SUGGESTIONS).flatMap((byTone) => Object.values(byTone).flat()));

export const isSuggestion = (text: string): boolean => ALL.has(text.trim());

export function nextSuggestion(rating: number, courseComplete: boolean, current: string): string {
  const list = reviewSuggestions(rating, courseComplete);
  if (list.length === 0) return "";
  return list[(list.indexOf(current.trim()) + 1) % list.length];
}
