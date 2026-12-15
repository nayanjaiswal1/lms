"use client";

import { useQueryState } from "nuqs";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { journalTagSwatchClass } from "@/lib/journal/tag-color";
import { cn } from "@/lib/utils";
import type { JournalCategoryNode } from "@/lib/server/entries";

interface JournalCategoryChipsProps {
  categories: JournalCategoryNode[];
}

export function JournalCategoryChips({ categories }: JournalCategoryChipsProps) {
  const [category, setCategory] = useQueryState("category", { defaultValue: "", shallow: false });
  const [subcategory, setSubcategory] = useQueryState("subcategory", { defaultValue: "", shallow: false });
  const [, setBefore] = useQueryState("before", { shallow: false });

  if (categories.length === 0) return null;

  const subcategories = categories.find((c) => c.category === category)?.subcategories ?? [];

  function selectCategory(next: string | null) {
    void setCategory(next);
    void setSubcategory(null);
    void setBefore(null);
  }

  function selectSubcategory(next: string | null) {
    void setSubcategory(next);
    void setBefore(null);
  }

  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex flex-wrap gap-1.5">
        <Button
          aria-pressed={category === ""}
          className={cn("touch-target px-2.5 text-xs", category === "" && "bg-accent")}
          size="sm"
          type="button"
          variant="ghost"
          onClick={() => selectCategory(null)}
        >
          All
        </Button>
        {categories.map((c) => (
          <Button
            aria-pressed={category === c.category}
            className={cn("touch-target px-2.5 text-xs", category === c.category && "bg-accent text-primary")}
            key={c.category}
            size="sm"
            type="button"
            variant="ghost"
            onClick={() => selectCategory(c.category)}
          >
            {c.category}
          </Button>
        ))}
      </div>
      {category !== "" && subcategories.length > 0 && (
        <div className="flex flex-wrap gap-1.5 pl-3">
          <Button
            aria-pressed={subcategory === ""}
            className={cn("touch-target px-2.5 text-xs", subcategory === "" && "bg-accent")}
            size="sm"
            type="button"
            variant="ghost"
            onClick={() => selectSubcategory(null)}
          >
            All {category}
          </Button>
          {subcategories.map((s) => (
            <Button
              aria-pressed={subcategory === s}
              className={cn(
                "touch-target gap-1.5 px-2.5 text-xs",
                subcategory === s && "bg-accent text-primary",
              )}
              key={s}
              size="sm"
              type="button"
              variant="ghost"
              onClick={() => selectSubcategory(s)}
            >
              <span aria-hidden className={cn("size-1.5 shrink-0 rounded-full", journalTagSwatchClass(category, s))} />
              {s}
            </Button>
          ))}
        </div>
      )}
    </div>
  );
}
