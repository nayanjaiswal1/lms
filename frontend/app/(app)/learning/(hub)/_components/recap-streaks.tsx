import type { RecapStreak } from "@/lib/server/weekly-recap";

const CADENCE_UNIT = { daily: "day", weekly: "week", monthly: "month" } as const;

export function RecapStreaks({ streaks }: { streaks: RecapStreak[] }) {
  if (streaks.length === 0) return null;
  return (
    <section className="card-base flex flex-col gap-2 p-5">
      <h2 className="subsection-title">Habit streaks</h2>
      <ul className="flex flex-col gap-1 text-sm">
        {streaks.map((s) => (
          <li key={s.name}>
            {s.name}: {s.streak} {CADENCE_UNIT[s.cadence]}
            {s.streak === 1 ? "" : "s"}
          </li>
        ))}
      </ul>
    </section>
  );
}
