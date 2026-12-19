import { describe, expect, it } from "vite-plus/test";
import { exportMarkdown, gradeAnswers, type OutputQuestion } from "@/lib/output-questions/grade";

const q = (id: string, expected: string): OutputQuestion => ({
  id,
  topic: "Closures",
  language: "javascript",
  difficulty: "intermediate",
  prompt: `Question ${id}`,
  code: "console.log(1)",
  expected_output: expected,
  options: [expected, "other"],
  explanation: "Because.",
});

describe("gradeAnswers", () => {
  const questions = [q("a", "3\n3\n3\n"), q("b", "1"), q("c", "x")];

  it("grades only attempted answers and ignores trailing whitespace and CRLF", () => {
    const g = gradeAnswers(questions, { a: "3  \r\n3\n3", b: "2", c: "   \n" });
    expect(g.verdicts).toEqual({ a: "correct", b: "wrong" });
    expect(g).toMatchObject({ attempted: 2, correct: 1 });
  });

  it("export marks unattempted questions and includes the expected output", () => {
    const md = exportMarkdown("JS", questions, { a: "3\n3\n3" }, gradeAnswers(questions, { a: "3\n3\n3" }));
    expect(md).toContain("**Correct**");
    expect(md).toContain("**Not attempted**");
    expect(md).toContain("Score: 1 of 1 attempted correct (3 questions).");
  });
});
