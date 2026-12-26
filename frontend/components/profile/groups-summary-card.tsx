import { Badge } from '@nayanjaiswal1/kit/ui/badge'
import type { Group } from '@/lib/server/groups'
import { getI18n } from "@/lib/server/i18n"

interface Props {
  groups: Group[]
}

export async function GroupsSummaryCard({ groups }: Props) {
  const { t, plural } = await getI18n()
  return (
    <section aria-label={t("Groups joined")} className="card-base p-6 flex-1">
      <h2 className="text-sm font-semibold text-foreground mb-2">{t("Groups")}</h2>
      <p className="text-2xl font-bold text-foreground tabular-nums">{groups.length}</p>
      <p className="text-xs text-muted-foreground">
        {plural({ one: "group joined", other: "groups joined" }, groups.length)}
      </p>

      {groups.length > 0 && (
        <ul className="flex flex-wrap gap-1.5 pt-2 mt-2 border-t border-border">
          {groups.map((group) => (
            <li key={group.id}>
              <Badge variant="secondary">{group.name}</Badge>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
