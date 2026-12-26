"use client"

import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { cn } from '@/lib/utils'
import { SETTINGS_NAV, type NavGroup } from '@/lib/nav'
import { useI18n } from "@/lib/i18n/context"

type SettingsNavItem = NavGroup['items'][number]

function isActiveItem(item: SettingsNavItem, pathname: string): boolean {
  return item.exact ? pathname === item.href : pathname.startsWith(item.href)
}

function showActiveTab(el: HTMLAnchorElement | null) {
  const strip = el?.parentElement
  if (el && strip) strip.scrollLeft = el.offsetLeft - strip.offsetLeft - (strip.clientWidth - el.clientWidth) / 2
}

export function SettingsMobileNav({ groups = SETTINGS_NAV }: { groups?: NavGroup[] }) {
  const { t, text } = useI18n()
  const pathname = usePathname()
  const items = groups.flatMap((group) => group.items)
  if (items.length <= 1) return null

  return (
    <nav aria-label={t("Settings sections")} className="mb-6 lg:hidden">
      <div className="flex gap-1 overflow-x-auto rounded-lg bg-muted p-1">
        {items.map((item) => {
          const Icon = item.icon
          const isActive = isActiveItem(item, pathname)
          return (
            <Link
              aria-current={isActive ? 'page' : undefined}
              className={cn(
                'flex min-h-11 flex-1 shrink-0 items-center justify-center gap-2 whitespace-nowrap rounded-md px-4 text-sm font-medium',
                'transition-colors duration-fast ease-smooth',
                'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                isActive
                  ? 'bg-background text-foreground shadow-sm'
                  : 'text-muted-foreground hover:text-foreground'
              )}
              href={item.href}
              key={item.href}
              ref={isActive ? showActiveTab : undefined}
            >
              <Icon aria-hidden="true" className={cn('h-4 w-4 shrink-0', isActive && 'text-primary')} />
              {text(item.label)}
            </Link>
          )
        })}
      </div>
    </nav>
  )
}

export function SettingsDesktopNav({ groups = SETTINGS_NAV }: { groups?: NavGroup[] }) {
  const { t, text } = useI18n()
  const pathname = usePathname()
  if (groups.flatMap((group) => group.items).length <= 1) return null

  return (
    <aside className="hidden w-full shrink-0 lg:sticky lg:top-20 lg:block lg:w-52">
      <nav aria-label={t("Settings sections")} className="space-y-6">
        {groups.map((group) => (
          <div className="space-y-1" key={group.label ?? 'group'}>
            {group.label && (
              <p className="px-3 pb-1 text-xs font-medium text-muted-foreground">{text(group.label)}</p>
            )}
            {group.items.map((item) => {
              const Icon = item.icon
              const isActive = isActiveItem(item, pathname)
              return (
                <Link
                  aria-current={isActive ? 'page' : undefined}
                  className={cn(
                    'relative flex min-h-10 items-center gap-3 rounded-md px-3 text-sm font-medium',
                    'transition-colors duration-fast ease-smooth',
                    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                    isActive
                      ? 'bg-primary/10 text-primary before:absolute before:inset-y-2 before:start-0 before:w-0.5 before:rounded-full before:bg-primary'
                      : 'text-muted-foreground hover:bg-muted hover:text-foreground'
                  )}
                  href={item.href}
                  key={item.href}
                >
                  <Icon aria-hidden="true" className="h-4 w-4 shrink-0" />
                  {text(item.label)}
                </Link>
              )
            })}
          </div>
        ))}
      </nav>
    </aside>
  )
}
