import { describe, expect, it } from "vite-plus/test"
import { monthLabels } from "@/lib/profile/activity-calendar"

const week = (date: string) => [{ date, count: 0 }]

describe("monthLabels", () => {
  it("drops a month label that would sit under the next one", () => {
    const labels = monthLabels([week("2026-01-31"), week("2026-02-07"), week("2026-02-14"), week("2026-02-21"), week("2026-03-07")])
    expect(labels).toEqual([null, "Feb", null, null, "Mar"])
  })
})
