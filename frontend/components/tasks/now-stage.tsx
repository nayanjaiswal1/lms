"use client";

// The answer to the only question: one primary task, two quiet alternatives.

import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { NowResponse, Task } from "@/lib/tasks/types";

function Chips({ task }: { task: Task }) {
  if (!task.chips?.length) return null;
  return (
    <div className="wn-chips">
      {task.chips.map((c) => (
        <span className={`wn-chip wn-chip-${c.kind}`} key={c.id}>
          {c.label}
        </span>
      ))}
    </div>
  );
}

export function NowStage({
  now,
  loading,
  onStart,
}: {
  now: NowResponse | null;
  loading: boolean;
  onStart: (task: Task) => void;
}) {
  if (loading && !now) {
    return (
      <section aria-busy="true" className="wn-stage">
        <div className="wn-stage-empty">Finding the one thing…</div>
      </section>
    );
  }

  if (!now || !now.primary) {
    return (
      <section className="wn-stage">
        <div className="wn-stage-empty">
          <p className="wn-empty-line">Nothing on deck.</p>
          <p className="wn-empty-sub">Capture one thing below — that&rsquo;s enough.</p>
        </div>
      </section>
    );
  }

  const t = now.primary;
  return (
    <section className="wn-stage">
      <article className="wn-primary">
        {t.resume_note && (
          <p className="wn-resume-note">
            <span className="wn-resume-mark">↩</span> {t.resume_note}
          </p>
        )}
        <h2 className="wn-primary-title">{t.title}</h2>
        <Chips task={t} />
        <p className="wn-rationale">{now.rationale}</p>
        {t.trigger && <p className="wn-trigger">{t.trigger}</p>}
        <Button className="w-full" size="lg" onClick={() => onStart(t)}>
          Start
          {t.duration_min ? <span className="wn-start-min"> · {t.duration_min}m</span> : null}
        </Button>
      </article>

      {now.alternatives.length > 0 && (
        <div className="wn-alts">
          {now.alternatives.map((alt) => (
            <Button className="wn-alt w-full" key={alt.id} variant="ghost" onClick={() => onStart(alt)}>
              <span className="wn-alt-or">or</span>
              <span className="wn-alt-title">{alt.title}</span>
              {alt.duration_min ? <span className="wn-alt-min">{alt.duration_min}m</span> : null}
            </Button>
          ))}
        </div>
      )}
    </section>
  );
}
