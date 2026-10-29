"use client";

import { useActionState } from "react";
import { toast } from "sonner";

import { GATED_MESSAGES, type GatedState } from "@/lib/change-requests";

/**
 * Form state for an org action the platform may hold for approval: toasts the
 * outcome (saved / sent for approval / already waiting) and returns the state
 * so the form can show a validation error inline.
 */
export function useGatedForm(submit: (formData: FormData) => Promise<GatedState>) {
  return useActionState<GatedState, FormData>(async (_prev, formData) => {
    const next = await submit(formData);
    if (next.outcome === "applied" || next.outcome === "pending") toast.success(GATED_MESSAGES[next.outcome]);
    else if (next.outcome === "duplicate") toast.info(GATED_MESSAGES.duplicate);
    return next;
  }, {});
}
