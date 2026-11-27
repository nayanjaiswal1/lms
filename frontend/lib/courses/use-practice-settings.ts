"use client";

import { useState } from "react";
import { toast } from "sonner";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { savePracticeSettingsAction } from "@/lib/courses/practice-actions";
import type { PracticeSettings } from "@/lib/courses/practice-settings";

const saver = new DebouncedSaver<PracticeSettings>(savePracticeSettingsAction, {
  onError: (message) => toast.error(`${message} The change applies until you reload.`),
});
if (typeof document !== "undefined") saver.flushWhenHidden();

/** The account's practice settings: applied at once, saved in one batched request. */
export function usePracticeSettings(saved: PracticeSettings) {
  const [settings, setSettings] = useState(saved);
  const update = (changes: Partial<PracticeSettings>) => {
    setSettings((prev) => ({ ...prev, ...changes }));
    saver.queue(changes, saved);
  };
  return { settings, update };
}
