"use client";

import { parseAsStringLiteral, useQueryState } from "nuqs";

import { PLAN_INTERVALS } from "./plans";

export function usePlanInterval() {
  return useQueryState("interval", parseAsStringLiteral(PLAN_INTERVALS).withDefault("month"));
}
