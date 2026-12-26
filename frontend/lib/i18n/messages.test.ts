import { readdirSync, readFileSync } from "node:fs"
import { join } from "node:path"
import { describe, expect, it } from "vite-plus/test"
import { en } from "@/lib/i18n/messages/en"
import { hi } from "@/lib/i18n/messages/hi"
import { ALL_NAV_ITEMS, SETTINGS_NAV, TUTOR_NAV_GROUPS } from "@/lib/nav"

const CATALOGS: Record<string, object> = { hi }
const placeholders = (text: string) => (text.match(/\{\w+\}/g) ?? []).sort()

const source = ["app", "components", "lib"]
  .flatMap((dir) => readdirSync(dir, { recursive: true, encoding: "utf8" }).map((file) => join(dir, file)))
  .filter((file) => /\.tsx?$/.test(file) && !file.includes(join("i18n", "messages")))
  .map((file) => readFileSync(file, "utf8").replace(/\\(["'])/g, "$1"))
  .join("\n")

describe.each(Object.entries(CATALOGS))("%s messages", (_locale, catalog) => {
  const messages = catalog as Record<string, string>

  it("translate every English message and nothing else", () => {
    expect(en.filter((key) => !messages[key])).toEqual([])
    expect(Object.keys(messages).filter((key) => !(en as readonly string[]).includes(key))).toEqual([])
  })

  it("keep the placeholders of the English message", () => {
    expect(en.filter((key) => String(placeholders(messages[key] ?? "")) !== String(placeholders(key)))).toEqual([])
  })
})

describe("English messages", () => {
  it("are unique and still used somewhere in the app", () => {
    expect(en.filter((key, i) => (en as readonly string[]).indexOf(key) !== i || !source.includes(key))).toEqual([])
  })

  it("cover every navigation label and description", () => {
    const items = [...Object.values(ALL_NAV_ITEMS), ...[...SETTINGS_NAV, ...TUTOR_NAV_GROUPS].flatMap((group) => group.items)]
    const texts = items.flatMap((item) => [item.label, item.description]).filter((text) => text !== undefined)
    expect(texts.filter((text) => !(en as readonly string[]).includes(text))).toEqual([])
  })
})
