import { z } from "zod";

const numeric = z.string().refine((v) => v !== "" && !Number.isNaN(Number(v)), "Enter a number.");

export const NO_CATEGORY = "none";

export const QuestionSchema = z.object({
  type: z.enum(["mcq", "coding", "fill_blank", "code_order"]),
  title: z.string().min(3, "Title is too short."),
  difficulty: z.string(),
  default_points: numeric,
  tags: z.string(),
  category_id: z.string(),
  prompt: z.string().min(3, "Prompt is required."),
  multiple: z.boolean(),
  explanation: z.string(),
  options: z.array(z.object({ text: z.string(), is_correct: z.boolean() })),
  languages: z.array(z.string()),
  blanks: z.array(z.object({
    answers: z.string(),
    case_sensitive: z.boolean(),
    tolerance: z.string().refine((v) => v.trim() === "" || Number(v) >= 0, "Enter a number of 0 or more."),
  })),
  code: z.string(),
  test_cases: z.array(z.object({ stdin: z.string(), expected: z.string(), hidden: z.boolean(), weight: numeric })),
});
export type QuestionFormData = z.infer<typeof QuestionSchema>;
