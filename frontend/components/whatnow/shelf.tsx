"use client";

// The shelf — everything that isn't Now: today's plan, the inbox,
// the amnesty pile, and the weekly recap. Opens as a slide-over so the
// stage stays the main character.

import { useEffect, useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { whatnowApi } from "@/lib/whatnow/client";
import type { PlanToday, Task, WeeklyRecap } from "@/lib/whatnow/types";

export function Shelf({
  onClose,
  onChanged,
}: {
  onClose: () => void;
  /** anything that could change what "Now" answers */
  onChanged: () => void;
}) {
  const [plan, setPlan] = useState<PlanToday | null>(null);
  const [inbox, setInbox] = useState<Task[]>([]);
  const [decayed, setDecayed] = useState<Task[]>([]);
  const [recap, setRecap] = useState<WeeklyRecap | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);

  async function fetchAll() {
    return Promise.all([
      whatnowApi.getPlanToday(),
      whatnowApi.getInbox(),
      whatnowApi.getDecayed(),
      whatnowApi.getWeeklyRecap(),
    ]);
  }

  async function loadAll() {
    const [p, i, d, r] = await fetchAll();
    setPlan(p);
    setInbox(i);
    setDecayed(d);
    setRecap(r);
  }

  useEffect(() => {
    let cancelled = false;
    fetchAll()
      .then(([p, i, d, r]) => {
        if (cancelled) return;
        setPlan(p);
        setInbox(i);
        setDecayed(d);
        setRecap(r);
      })
      .catch(() => toast.error("Could not load your shelf."));
    return () => {
      cancelled = true;
    };
  }, []);

  async function toggleToday(task: Task, add: boolean) {
    if (!plan || busyId) return;
    setBusyId(task.id);
    try {
      const ids = plan.tasks.map((t) => t.id).filter((id) => id !== task.id);
      if (add) ids.push(task.id);
      await whatnowApi.postPlanToday(ids);
      await loadAll();
      onChanged();
    } finally {
      setBusyId(null);
    }
  }

  async function move(task: Task, dir: -1 | 1) {
    if (!plan || busyId) return;
    const ids = plan.tasks.map((t) => t.id);
    const i = ids.indexOf(task.id);
    const j = i + dir;
    if (j < 0 || j >= ids.length) return;
    [ids[i], ids[j]] = [ids[j], ids[i]];
    setBusyId(task.id);
    try {
      await whatnowApi.postPlanToday(ids);
      await loadAll();
      onChanged();
    } finally {
      setBusyId(null);
    }
  }

  async function promote(task: Task) {
    if (busyId) return;
    setBusyId(task.id);
    try {
      await whatnowApi.patchTask(task.id, { pinned: true });
      onChanged();
    } finally {
      setBusyId(null);
    }
  }

  async function revive(task: Task) {
    if (busyId) return;
    setBusyId(task.id);
    try {
      await whatnowApi.reviveTask(task.id);
      await loadAll();
      onChanged();
    } finally {
      setBusyId(null);
    }
  }

  const planFull = !!plan && plan.tasks.length >= plan.cap;

  return (
    <div
      className="wn-shelf-backdrop"
      role="presentation"
      onKeyDown={(e) => {
        if (e.key !== "Escape") return;
        e.preventDefault();
        onClose();
      }}
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <aside
        aria-label="Task shelf"
        className="wn-shelf"
        // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- slide-over styled entirely via .wn-shelf CSS; a native <dialog> would add UA positioning/margins/start-invisible behavior that breaks the drawer layout
        role="dialog"
      >
        <header className="wn-shelf-head">
          <h3 className="wn-shelf-title">The shelf</h3>
          <Button aria-label="Close shelf" size="icon" variant="ghost" onClick={onClose}>✕</Button>
        </header>

        {recap && <p className="wn-recap">{recap.summary}</p>}

        <section className="wn-shelf-section">
          <h4 className="wn-shelf-label">
            Today {plan ? `· ${plan.tasks.length}/${plan.cap}` : ""}
            {plan && plan.throughput < plan.cap ? (
              <span className="wn-shelf-hint"> you usually land {plan.throughput}</span>
            ) : null}
          </h4>
          {plan?.tasks.length ? (
            <ul className="wn-shelf-list">
              {plan.tasks.map((t, i) => (
                <li className="wn-shelf-item" key={t.id}>
                  <span className="wn-shelf-item-title">{t.title}</span>
                  <span className="wn-shelf-item-actions">
                    <Button
                      aria-label={`Move ${t.title} up`}
                      className="h-auto p-0"
                      disabled={busyId === t.id || i === 0}
                      variant="link"
                      onClick={() => move(t, -1)}
                    >
                      ↑
                    </Button>
                    <Button
                      aria-label={`Move ${t.title} down`}
                      className="h-auto p-0"
                      disabled={busyId === t.id || i === plan.tasks.length - 1}
                      variant="link"
                      onClick={() => move(t, 1)}
                    >
                      ↓
                    </Button>
                    <Button
                      className="h-auto p-0"
                      disabled={busyId === t.id}
                      variant="link"
                      onClick={() => promote(t)}
                    >
                      do this now
                    </Button>
                    <Button
                      className="h-auto p-0"
                      disabled={busyId === t.id}
                      variant="link"
                      onClick={() => toggleToday(t, false)}
                    >
                      drop
                    </Button>
                  </span>
                </li>
              ))}
            </ul>
          ) : (
            <p className="wn-shelf-empty">No plan yet — promote something from the inbox.</p>
          )}
        </section>

        <section className="wn-shelf-section">
          <h4 className="wn-shelf-label">Inbox</h4>
          {inbox.length ? (
            <ul className="wn-shelf-list">
              {inbox.map((t) => (
                <li className="wn-shelf-item" key={t.id}>
                  <span className="wn-shelf-item-title">
                    {t.title}
                    {t.status === "paused" && <span className="wn-shelf-paused"> · paused</span>}
                  </span>
                  <Button
                    className="h-auto p-0"
                    disabled={busyId === t.id || planFull}
                    title={planFull ? "Today is full — drop something first" : undefined}
                    variant="link"
                    onClick={() => toggleToday(t, true)}
                  >
                    today
                  </Button>
                </li>
              ))}
            </ul>
          ) : (
            <p className="wn-shelf-empty">Empty. Suspiciously calm.</p>
          )}
        </section>

        {decayed.length > 0 && (
          <section className="wn-shelf-section">
            <h4 className="wn-shelf-label">Amnesty · faded quietly</h4>
            <ul className="wn-shelf-list">
              {decayed.map((t) => (
                <li className="wn-shelf-item wn-shelf-item-decayed" key={t.id}>
                  <span className="wn-shelf-item-title">{t.title}</span>
                  <Button
                    className="h-auto p-0"
                    disabled={busyId === t.id}
                    variant="link"
                    onClick={() => revive(t)}
                  >
                    revive
                  </Button>
                </li>
              ))}
            </ul>
          </section>
        )}
      </aside>
    </div>
  );
}
