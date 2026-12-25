import type { ReactNode } from "react"
import type { MessageKey } from "@/lib/i18n/messages/en"
import { LANGUAGE_OPTIONS } from "@/lib/constants"

export type AppLocale = (typeof LANGUAGE_OPTIONS)[number]["value"]
export const PSEUDO_RTL_LOCALE = "ar-XB"
export type Locale = AppLocale | typeof PSEUDO_RTL_LOCALE
export type Messages = Partial<Record<MessageKey, string>>

const DEFAULT_LOCALE: AppLocale = "en"
export const LOCALE_COOKIE = "locale"
export const LOCALE_COOKIE_MAX_AGE = 60 * 60 * 24 * 365

export function appLocale(value: string | null | undefined): AppLocale | null {
  return LANGUAGE_OPTIONS.find((o) => o.value === value)?.value ?? null
}

function preferredLocale(acceptLanguage: string | null | undefined): AppLocale | null {
  const ranked = (acceptLanguage ?? "")
    .split(",")
    .map((part) => {
      const [tag, ...params] = part.trim().split(";")
      const q = params.map((p) => p.trim()).find((p) => p.startsWith("q="))
      return { language: tag.toLowerCase().split("-")[0], q: q ? Number(q.slice(2)) : 1 }
    })
    .filter(({ q }) => q > 0)
    .sort((a, b) => b.q - a.q)
  for (const { language } of ranked) {
    const match = appLocale(language)
    if (match) return match
  }
  return null
}

interface LocaleSources {
  account?: string | null
  cookie?: string | null
  acceptLanguage?: string | null
  allowPseudo?: boolean
}

export function resolveLocale({ account, cookie, acceptLanguage, allowPseudo }: LocaleSources): Locale {
  if (allowPseudo && cookie === PSEUDO_RTL_LOCALE) return PSEUDO_RTL_LOCALE
  return appLocale(account) ?? appLocale(cookie) ?? preferredLocale(acceptLanguage) ?? DEFAULT_LOCALE
}

export function localeDirection(locale: Locale): "ltr" | "rtl" {
  return locale === PSEUDO_RTL_LOCALE ? "rtl" : "ltr"
}

type Params<T> = Record<string, T>
interface PluralForms {
  one: MessageKey
  other: MessageKey
}

export interface I18n {
  locale: Locale
  intlLocale: string | undefined
  t: (key: MessageKey, params?: Params<string | number>) => string
  text: (english: string) => string
  plural: (forms: PluralForms, count: number, params?: Params<string | number>) => string
  rich: (key: MessageKey, params: Params<ReactNode>) => ReactNode[]
}

const PLACEHOLDER = /\{(\w+)\}/g

export type Translate = Pick<I18n, "t" | "text" | "plural" | "intlLocale">

export function createI18n(locale: Locale, messages: Messages | null): I18n {
  const catalog: Record<string, string | undefined> = messages ?? {}
  const text = (english: string): string => {
    if (locale === PSEUDO_RTL_LOCALE) return `[${english}]`
    return (Object.hasOwn(catalog, english) && catalog[english]) || english
  }
  const t: I18n["t"] = (key, params) => {
    const template = text(key)
    return params ? template.replace(PLACEHOLDER, (raw, name: string) => (Object.hasOwn(params, name) ? String(params[name]) : raw)) : template
  }
  const rules = new Intl.PluralRules(locale === PSEUDO_RTL_LOCALE ? "en" : locale)
  return {
    locale,
    intlLocale: locale === "hi" ? "hi-IN" : undefined,
    t,
    text,
    plural: (forms, count, params) => t(rules.select(count) === "one" ? forms.one : forms.other, { count, ...params }),
    rich: (key, params) => text(key).split(PLACEHOLDER).map((part, i) => (i % 2 === 1 ? params[part] : part)),
  }
}

export const ENGLISH: Translate = createI18n("en", null)
