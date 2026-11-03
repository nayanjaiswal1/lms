"use client";

import { Eye, Hammer } from "lucide-react";
import { useOptimistic, useTransition } from "react";

import { setBuildModeAction } from "@/app/(app)/dashboard/actions";
import { Button } from "@/components/ui/button";

// Equal-width options so the sliding pill (translateX(i * 100%)) lines up with the active one.
const OPTION_WIDTH = { width: "5rem" } as const;

const MODES = [
  { build: false, label: "View", icon: Eye },
  { build: true, label: "Build", icon: Hammer },
] as const;

/** View/Build switch; the active mode is a sliding pill. Build reveals the create actions. */
export function BuildModeSwitch({ build }: { build: boolean }) {
  const [, startTransition] = useTransition();
  const [active, setActive] = useOptimistic(build);

  function pick(next: boolean) {
    if (next === active) return;
    startTransition(async () => {
      setActive(next);
      await setBuildModeAction(next);
    });
  }

  return (
    // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- segmented switch over buttons; not a form fieldset
    <div aria-label="Mode" className="segmented" role="group">
      <span aria-hidden className="segmented-pill" style={{ "--i": active ? 1 : 0, ...OPTION_WIDTH } as React.CSSProperties} />
      {MODES.map((m) => (
        <Button
          aria-pressed={m.build === active}
          className="segmented-item gap-1.5 text-sm"
          key={m.label}
          style={OPTION_WIDTH}
          type="button"
          variant="unstyled"
          onClick={() => pick(m.build)}
        >
          <m.icon aria-hidden className="h-4 w-4" />
          {m.label}
        </Button>
      ))}
    </div>
  );
}
