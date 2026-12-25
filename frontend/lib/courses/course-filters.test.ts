import { describe, expect, it, vi } from "vite-plus/test";
import { catalogFacets, filterAndSortCourses, parseCourseFilters } from "@/components/courses/course-filters";
import type { Course } from "@/lib/server/courses";

vi.mock("server-only", () => ({}));

const course = (id: string, over: Partial<Course>): Course =>
  ({
    id,
    title: id,
    description: null,
    instructor_name: "i",
    difficulty: "beginner",
    tags: [],
    price_cents: 0,
    is_free: true,
    estimated_hours: null,
    avg_rating: null,
    review_count: 0,
    created_at: "2026-01-01T00:00:00Z",
    ...over,
  }) as Course;

const run = (courses: Course[], raw: Record<string, string>) =>
  filterAndSortCourses(courses, parseCourseFilters(raw), new Set(), "INR").map((c) => c.id);

const catalog = [
  course("a", { tags: ["go", "sql"], price_cents: 50000, is_free: false, estimated_hours: 1, enrollment_count: 5 }),
  course("b", { tags: ["sql"], price_cents: 150000, is_free: false, estimated_hours: 4, enrollment_count: 50 }),
  course("c", { tags: ["react"], estimated_hours: 12, enrollment_count: 9 }),
  course("d", { tags: [], estimated_hours: null }),
];

describe("course catalog facets", () => {
  it("tags match any selected tag", () => {
    expect(run(catalog, { tags: "go,react", sort: "title" })).toEqual(["a", "c"]);
  });

  it("duration buckets use half-open hour ranges and drop unknown durations", () => {
    expect(run(catalog, { duration: "lt2" })).toEqual(["a"]);
    expect(run(catalog, { duration: "gt10" })).toEqual(["c"]);
  });

  it("price range is in major units, inclusive, and an inverted range is swapped", () => {
    expect(run(catalog, { price_min: "500", price_max: "500" })).toEqual(["a"]);
    expect(run(catalog, { price_min: "2000", price_max: "400", sort: "title" })).toEqual(["a", "b"]);
  });

  it("facets combine with existing filters", () => {
    expect(run(catalog, { tags: "sql", price: "paid", duration: "2to5" })).toEqual(["b"]);
  });

  it("sorts by popularity and price with a stable tie-break", () => {
    expect(run(catalog, { sort: "popularity" })).toEqual(["b", "c", "a", "d"]);
    expect(run(catalog, { sort: "price_desc" })).toEqual(["b", "a", "c", "d"]);
    expect(run(catalog, { sort: "price_asc" })).toEqual(["c", "d", "a", "b"]);
  });

  it("ignores junk params instead of emptying the catalog", () => {
    expect(run(catalog, { duration: "bogus", price_min: "abc", price_max: "-3", sort: "nope" })).toHaveLength(4);
  });
});

describe("catalog facet options", () => {
  const facets = (courses: Course[], raw: Record<string, string> = {}) => catalogFacets(courses, parseCourseFilters(raw));

  it("offers only levels present in the data, keeping an active one", () => {
    expect(facets(catalog).levels).toEqual(["beginner"]);
    expect(facets(catalog, { difficulty: "expert" }).levels).toEqual(["beginner", "expert"]);
  });

  it("hides price sorts and filters when every course is free", () => {
    const free = facets([catalog[2], catalog[3]]);
    expect(free.priced).toBe(false);
    expect(free.sorts.map((s) => s.value)).not.toContain("price_asc");
    expect(facets(catalog).sorts.map((s) => s.value)).toContain("price_desc");
  });
});
