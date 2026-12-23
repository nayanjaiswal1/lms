import { describe, expect, it } from "vite-plus/test";
import { Home } from "lucide-react";
import { buildGroups, finderLevels, mergeScope, siblingsOf } from "@/lib/finder/groups";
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

  it("shows only the first rows of a big object at All, and all of them at its own level", () => {
    const big: FinderGroup[] = [{ label: "This path", entries: Array.from({ length: 30 }, (_, i) => entry(`P${i}`)), browse: true }];
    const rows = (level: number) => buildGroups({ ...base, scope: big, level })[0].rows.length;
    expect(rows(0)).toBe(5);
    expect(rows(1)).toBe(30);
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

  it("lists a page under another listed page only once you search for it", () => {
    const page = (label: string, href: string) => ({ label, href, icon: Home });
    const items = [page("Learning", "/learning"), page("Notebook", "/learning/subjects")];
    const rows = (query: string) =>
      buildGroups({ ...base, scope: [], sections: [{ label: "Pages", items }], allItems: items, query }).flatMap((g) => g.rows.map((r) => r.label));
    expect(rows("")).toEqual(["Learning"]);
    expect(rows("notebook")).toEqual(["Notebook"]);
  });

  it("lists only your recent and most visited pages while the box is empty, each page once, never the page you are on", () => {
    const page = (label: string) => ({ label, href: `/${label}`, icon: Home });
    const [a, b, c, d] = ["a", "b", "c", "d"].map(page);
    const args = { ...base, scope: [], sections: [{ label: "Pages", items: [a, b, c, d] }], allItems: [a, b, c, d], onPath: (i: { href: string }) => i.href === "/a" };
    const groups = buildGroups({ ...args, visits: { recent: ["/a", "/b", "/c", "/zzz"], frequent: ["/b", "/d", "/a"] } });
    expect(groups.map((g) => [g.label, g.rows.map((r) => r.label)])).toEqual([
      ["Recent", ["b", "c"]],
      ["Most visited", ["d"]],
    ]);
    expect(buildGroups({ ...args, query: "b", visits: { recent: ["/b"], frequent: [] } }).map((g) => g.label)).toEqual(["Results"]);
  });

  it("adds catalog courses to your enrolled ones without repeating a course you already have", () => {
    const found: FinderGroup = { label: "Courses", entries: [entry("SQL Mastery"), entry("Go Basics")] };
    expect(mergeScope(scope, found)[1].entries.map((e) => e.label)).toEqual(["SQL Mastery", "Go Basics"]);
    expect(mergeScope([], found).map((g) => g.label)).toEqual(["Courses"]);
  });
});
