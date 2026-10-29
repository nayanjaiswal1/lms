"use client";

// Focus — the world extinguishes. Fixed overlay above the app shell:
// one task, a soft timer, and three honest exits (Done / Pause / Stuck).

import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { whatnowApi } from "@/lib/whatnow/client";
import type { BreakdownProposal, StuckReason, Task } from "@/lib/whatnow/types";

type Mode = "focus" | "pause" | "stuck" | "breakdown" | "resolution";

const STUCK_OPTIONS: { reason: StuckReason; label: string }[] = [
  { reason: "too_big",             label: "It's too big" },
  { reason: "not_sure_it_matters", label: "Not sure it matters" },
  { reason: "deadline_unreal",     label: "The deadline isn't real" },
  { reason: "cant_focus",          label: "I can't focus" },
];

function useElapsed(): string {
  const [seconds, setSeconds] = useState(0);
  useEffect(() => {
    const start = Date.now();
    const id = setInterval(() => setSeconds(Math.floor((Date.now() - start) / 1000)), 1000);
    return () => clearInterval(id);
  }, []);
  return `${String(Math.floor(seconds / 60)).padStart(2, "0")}:${String(seconds % 60).padStart(2, "0")}`;
}

export function FocusOverlay({
  task,
  onExit,
}: {
  task: Task;
  /** message is surfaced as a toast by the parent; refresh=true reloads Now */
  onExit: (message: string | null) => void;
}) {
  const [mode, setMode] = useState<Mode>("focus");
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [resolution, setResolution] = useState("");
  const [proposal, setProposal] = useState<BreakdownProposal | null>(null);
  const elapsed = useElapsed();

  async function run<T>(fn: () => Promise<T>, after: (r: T) => void) {
    if (busy) return;
    setBusy(true);
    try {
      after(await fn());
    } catch (e) {
      setResolution(e instanceof Error ? e.message : "Something went sideways.");
      setMode("resolution");
    } finally {
      setBusy(false);
    }
  }

  const done = () =>
    run(
      () => whatnowApi.completeTask(task.id),
      (r) => {
        const unlocked = r.unlocked_tasks?.length ?? 0;
        onExit(
          unlocked > 0
            ? `Done. That unlocked ${unlocked} thing${unlocked === 1 ? "" : "s"}.`
            : "Done. Logged and off your mind.",
        );
      },
    );

  const pause = () =>
    run(
      () => whatnowApi.pauseTask(task.id, note.trim() || "Paused mid-flight."),
      () => onExit("Paused — your note will be waiting."),
    );

  const stuck = (reason: StuckReason) => {
    if (reason === "too_big") {
      return run(
        () => whatnowApi.proposeBreakdown(task.id),
        (p) => {
          setProposal(p);
          setMode("breakdown");
        },
      );
    }
    return run(
      () => whatnowApi.stuckTask(task.id, reason),
      (r) => {
        setResolution(r.message);
        setMode("resolution");
      },
    );
  };

  const confirmBreakdown = () => {
    if (!proposal) return;
    return run(
      () => whatnowApi.confirmBreakdown(task.id, proposal),
      (steps) => onExit(`Broken into ${steps.length} steps. First one's small on purpose.`),
    );
  };

  return (
    <div
      aria-label="Focus mode"
      aria-modal="true"
      className="wn-focus"
      // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- fixed full-screen aria-modal overlay rendered inline by the parent (no portal); native <dialog> is initially hidden and its modal focus semantics would change the Done/Pause/Stuck exit flow
      role="dialog"
    >
      <div aria-hidden="true" className="wn-focus-halo" />
      <div className="wn-focus-inner">
        <p className="wn-focus-timer">{elapsed}</p>
        <h2 className="wn-focus-title">{task.title}</h2>
        {task.trigger && mode === "focus" && <p className="wn-focus-trigger">{task.trigger}</p>}

        {mode === "focus" && (
          <div className="wn-focus-actions">
            <Button disabled={busy} onClick={done}>Done</Button>
            <Button disabled={busy} variant="outline" onClick={() => setMode("pause")}>Pause</Button>
            <Button disabled={busy} variant="ghost" onClick={() => setMode("stuck")}>
              I&rsquo;m stuck
            </Button>
          </div>
        )}

        {mode === "pause" && (
          <div className="wn-focus-panel">
            <label className="wn-panel-label" htmlFor="wn-resume-note">
              Leave a note for future you
            </label>
            <Textarea
              className="wn-panel-textarea"
              id="wn-resume-note"
              placeholder="Where you stopped, what's next…"
              ref={(el) => el?.focus()}
              rows={3}
              value={note}
              onChange={(e) => setNote(e.target.value)}
            />
            <div className="wn-focus-actions">
              <Button disabled={busy} onClick={pause}>Park it</Button>
              <Button disabled={busy} variant="ghost" onClick={() => setMode("focus")}>Back</Button>
            </div>
          </div>
        )}

        {mode === "stuck" && (
          <div className="wn-focus-panel">
            <p className="wn-panel-label">What kind of stuck?</p>
            <div className="wn-stuck-grid">
              {STUCK_OPTIONS.map((o) => (
                <Button disabled={busy} key={o.reason} variant="outline" onClick={() => stuck(o.reason)}>
                  {o.label}
                </Button>
              ))}
            </div>
            <Button disabled={busy} variant="ghost" onClick={() => setMode("focus")}>Back</Button>
          </div>
        )}

        {mode === "breakdown" && proposal && (
          <div className="wn-focus-panel">
            <p className="wn-panel-label">Smaller pieces</p>
            <ol className="wn-steps">
              {proposal.steps.map((s) => (
                <li className="wn-step" key={s.id}>
                  <span>{s.title}</span>
                  {s.duration_min && <span className="wn-step-min">{s.duration_min}m</span>}
                </li>
              ))}
            </ol>
            <div className="wn-focus-actions">
              <Button disabled={busy} onClick={confirmBreakdown}>
                Replace with these
              </Button>
              <Button disabled={busy} variant="ghost" onClick={() => setMode("stuck")}>Back</Button>
            </div>
          </div>
        )}

        {mode === "resolution" && (
          <div className="wn-focus-panel">
            <p className="wn-resolution">{resolution}</p>
            <Button onClick={() => onExit(null)}>Okay</Button>
          </div>
        )}
      </div>
    </div>
  );
}
