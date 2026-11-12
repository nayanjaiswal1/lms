"use client";

import { useRevealRow } from "@/hooks/use-reveal-row";

const NO_GROUPS: never[] = [];
const noop = () => undefined;

/** Scrolls to the row named in the URL hash (#path-row-<id>) when a flat, ungrouped list mounts. Renders nothing. */
export function RevealRowOnLoad() {
  useRevealRow(NO_GROUPS, noop);
  return null;
}
