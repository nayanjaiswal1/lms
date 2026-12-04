"use client";

import { useRef, useTransition } from "react";
import { toast } from "sonner";

import { Input } from "@nayanjaiswal1/kit/ui/input";
import { SESSION_LIMIT_MAX, SESSION_LIMIT_MIN, parseSessionLimit } from "@/lib/platform-users";
import { setUserSessionLimitAction } from "./actions";

interface SessionLimitInputProps {
  userId: string;
  userName: string;
  override: number | null;
}

/** Per-user device limit, saved on blur. Blank follows the plan. */
export function SessionLimitInput({ userId, userName, override }: SessionLimitInputProps) {
  const [isPending, startTransition] = useTransition();
  const saved = useRef(override);

  function save(input: HTMLInputElement) {
    const next = parseSessionLimit(input.value);
    const reset = () => {
      input.value = saved.current?.toString() ?? "";
    };
    if (next === undefined || input.validity.badInput) {
      reset();
      toast.error(`Enter a whole number from ${SESSION_LIMIT_MIN} to ${SESSION_LIMIT_MAX}, or leave it blank.`);
      return;
    }
    if (next === saved.current) return;
    startTransition(async () => {
      const result = await setUserSessionLimitAction(userId, next);
      if (result.error) {
        reset();
        toast.error(result.error);
        return;
      }
      saved.current = next;
      toast.success("Device limit updated. It applies from their next sign-in.");
    });
  }

  return (
    <Input
      aria-label={`Device limit for ${userName}`}
      className="w-24"
      defaultValue={override ?? ""}
      inputMode="numeric"
      max={SESSION_LIMIT_MAX}
      min={SESSION_LIMIT_MIN}
      onBlur={(e) => save(e.currentTarget)}
      placeholder="Plan"
      readOnly={isPending}
      type="number"
    />
  );
}
