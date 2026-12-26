import { z } from "zod";

const MESSAGE = "Use 2 to 80 small letters, numbers, - or _, like content-reviewer.";

export const roleNameSchema = z.string().trim().min(2, MESSAGE).max(80, MESSAGE).regex(/^[a-z0-9]+([-_][a-z0-9]+)*$/, MESSAGE);
