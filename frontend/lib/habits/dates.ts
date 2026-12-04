export function daysInMonth(month: string): number {
  const [y, m] = month.split("-").map(Number)
  return new Date(Date.UTC(y, m, 0)).getUTCDate()
}

export function shiftMonth(month: string, delta: number): string {
  const [y, m] = month.split("-").map(Number)
  const d = new Date(Date.UTC(y, m - 1 + delta, 1))
  return `${d.getUTCFullYear()}-${String(d.getUTCMonth() + 1).padStart(2, "0")}`
}

export function monthLabel(month: string): string {
  const [y, m] = month.split("-").map(Number)
  return new Date(Date.UTC(y, m - 1, 1)).toLocaleDateString("en-US", {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  })
}

export function todayInMonth(month: string): number | null {
  const now = new Date()
  const current = `${now.getUTCFullYear()}-${String(now.getUTCMonth() + 1).padStart(2, "0")}`
  return month === current ? now.getUTCDate() : null
}

export function elapsedDays(month: string, days: number): number {
  const today = todayInMonth(month)
  if (today !== null) return today
  const now = new Date()
  const current = `${now.getUTCFullYear()}-${String(now.getUTCMonth() + 1).padStart(2, "0")}`
  return month < current ? days : 0
}

export function dateAt(month: string, day: number): string {
  const [y, m] = month.split("-").map(Number)
  return `${y}-${String(m).padStart(2, "0")}-${String(day).padStart(2, "0")}`
}

export function firstOfMonth(month: string): string {
  return `${month}-01`
}

export function weekdayOfDay(month: string, day: number): number {
  const [y, m] = month.split("-").map(Number)
  return new Date(Date.UTC(y, m - 1, day)).getUTCDay()
}

export function weekStarts(month: string): string[] {
  const [y, m] = month.split("-").map(Number)
  const monthStart = new Date(Date.UTC(y, m - 1, 1))
  const monthEnd = new Date(Date.UTC(y, m, 0))
  const day = monthStart.getUTCDay()
  const offset = (day + 6) % 7
  const cur = new Date(monthStart)
  cur.setUTCDate(monthStart.getUTCDate() - offset)

  const starts: string[] = []
  while (cur <= monthEnd) {
    starts.push(cur.toISOString().slice(0, 10))
    cur.setUTCDate(cur.getUTCDate() + 7)
  }
  return starts
}

export function weekDayRange(weekStart: string, month: string, daysInMonthCount: number): [number, number] {
  const startDay = weekStart.startsWith(`${month}-`) ? Number(weekStart.slice(8, 10)) : 1

  const [wy, wm, wd] = weekStart.split("-").map(Number)
  const end = new Date(Date.UTC(wy, wm - 1, wd + 6))
  const endMonth = `${end.getUTCFullYear()}-${String(end.getUTCMonth() + 1).padStart(2, "0")}`
  const endDay = endMonth === month ? end.getUTCDate() : daysInMonthCount

  return [startDay, endDay]
}
