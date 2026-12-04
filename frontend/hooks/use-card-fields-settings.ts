"use client";

import { useSyncExternalStore } from "react";
import {
  CARD_FIELDS_DEFAULTS,
  getCardFieldsSettings,
  subscribeCardFieldsSettings,
  toggleCardField,
} from "@/lib/assessments/card-fields-settings";
import type { CardFieldsSettings } from "@/lib/assessments/card-fields-settings";

export function useCardFieldsSettings(): {
  settings: CardFieldsSettings;
  toggle: typeof toggleCardField;
} {
  const settings = useSyncExternalStore(
    subscribeCardFieldsSettings,
    getCardFieldsSettings,
    () => CARD_FIELDS_DEFAULTS,
  );
  return { settings, toggle: toggleCardField };
}
