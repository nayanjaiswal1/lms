import { parseAsArrayOf, parseAsString } from "nuqs";

export const selectedGroupsParam = parseAsArrayOf(parseAsString).withDefault([]);
