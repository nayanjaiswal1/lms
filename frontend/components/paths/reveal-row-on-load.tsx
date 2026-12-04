"use client";

import { useRevealRow } from "@/hooks/use-reveal-row";

const NO_GROUPS: never[] = [];
const noop = () => undefined;

export function RevealRowOnLoad() {
  useRevealRow(NO_GROUPS, noop);
  return null;
}
