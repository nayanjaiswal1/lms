export interface OutputQuestion {
  id: string;
  topic: string;
  language: string;
  difficulty: string;
  prompt: string;
  code: string;
  expected_output: string;
  options: string[];
  explanation: string;
}

export type Answers = Record<string, string>;
export type Verdict = "correct" | "wrong";

export interface Grade {
  verdicts: Record<string, Verdict>;
  attempted: number;
  correct: number;
}

export function normalizeOutput(s: string): string {
  return s
    .replace(/\r\n/g, "\n")
    .split("\n")
    .map((l) => l.replace(/[ \t]+$/, ""))
    .join("\n")
    .replace(/^\n+|\n+$/g, "");
}

export function gradeAnswers(questions: OutputQuestion[], answers: Answers): Grade {
  const verdicts: Record<string, Verdict> = {};
  let correct = 0;
  for (const q of questions) {
    const given = normalizeOutput(answers[q.id] ?? "");
    if (!given) continue;
    const ok = given === normalizeOutput(q.expected_output);
    verdicts[q.id] = ok ? "correct" : "wrong";
    if (ok) correct++;
  }
  return { verdicts, attempted: Object.keys(verdicts).length, correct };
}

function fence(lang: string, body: string): string {
  const ticks = body.includes("```") ? "````" : "```";
  return `${ticks}${lang}\n${body.replace(/\n+$/, "")}\n${ticks}`;
}

export function exportMarkdown(courseTitle: string, questions: OutputQuestion[], answers: Answers, grade: Grade | null): string {
  const head = [
    `# Output questions: ${courseTitle}`,
    "",
    grade ? `Score: ${grade.correct} of ${grade.attempted} attempted correct (${questions.length} questions).` : `${questions.length} questions, not checked yet.`,
    "",
    "Ask your AI: explain each question I got wrong, then give me two similar questions on the same topic.",
  ];
  const body = questions.map((q, i) => {
    const answer = normalizeOutput(answers[q.id] ?? "");
    const verdict = grade?.verdicts[q.id];
    const status = !answer ? "Not attempted" : verdict === "correct" ? "Correct" : verdict === "wrong" ? "Wrong" : "Not checked";
    return [
      `## ${i + 1}. ${q.prompt}`,
      "",
      `${q.language} · ${q.topic} · ${q.difficulty} · **${status}**`,
      "",
      fence(q.language, q.code),
      "",
      "My answer:",
      "",
      answer ? fence("text", answer) : "_none_",
      "",
      "Expected output:",
      "",
      fence("text", q.expected_output),
      "",
      `Why: ${q.explanation.trim()}`,
    ].join("\n");
  });
  return [...head, "", ...body].join("\n\n").replace(/\n{3,}/g, "\n\n") + "\n";
}
