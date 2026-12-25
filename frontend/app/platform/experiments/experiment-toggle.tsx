"use client";

import { useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { setExperimentRunningAction } from "./actions";

interface ExperimentToggleProps {
  experimentKey: string;
  running: boolean;
}

export function ExperimentToggle({ experimentKey, running }: ExperimentToggleProps) {
  const [pending, start] = useTransition();
  return (
    <Button
      disabled={pending}
      size="sm"
      variant={running ? "outline" : "default"}
      onClick={() =>
        start(async () => {
          const { error } = await setExperimentRunningAction(experimentKey, !running);
          if (error) toast.error(error);
        })
      }
    >
      {running ? "Stop" : "Start"}
    </Button>
  );
}
