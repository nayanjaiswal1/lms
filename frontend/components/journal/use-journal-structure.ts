"use client";

import { useState, useTransition } from "react";

import { structureJournalEntryAction } from "@/app/(app)/journal/actions";
import type { StructureJournalEntryResult } from "@/lib/server/entries";

export const MIN_STRUCTURE_LENGTH = 20;

interface JournalStructureState {
  open: boolean;
  draft: StructureJournalEntryResult | null;
  error: string | null;
}

const CLOSED: JournalStructureState = { open: false, draft: null, error: null };

export function useJournalStructure() {
  const [state, setState] = useState<JournalStructureState>(CLOSED);
  const [isPending, startTransition] = useTransition();

  function structure(
    text: string,
    onSuccess?: (result: StructureJournalEntryResult) => void,
    onError?: (message: string) => void,
  ) {
    setState({ open: true, draft: null, error: null });
    startTransition(async () => {
      const result = await structureJournalEntryAction(text);
      if (!result.ok || !result.data) {
        const message = result.error ?? "Couldn't structure this with AI.";
        setState({ open: true, draft: null, error: message });
        onError?.(message);
        return;
      }
      setState({ open: true, draft: result.data, error: null });
      onSuccess?.(result.data);
    });
  }

  function close() {
    setState(CLOSED);
  }

  return { ...state, isPending, structure, close };
}
