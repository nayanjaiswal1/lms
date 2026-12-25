"use server";

import type { Question } from "@/lib/assessments/types";
import { OFFSET_PAGE_SIZE, offsetPage, type Page } from "@nayanjaiswal1/kit/lib/pagination";
import { revalidatePath } from "next/cache";
import { apiAction } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import type { Category } from "@/lib/assessments/types";
import ROUTES from "@/lib/routes";

export interface FormState {
  error?: string;
  fieldErrors?: Record<string, string>;
  ok?: boolean;
}

interface MCQOptionInput {
  text: string;
  is_correct: boolean;
}

interface CreateQuestionInput {
  type: "mcq" | "coding" | "fill_blank" | "code_order";
  title: string;
  difficulty: string;
  default_points: number;
  tags: string[];
  category_id?: string | null;
  prompt: string;
  multiple?: boolean;
  options?: MCQOptionInput[];
  explanation?: string;
  languages?: string[];
  starter_code?: Record<string, string>;
  time_limit_ms?: number;
  memory_limit_kb?: number;
  blanks?: { answers: string[]; case_sensitive: boolean; tolerance?: number }[];
  language?: string;
  blocks?: { text: string }[];
  test_cases?: { stdin: string; expected: string; hidden: boolean; weight: number }[];
}

function questionContent(input: CreateQuestionInput) {
  const explanation = input.explanation ?? "";
  switch (input.type) {
    case "mcq":
      return { prompt: input.prompt, multiple: input.multiple ?? false, options: input.options ?? [], explanation };
    case "fill_blank":
      return { prompt: input.prompt, blanks: input.blanks ?? [], explanation };
    case "code_order":
      return { prompt: input.prompt, language: input.language ?? "", blocks: input.blocks ?? [], explanation };
    case "coding":
      return {
        prompt: input.prompt,
        languages: input.languages ?? [],
        starter_code: input.starter_code ?? {},
        time_limit_ms: input.time_limit_ms ?? 2000,
        memory_limit_kb: input.memory_limit_kb ?? 262144,
        test_cases: input.test_cases ?? [],
      };
  }
}

export async function createQuestionAction(input: CreateQuestionInput): Promise<FormState> {

  const result = await apiAction("POST", "/api/questions", {
    type: input.type,
    title: input.title,
    difficulty: input.difficulty,
    default_points: input.default_points,
    tags: input.tags,
    category_id: input.category_id ?? null,
    content: questionContent(input),
  });
  if (!result.ok) {
    return { error: result.error ?? "Could not create the question.", fieldErrors: result.fieldErrors };
  }

  revalidatePath(ROUTES.QUESTION_BANK);
  return { ok: true };
}

export async function createCategoryAction(name: string): Promise<ActionResult<Category>> {
  const result = await apiAction<Category>("POST", "/api/categories", { name });
  if (result.ok) revalidatePath(ROUTES.QUESTION_BANK);
  return result;
}

export async function loadMoreQuestionsAction(search: string, type: string, cursor: string): Promise<ActionResult<Page<Question>>> {
  const params = new URLSearchParams({ limit: String(OFFSET_PAGE_SIZE), offset: cursor });
  if (search) params.set("search", search);
  if (type) params.set("type", type);
  const res = await apiAction<{ questions: Question[] }>("GET", `/api/questions?${params}`);
  if (!res.ok || !res.data) return { error: res.error };
  return { ok: true, data: offsetPage(res.data.questions, Number(cursor)) };
}
