export interface Cell {
  date: string
  count: number
}

const MONTH_LABELS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
const MIN_WEEKS_BETWEEN_LABELS = 3

export function monthLabels(weeks: (Cell | null)[][]): (string | null)[] {
  const labels: (string | null)[] = []
  let lastMonth = -1
  let lastShown = -1
  weeks.forEach((week, i) => {
    labels.push(null)
    const cells = week.filter((c): c is Cell => c !== null)
    if (cells.length === 0) return
    const month = new Date(cells[cells.length - 1].date).getUTCMonth()
    if (month === lastMonth) return
    lastMonth = month
    if (lastShown >= 0 && i - lastShown < MIN_WEEKS_BETWEEN_LABELS) labels[lastShown] = null
    labels[i] = MONTH_LABELS[month]
    lastShown = i
  })
  return labels
}
