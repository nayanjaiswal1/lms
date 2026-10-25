import Link from "next/link"
import type { ReactNode } from "react"
import ROUTES from "@/lib/routes"
import { cn } from "@/lib/utils"

export const TAB_VALUES = [
  "overview",
  "courses",
  "access",
  "audit",
] as const

export type TabValue = (typeof TAB_VALUES)[number]

interface TabDef {
  value: TabValue
  label: string
  content: ReactNode
}

// Each tab is its own route (/users/<id>, /users/<id>/courses, …) so a refresh or a shared link lands on the
// same section. Only the active tab's content is rendered.
export function UserDetailTabs({ tabs, active, userId }: { tabs: TabDef[]; active: TabValue; userId: string }) {
  return (
    <div className="mt-8">
      <nav aria-label="User sections" className="inline-flex rounded-lg bg-muted p-1">
        {tabs.map((t) => (
          <Link
            aria-current={t.value === active ? "page" : undefined}
            className={cn(
              "rounded-md px-3 py-1.5 text-sm font-medium transition-colors duration-fast ease-smooth",
              t.value === active ? "bg-background text-foreground shadow-raised" : "text-muted-foreground hover:text-foreground",
            )}
            href={ROUTES.userDetailTab(userId, t.value)}
            key={t.value}
          >
            {t.label}
          </Link>
        ))}
      </nav>
      <div className="mt-4">{tabs.find((t) => t.value === active)?.content}</div>
    </div>
  )
}
