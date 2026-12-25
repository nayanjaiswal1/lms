import { formatDateTime } from "@/lib/tickets/format";
import type { ViewAsHistoryEntry } from "@/lib/view-as";
import { getI18n } from "@/lib/server/i18n";

export async function ViewAsHistoryCard({ entries }: { entries: ViewAsHistoryEntry[] }) {
  const { t, intlLocale } = await getI18n();
  if (entries.length === 0) return null;
  return (
    <section aria-labelledby="view-as-heading" className="card-base space-y-5 p-6">
      <div>
        <h2 className="text-lg font-semibold text-foreground" id="view-as-heading">
          {t("Support access")}
        </h2>
        <p className="text-sm text-muted-foreground">
          {t("Platform support can view your account read-only to help with a problem. They cannot change anything. Each view is limited to 30 minutes and recorded here.")}
        </p>
      </div>
      <ul className="divide-y divide-border">
        {entries.map((e) => (
          <li className="py-3 text-sm" key={e.id}>
            <p className="font-medium">
              {e.open
                ? t("{start} · in progress", { start: formatDateTime(e.started_at, intlLocale) })
                : t("{start} to {end}", { start: formatDateTime(e.started_at, intlLocale), end: formatDateTime(e.ended_at, intlLocale) })}
            </p>
            <p className="break-words text-muted-foreground">{e.reason}</p>
          </li>
        ))}
      </ul>
    </section>
  );
}
