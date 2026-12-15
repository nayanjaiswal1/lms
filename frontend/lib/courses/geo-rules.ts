import { z } from "zod";

const codeList = z
  .string()
  .trim()
  .refine((v) => v === "" || v.split(/[\s,]+/).filter(Boolean).every((c) => /^[A-Za-z]{2}$/.test(c)), {
    message: "Use two-letter country codes separated by commas, like IN, US.",
  });

export const geoRulesSchema = z.object({ allowed: codeList, blocked: codeList });

export type GeoRulesInput = z.infer<typeof geoRulesSchema>;

export function toCodes(v: string): string[] {
  return [...new Set(v.split(/[\s,]+/).filter(Boolean).map((c) => c.toUpperCase()))];
}
