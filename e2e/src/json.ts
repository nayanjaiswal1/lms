
export type Json = null | boolean | number | string | Json[] | { [key: string]: Json };
export type JsonObject = { [key: string]: Json };

const isObject = (value: Json): value is JsonObject => typeof value === 'object' && value !== null && !Array.isArray(value);

export function objectsWith(value: Json, ...keys: string[]): JsonObject[] {
  const found: JsonObject[] = [];
  const visit = (node: Json): void => {
    if (Array.isArray(node)) node.forEach(visit);
    else if (isObject(node)) {
      if (keys.every((key) => key in node)) found.push(node);
      Object.values(node).forEach(visit);
    }
  };
  visit(value);
  return found;
}

export const timeOf = (value: Json | undefined): number => (typeof value === 'string' ? Date.parse(value) : NaN);

export function firstList(value: Json): Json[] {
  if (Array.isArray(value)) return value;
  if (isObject(value)) return Object.values(value).find((v): v is Json[] => Array.isArray(v)) ?? [];
  return [];
}
