import { describe, expect, it } from "vite-plus/test";
import { z } from "zod";
import "@/lib/zod-messages";

const message = (schema: z.ZodType, value: unknown) => schema.safeParse(value).error?.issues[0].message;

describe("plain form messages", () => {
  it("never shows zod's own wording for number and text limits", () => {
    const points = z.coerce.number().int().min(1).max(1000);
    expect(message(points, -10)).toBe("Enter 1 or more.");
    expect(message(points, 5000)).toBe("Enter 1000 or less.");
    expect(message(points, 1.5)).toBe("Enter a whole number.");
    expect(message(points, "abc")).toBe("Enter a number.");
    expect(message(z.string().min(1), "")).toBe("This field is required.");
  });

  it("keeps a message the form wrote itself", () => {
    expect(message(z.string().min(1, "Give it a title"), "")).toBe("Give it a title");
  });
});
