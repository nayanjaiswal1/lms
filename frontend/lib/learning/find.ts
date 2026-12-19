import type { Question } from "@/lib/questions/types";

export interface FindOptions {
  q: string;
  matchCase: boolean;
  wholeWord: boolean;
  regex: boolean;
}

const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

export function buildMatcher({ q, matchCase, wholeWord, regex }: FindOptions): RegExp | null {
  if (!q) return null;
  const body = regex ? q : escape(q);
  try {
    return new RegExp(wholeWord ? `\\b(?:${body})\\b` : body, matchCase ? "" : "i");
  } catch {
    return null;
  }
}

export function findQuestions(questions: Question[], opts: FindOptions): Question[] {
  const re = buildMatcher(opts);
  if (!re) return [];
  return questions.filter((x) => re.test([x.title, x.answer, x.notes, ...x.takeaways].join("\n")));
}

export function groupByTopic(questions: Question[]): { topic: string; items: Question[] }[] {
  const map = new Map<string, Question[]>();
  for (const x of questions) map.set(x.concept, [...(map.get(x.concept) ?? []), x]);
  return [...map].map(([topic, items]) => ({ topic, items }));
}
