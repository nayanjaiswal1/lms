"use client";

import { useState } from "react";
import type { Difficulty, LearningPath, PathItem } from "@/lib/server/paths";

export interface CustomItemInput {
  title: string;
  category?: string;
  difficulty?: Difficulty;
}

interface CustomItem extends CustomItemInput {
  id: string;
}

export interface PreviewRow {
  key: string;
  title: string;
  category?: string | null;
  difficulty?: Difficulty | null;
  topicTag?: string;
  sourceLabel: string;
  isCustom: boolean;
  customId?: string;
}

let customItemCounter = 0;

// Selection state for the /paths/new builder: which existing paths are
// checked, which of their (deduped) problems got unchecked, and any
// hand-typed problems the user added on top. Kept in one hook so the panel
// component stays within the 2-useState convention.
export function usePathBuilder(allPaths: LearningPath[], itemsByPathId: Record<string, PathItem[]>) {
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [excludedTopics, setExcludedTopics] = useState<string[]>([]);
  const [customItems, setCustomItems] = useState<CustomItem[]>([]);

  function toggleSelected(id: string, checked: boolean) {
    setSelectedIds((prev) => (checked ? [...prev, id] : prev.filter((existing) => existing !== id)));
  }

  function toggleExcluded(topicTag: string, excluded: boolean) {
    setExcludedTopics((prev) =>
      excluded ? [...prev, topicTag] : prev.filter((existing) => existing !== topicTag),
    );
  }

  function addCustomItem(input: CustomItemInput) {
    customItemCounter += 1;
    setCustomItems((prev) => [...prev, { id: `custom-${customItemCounter}`, ...input }]);
  }

  function addCustomItems(inputs: CustomItemInput[]) {
    const added = inputs.map((input) => {
      customItemCounter += 1;
      return { id: `custom-${customItemCounter}`, ...input };
    });
    setCustomItems((prev) => [...prev, ...added]);
  }

  function removeCustomItem(id: string) {
    setCustomItems((prev) => prev.filter((item) => item.id !== id));
  }

  const selectedPaths = allPaths.filter((s) => selectedIds.includes(s.id));

  const rows: PreviewRow[] = [];
  if (selectedPaths.length === 1) {
    for (const item of itemsByPathId[selectedPaths[0].id] ?? []) {
      rows.push({
        key: item.id,
        title: item.title,
        category: item.category,
        difficulty: item.difficulty,
        topicTag: item.topic_tag,
        sourceLabel: selectedPaths[0].name,
        isCustom: false,
      });
    }
  } else if (selectedPaths.length >= 2) {
    const seenTopics = new Set<string>();
    for (const path of selectedPaths) {
      for (const item of itemsByPathId[path.id] ?? []) {
        if (seenTopics.has(item.topic_tag)) continue;
        seenTopics.add(item.topic_tag);
        rows.push({
          key: item.id,
          title: item.title,
          category: item.category,
          difficulty: item.difficulty,
          topicTag: item.topic_tag,
          sourceLabel: path.name,
          isCustom: false,
        });
      }
    }
  }
  for (const item of customItems) {
    rows.push({
      key: item.id,
      title: item.title,
      category: item.category,
      difficulty: item.difficulty,
      sourceLabel: "Custom",
      isCustom: true,
      customId: item.id,
    });
  }

  return {
    selectedIds,
    selectedPaths,
    excludedTopics,
    customItems,
    rows,
    toggleSelected,
    toggleExcluded,
    addCustomItem,
    addCustomItems,
    removeCustomItem,
  };
}
