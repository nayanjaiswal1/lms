import { BookOpen, Dumbbell, ListChecks, Moon, Sparkles } from "lucide-react";
import { z } from "zod";
import type { CustomField, Habit, HabitType } from "@/lib/server/habits";

type FieldKind = "text" | "number" | "textarea" | "time" | "slider";

export interface FieldDef {
  key: string;
  label: string;
  kind: FieldKind;
  placeholder?: string;
}

export const HABIT_TYPE_OPTIONS: { label: string; value: HabitType; icon: typeof Dumbbell }[] = [
  { label: "Generic (just a check-off)", value: "generic", icon: ListChecks },
  { label: "Gym", value: "gym", icon: Dumbbell },
  { label: "Sleep", value: "sleep", icon: Moon },
  { label: "Reading", value: "reading", icon: BookOpen },
  { label: "Custom", value: "custom", icon: Sparkles },
];

export const HABIT_TYPE_ICON: Record<HabitType, typeof Dumbbell> = {
  generic: ListChecks,
  gym: Dumbbell,
  sleep: Moon,
  reading: BookOpen,
  custom: Sparkles,
};

const BUILTIN_FIELDS: Partial<Record<HabitType, FieldDef[]>> = {
  gym: [
    { key: "workout_type", label: "Workout Type", kind: "text", placeholder: "e.g., Strength, Cardio, Yoga" },
    { key: "exercise", label: "Exercise Name", kind: "text", placeholder: "e.g., Deadlift, Squat" },
    { key: "sets", label: "Sets", kind: "number" },
    { key: "duration_minutes", label: "Duration (mins)", kind: "number" },
    { key: "intensity", label: "Intensity (1-5)", kind: "number" },
    { key: "notes", label: "Performance Notes", kind: "textarea", placeholder: "Felt strong today..." },
  ],
  sleep: [
    { key: "slept_at", label: "Slept At", kind: "time" },
    { key: "woke_up", label: "Woke Up", kind: "time" },
    { key: "quality", label: "Quality (0-10)", kind: "slider" },
    { key: "night_wakes", label: "Times Woken at Night", kind: "number" },
    { key: "awake_minutes", label: "Minutes Awake Before Sleeping Again", kind: "number" },
    { key: "night_notes", label: "Night Notes", kind: "textarea", placeholder: "Woke at 2am, couldn't fall back asleep..." },
  ],
  reading: [
    { key: "book", label: "Book / Topic", kind: "text", placeholder: "Title" },
    { key: "pages", label: "Pages Read", kind: "number" },
    { key: "takeaway", label: "Key Takeaway", kind: "textarea", placeholder: "Focus on systems rather than goals." },
  ],
};

export function fieldsForHabit(habit: Pick<Habit, "type" | "custom_fields">): FieldDef[] {
  if (habit.type === "custom") {
    return habit.custom_fields.map((f) => ({ key: f.key, label: f.label, kind: f.kind }));
  }
  return BUILTIN_FIELDS[habit.type] ?? [];
}

export function hasEntryForm(habit: Pick<Habit, "type" | "custom_fields">): boolean {
  return fieldsForHabit(habit).length > 0;
}

function zodForKind(kind: FieldKind) {
  const blankToUndefined = (v: unknown) => (v === "" || v === undefined ? undefined : v);
  switch (kind) {
    case "number":
      return z.preprocess(blankToUndefined, z.coerce.number().optional());
    case "slider":
      return z.preprocess(blankToUndefined, z.coerce.number().min(0).max(10).optional());
    default:
      return z.string().optional();
  }
}

export function schemaForFields(fields: FieldDef[]) {
  const shape: Record<string, ReturnType<typeof zodForKind>> = {};
  for (const f of fields) shape[f.key] = zodForKind(f.kind);
  return z.object(shape);
}

export function slugifyFieldKey(label: string): string {
  return label
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "");
}

export const CUSTOM_FIELD_KIND_OPTIONS: { label: string; value: CustomField["kind"] }[] = [
  { label: "Text", value: "text" },
  { label: "Number", value: "number" },
  { label: "Long text", value: "textarea" },
  { label: "Time", value: "time" },
  { label: "Slider (0-10)", value: "slider" },
];
