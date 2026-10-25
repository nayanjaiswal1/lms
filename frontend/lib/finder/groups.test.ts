import { describe, expect, it } from "vite-plus/test";
import { Home } from "lucide-react";
import { buildGroups, finderLevels, siblingsOf } from "@/lib/finder/groups";
import type { FinderEntry, FinderGroup } from "@/lib/finder/scope-actions";

const entry = (label: string, over: Partial<FinderEntry> = {}): FinderEntry => ({
  label,
  href: `/x/${label}`,
  kind: "course",
  ...over,
});
const scope: FinderGroup[] = [
  { label: "This path", entries: [entry("Two Sum", { kind: "item" })], browse: true },
  { label: "Courses", entries: [entry("SQL Mastery", { object: { kind: "course", slug: "sql" } })] },
];
const nav = { label: "Dashboard", href: "/dashboard", icon: Home };
const base = { sections: [{ label: "Overview", items: [nav] }], allItems: [nav], onPath: () => false, inside: null, query: "", level: 0 };
const labels = (args: Partial<Parameters<typeof buildGroups>[0]>) => buildGroups({ ...base, scope, ...args }).map((g) => g.label);

describe("finder groups", () => {
  it("lists the object you are on and the pages, but not your other objects, until you search", () => {
    expect(labels({})).toEqual(["This path", "Overview"]);
  });

  it("adds other objects once there is a query, matching by title", () => {
    expect(labels({ query: "sql" })).toEqual(["Courses"]);
  });

  it("ranks a title match above a description-only match", () => {
    const courses: FinderGroup[] = [
      { label: "Courses", entries: [entry("Production Debugging", { description: "fix sql bugs" }), entry("SQL Mastery")] },
    ];
    const first = buildGroups({ ...base, scope: courses, query: "sql" })[0].rows[0];
    expect(first.label).toBe("SQL Mastery");
  });

  it("shows only the picked level", () => {
    const levels = finderLevels(scope);
    expect(levels).toEqual(["All", "This path", "Courses", "Pages"]);
    expect(labels({ level: levels.indexOf("Courses") })).toEqual(["Courses"]);
    expect(labels({ level: levels.indexOf("Pages") })).toEqual(["Overview"]);
  });

  it("inside an object shows only its entries, filtered by the query", () => {
    const inside = { kind: "course" as const, slug: "sql", label: "SQL Mastery", entries: [entry("Joins"), entry("Indexes")] };
    const rows = buildGroups({ ...base, scope, inside, query: "ind" }).flatMap((g) => g.rows.map((r) => r.label));
    expect(rows).toEqual(["Indexes"]);
  });

  it("a breadcrumb step offers the pages directly under it plus the objects whose parent it is", () => {
    const page = (href: string) => ({ label: href, href, icon: Home });
    const items = [page("/paths/roadmaps"), page("/paths/roadmaps/deep"), page("/labs/x")];
    const mine: FinderGroup[] = [{ label: "Paths", entries: [entry("Python", { href: "/paths/python", parent: "/paths" }), entry("Other", { parent: "/x" })] }];
    expect(siblingsOf("/paths", items, mine).map((s) => s.href)).toEqual(["/paths/roadmaps", "/paths/python"]);
  });
});
