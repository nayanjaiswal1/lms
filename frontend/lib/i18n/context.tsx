"use client"

import "@/lib/zod-messages";
import { createContext, useContext, useMemo } from "react"
import { createI18n, type I18n, type Locale, type Messages } from "@/lib/i18n/translate"

const I18nContext = createContext<I18n>(createI18n("en", null))

interface I18nProviderProps {
  locale: Locale
  messages: Messages | null
  children: React.ReactNode
}

export function I18nProvider({ locale, messages, children }: I18nProviderProps) {
  const value = useMemo(() => createI18n(locale, messages), [locale, messages])
  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>
}

export function useI18n(): I18n {
  return useContext(I18nContext)
}
