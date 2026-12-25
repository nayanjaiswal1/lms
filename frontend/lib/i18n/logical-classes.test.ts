import { readdirSync, readFileSync } from "node:fs"
import { join, relative, sep } from "node:path"
import { fileURLToPath } from "node:url"
import { expect, test } from "vite-plus/test"

const ROOT = fileURLToPath(new URL("../..", import.meta.url))

const PHYSICAL_BY_DESIGN = [
  "components/algo-visualizer/",
  "components/courses/course-sidebar-rail.tsx",
  "components/courses/design-canvas.tsx",
  "components/courses/practice-layout-menu.tsx",
  "components/courses/practice-layout-settings.tsx",
  "components/focus-wall/",
  "components/gitlab-planning/eisenhower-matrix.tsx",
  "components/habits/daily-habit-wheel.tsx",
  "components/habits/habit-print-export.tsx",
  "components/highlights/highlight-popup.tsx",
  "components/journal/journal-toolbar.tsx",
  "components/labs/lab-fixed-console.tsx",
  "components/labs/lab-session-pill.tsx",
  "components/labs/lab-terminal.tsx",
  "components/paths/roadmap-graph",
]

const VALUE = String.raw`(?:\d|\[|\(|auto|px|full)`
const PHYSICAL_CLASS = new RegExp(
  String.raw`(?<=[\s"'\x60:!])-?(?:(?:ml|mr|pl|pr|left|right|scroll-[mp][lr])-${VALUE}|(?:border|rounded)-[lr](?=[-\s"'\x60])|rounded-[tb][lr](?=[-\s"'\x60])|text-(?:left|right)(?=[\s"'\x60]))`,
)
const CENTRED = /translate-x-1\/2/

function tsxFiles(dir: string): string[] {
  return readdirSync(join(ROOT, dir), { recursive: true, encoding: "utf8" })
    .filter((file) => file.endsWith(".tsx"))
    .map((file) => relative(ROOT, join(ROOT, dir, file)).split(sep).join("/"))
}

test("direction-dependent Tailwind classes use the logical form (ms, pe, start, text-end)", () => {
  const offenders = [...tsxFiles("app"), ...tsxFiles("components")]
    .filter((file) => !PHYSICAL_BY_DESIGN.some((prefix) => file.startsWith(prefix)))
    .flatMap((file) =>
      readFileSync(join(ROOT, file), "utf8")
        .split("\n")
        .flatMap((line, i) => {
          const match = CENTRED.test(line) ? null : PHYSICAL_CLASS.exec(line)
          return match ? [`${file}:${i + 1} ${match[0]}`] : []
        }),
    )
  expect(offenders).toEqual([])
})
