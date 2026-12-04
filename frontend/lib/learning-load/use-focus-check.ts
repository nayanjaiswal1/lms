"use client";

import { useRef, useState } from "react";

import { getLearningLoadAction } from "@/lib/learning-load/actions";
import { wouldOverload } from "@/lib/learning-load/load";
import type { LearningLoad } from "@/lib/learning-load/load";

export interface FocusCheckRequest {
  load: LearningLoad;
  title: string;
  verb: string;
}

export function useFocusCheck() {
  const [request, setRequest] = useState<FocusCheckRequest | null>(null);
  const resolve = useRef<((go: boolean) => void) | null>(null);

  async function confirm(title: string, verb: string): Promise<boolean> {
    const result = await getLearningLoadAction();
    const load = result.data;
    if (!result.ok || !load || !wouldOverload(load)) return true;
    return new Promise<boolean>((done) => {
      resolve.current = done;
      setRequest({ load, title, verb });
    });
  }

  function settle(go: boolean) {
    resolve.current?.(go);
    resolve.current = null;
    setRequest(null);
  }

  return { confirm, dialog: { request, onSettle: settle } };
}
