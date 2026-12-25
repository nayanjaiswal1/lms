import { describe, expect, it } from "vite-plus/test"
import { createI18n, localeDirection, PSEUDO_RTL_LOCALE, resolveLocale } from "@/lib/i18n/translate"

describe("resolveLocale", () => {
  it("prefers the account, then the cookie, then the browser, then English", () => {
    expect(resolveLocale({ account: "en", cookie: "hi", acceptLanguage: "hi" })).toBe("en")
    expect(resolveLocale({ account: null, cookie: "hi", acceptLanguage: "en" })).toBe("hi")
    expect(resolveLocale({ cookie: "xx", acceptLanguage: "fr-FR,hi-IN;q=0.8,en;q=0.5" })).toBe("hi")
    expect(resolveLocale({ acceptLanguage: "en;q=0.4, hi;q=0" })).toBe("en")
    expect(resolveLocale({ acceptLanguage: "fr" })).toBe("en")
  })

  it("accepts the pseudo right-to-left locale only from the cookie and only when allowed", () => {
    expect(resolveLocale({ cookie: PSEUDO_RTL_LOCALE, account: "hi", allowPseudo: true })).toBe(PSEUDO_RTL_LOCALE)
    expect(resolveLocale({ cookie: PSEUDO_RTL_LOCALE, account: "hi", allowPseudo: false })).toBe("hi")
    expect(resolveLocale({ account: PSEUDO_RTL_LOCALE, acceptLanguage: PSEUDO_RTL_LOCALE, allowPseudo: true })).toBe("en")
    expect(localeDirection(PSEUDO_RTL_LOCALE)).toBe("rtl")
  })
})

describe("createI18n", () => {
  it("falls back to English for a missing message and fills placeholders", () => {
    const i18n = createI18n("hi", { "Due {date}": "{date} तक" })
    expect(i18n.t("Due {date}", { date: "5" })).toBe("5 तक")
    expect(i18n.t("Sign in")).toBe("Sign in")
    expect(i18n.text("A course title")).toBe("A course title")
    expect(i18n.text("constructor")).toBe("constructor")
  })

  it("follows each language's plural rule", () => {
    const forms = { one: "{count} hour ago", other: "{count} hours ago" } as const
    expect(createI18n("en", null).plural(forms, 0)).toBe("0 hours ago")
    expect(createI18n("hi", null).plural(forms, 0)).toBe("0 hour ago")
  })
})
