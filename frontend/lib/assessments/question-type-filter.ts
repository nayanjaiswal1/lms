export const TYPE_FILTERS = ["all", "mcq", "coding", "subjective", "fill_blank", "code_order"] as const;

export function isQuestionTypeFilter(value: string | undefined): value is Exclude<(typeof TYPE_FILTERS)[number], "all"> {
  return value !== undefined && value !== "all" && (TYPE_FILTERS as readonly string[]).includes(value);
}
