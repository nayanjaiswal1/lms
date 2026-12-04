const TAG_SWATCH_CLASSES = [
  "bg-habit-blue",
  "bg-habit-orange",
  "bg-habit-aqua",
  "bg-habit-yellow",
  "bg-habit-magenta",
  "bg-habit-green",
  "bg-habit-violet",
  "bg-habit-red",
] as const;

export function journalTagSwatchClass(category: string, subcategory: string): string {
  const key = `${category.toLowerCase()}|${subcategory.toLowerCase()}`;
  let hash = 0;
  for (let i = 0; i < key.length; i++) {
    hash = (hash * 31 + key.charCodeAt(i)) | 0;
  }
  return TAG_SWATCH_CLASSES[Math.abs(hash) % TAG_SWATCH_CLASSES.length];
}
