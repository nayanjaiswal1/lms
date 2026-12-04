import { parseAsString } from "nuqs/server";

export const BLOCKS_ALL = "all";

export const blockLibraryParsers = {
  kind: parseAsString.withDefault(BLOCKS_ALL),
  stack: parseAsString.withDefault(BLOCKS_ALL),
};

export const BLOCK_KIND_OPTIONS = ["app", "fault", "data", "stub", "env", "check", "ticket", "hints", "rubric", "preset"].map(
  (k) => ({ value: k, label: k.charAt(0).toUpperCase() + k.slice(1) }),
);

export const BLOCK_STACK_OPTIONS = [
  { value: "django", label: "Django" },
  { value: "fastapi", label: "FastAPI" },
  { value: "react", label: "React" },
  { value: "fullstack", label: "Full stack" },
  { value: "any", label: "Any stack" },
];
