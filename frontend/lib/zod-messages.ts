import type { z } from "zod";
import { config } from "zod/v4/core";

type Issue = Parameters<z.core.$ZodErrorMap>[0];

function plainZodMessage(issue: Issue): string | undefined {
  const isText = issue.origin === "string";
  const isList = issue.origin === "array" || issue.origin === "set";
  switch (issue.code) {
    case "too_small":
      if (isText) return Number(issue.minimum) <= 1 ? "This field is required." : `Enter at least ${issue.minimum} characters.`;
      if (isList) return `Choose at least ${issue.minimum}.`;
      return issue.inclusive === false ? `Enter a number above ${issue.minimum}.` : `Enter ${issue.minimum} or more.`;
    case "too_big":
      if (isText) return `Use at most ${issue.maximum} characters.`;
      if (isList) return `Choose at most ${issue.maximum}.`;
      return issue.inclusive === false ? `Enter a number below ${issue.maximum}.` : `Enter ${issue.maximum} or less.`;
    case "invalid_type":
      if (issue.expected === "int") return "Enter a whole number.";
      if (issue.expected === "number") return "Enter a number.";
      return issue.input === undefined || issue.input === null ? "This field is required." : undefined;
    case "invalid_format":
      if (issue.format === "email") return "Enter a valid email address.";
      if (issue.format === "url") return "Enter a full link, starting with https://.";
      return undefined;
    default:
      return undefined;
  }
}

config({ customError: plainZodMessage });
