import Link from "next/link";
import { FilterChip } from "@nayanjaiswal1/kit/ui/filter-chip";
import { filterChipClass } from "@nayanjaiswal1/kit/lib/filter-chip-class";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "@nayanjaiswal1/kit/ui/popover";
import { toMajorUnits } from "@nayanjaiswal1/kit/lib/money";
import type { Course } from "@/lib/server/courses";
import { humanizeKey } from "@/lib/humanize";
import { getI18n } from "@/lib/server/i18n";

const DIFFICULTIES = ["beginner", "intermediate", "advanced", "expert"] as const;
const PRICES = ["free", "paid"] as const;
const STATUSES = ["enrolled", "new"] as const;
const SORTS = [
  { value: "newest", label: "Newest" },
  { value: "rating", label: "Top rated" },
  { value: "title", label: "A–Z" },
  { value: "popularity", label: "Most popular" },
  { value: "price_asc", label: "Price: low to high" },
  { value: "price_desc", label: "Price: high to low" },
] as const;
const DURATIONS = [
  { value: "lt2", label: "Under 2 hours", min: 0, max: 2 },
  { value: "2to5", label: "2–5 hours", min: 2, max: 5 },
  { value: "5to10", label: "5–10 hours", min: 5, max: 10 },
  { value: "gt10", label: "10+ hours", min: 10, max: Infinity },
] as const;
const MAX_TAGS = 20;

export interface CourseFilterState {
  q: string;
  difficulty: string;
  price: string;
  status: string;
  sort: string;
  tags: string[];
  duration: string;
  priceMin: number | null;
  priceMax: number | null;
}

type RawParams = Partial<
  Record<"q" | "difficulty" | "price" | "status" | "sort" | "tags" | "duration" | "price_min" | "price_max", string>
>;

const parseBound = (v: string | undefined) => {
  const n = v?.trim() ? Number(v) : NaN;
  return Number.isFinite(n) && n >= 0 ? n : null;
};

const pick = <T extends string>(v: string | undefined, allowed: readonly T[]) =>
  allowed.find((a) => a === v) ?? "";

export function parseCourseFilters(raw: RawParams): CourseFilterState {
  return {
    q: (raw.q ?? "").trim(),
    difficulty: pick(raw.difficulty, DIFFICULTIES),
    price: pick(raw.price, PRICES),
    status: pick(raw.status, STATUSES),
    sort: pick(raw.sort, SORTS.map((s) => s.value)) || "newest",
    tags: [...new Set((raw.tags ?? "").split(",").map((t) => t.trim()).filter(Boolean))].slice(0, MAX_TAGS),
    duration: pick(raw.duration, DURATIONS.map((d) => d.value)),
    ...parsePriceRange(raw.price_min, raw.price_max),
  };
}

function parsePriceRange(min: string | undefined, max: string | undefined) {
  const lo = parseBound(min);
  const hi = parseBound(max);
  return lo !== null && hi !== null && lo > hi ? { priceMin: hi, priceMax: lo } : { priceMin: lo, priceMax: hi };
}

function collectTags(courses: Course[]): string[] {
  const counts = new Map<string, number>();
  for (const c of courses) for (const t of c.tags) counts.set(t, (counts.get(t) ?? 0) + 1);
  return [...counts].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([t]) => t);
}

export function catalogFacets(courses: Course[], f: CourseFilterState) {
  const levels = DIFFICULTIES.filter((d) => d === f.difficulty || courses.some((c) => c.difficulty === d));
  const priced = Boolean(f.price || f.priceMin !== null || f.priceMax !== null) || courses.some((c) => !c.is_free);
  const sorts = SORTS.filter((s) => priced || s.value === f.sort || !s.value.startsWith("price_"));
  return { levels, priced, sorts, tags: collectTags(courses) };
}

export function hasActiveFilters(f: CourseFilterState) {
  return Boolean(
    f.q || f.difficulty || f.price || f.status || f.tags.length || f.duration || f.priceMin !== null || f.priceMax !== null,
  );
}

function matchesFacets(c: Course, f: CourseFilterState, currency: string) {
  if (f.tags.length && !f.tags.some((t) => c.tags.includes(t))) return false;
  if (f.duration) {
    const d = DURATIONS.find((x) => x.value === f.duration);
    if (!d || c.estimated_hours === null || c.estimated_hours < d.min || c.estimated_hours >= d.max) return false;
  }
  if (f.priceMin === null && f.priceMax === null) return true;
  const price = toMajorUnits(c.price_cents, currency);
  return (f.priceMin === null || price >= f.priceMin) && (f.priceMax === null || price <= f.priceMax);
}

const byNewest = (a: Course, b: Course) => b.created_at.localeCompare(a.created_at) || a.id.localeCompare(b.id);

export function filterAndSortCourses(
  courses: Course[],
  f: CourseFilterState,
  enrolledIds: Set<string>,
  currency: string,
): Course[] {
  const q = f.q.toLowerCase();
  const out = courses.filter(
    (c) =>
      (!q || [c.title, c.description ?? "", c.instructor_name, ...c.tags].some((s) => s.toLowerCase().includes(q))) &&
      (!f.difficulty || c.difficulty === f.difficulty) &&
      (!f.price || (f.price === "free") === c.is_free) &&
      (!f.status || (f.status === "enrolled") === enrolledIds.has(c.id)) &&
      matchesFacets(c, f, currency),
  );
  const order: Record<string, (a: Course, b: Course) => number> = {
    rating: (a, b) => (b.avg_rating ?? -1) - (a.avg_rating ?? -1) || b.review_count - a.review_count,
    title: (a, b) => a.title.localeCompare(b.title),
    popularity: (a, b) => (b.enrollment_count ?? 0) - (a.enrollment_count ?? 0),
    price_asc: (a, b) => a.price_cents - b.price_cents,
    price_desc: (a, b) => b.price_cents - a.price_cents,
  };
  const primary = order[f.sort];
  return out.sort((a, b) => (primary?.(a, b) ?? 0) || byNewest(a, b));
}

function toParams(next: CourseFilterState) {
  const sp = new URLSearchParams();
  if (next.tags.length) sp.set("tags", next.tags.join(","));
  if (next.duration) sp.set("duration", next.duration);
  if (next.priceMin !== null) sp.set("price_min", String(next.priceMin));
  if (next.priceMax !== null) sp.set("price_max", String(next.priceMax));
  if (next.q) sp.set("q", next.q);
  if (next.difficulty) sp.set("difficulty", next.difficulty);
  if (next.price) sp.set("price", next.price);
  if (next.status) sp.set("status", next.status);
  if (next.sort !== "newest") sp.set("sort", next.sort);
  return sp;
}

function href(base: string, f: CourseFilterState, patch: Partial<CourseFilterState>) {
  const qs = toParams({ ...f, ...patch }).toString();
  return qs ? `${base}?${qs}` : base;
}

type FilterField = "difficulty" | "price" | "status" | "sort" | "tags" | "duration" | "range";

export async function CourseFilters({
  filters,
  basePath,
  fields = ["difficulty", "tags", "price", "range", "duration", "status", "sort"],
  courses = [],
  currency,
}: {
  filters: CourseFilterState;
  basePath: string;
  fields?: FilterField[];
  courses?: Course[];
  currency?: string;
}) {
  const { t, text } = await getI18n();
  const f = filters;
  const { levels, priced, sorts, tags } = catalogFacets(courses, f);
  const to = (patch: Partial<CourseFilterState>) => href(basePath, f, patch);
  const all = (key: "difficulty" | "price" | "status" | "duration", value: string) => ({
    label: t("All"),
    href: to({ [key]: "" }),
    active: !value,
  });

  const toggleTag = (t: string) => (f.tags.includes(t) ? f.tags.filter((x) => x !== t) : [...f.tags, t]);
  const tagOptions = [...new Set([...f.tags, ...tags])];
  const hasRange = f.priceMin !== null || f.priceMax !== null;
  const rangeParams = toParams({ ...f, priceMin: null, priceMax: null });

  const chips: Record<FilterField, React.ReactNode> = {
    tags: tagOptions.length ? (
      <FilterChip
        filtered={f.tags.length > 0}
        key="tags"
        label={f.tags.length ? t("Tags ({count})", { count: f.tags.length }) : t("Tags")}
        options={[
          { label: t("All"), href: to({ tags: [] }), active: f.tags.length === 0 },
          ...tagOptions.map((t) => ({ label: humanizeKey(t), href: to({ tags: toggleTag(t) }), active: f.tags.includes(t) })),
        ]}
        showValue={false}
      />
    ) : null,
    duration: (
      <FilterChip
        filtered={Boolean(f.duration)}
        key="duration"
        label={t("Duration")}
        options={[
          all("duration", f.duration),
          ...DURATIONS.map((d) => ({ label: t(d.label), href: to({ duration: d.value }), active: f.duration === d.value })),
        ]}
      />
    ),
    range: priced ? (
      <Popover key="range">
        <PopoverTrigger className={filterChipClass(hasRange)}>{t("Price range")}</PopoverTrigger>
        <PopoverContent align="start" className="w-64">
          <form action={basePath} className="flex flex-col gap-3" method="get">
            {[...rangeParams].map(([k, v]) => (
              <input key={k} name={k} type="hidden" value={v} />
            ))}
            {currency && <p className="text-xs text-muted-foreground">{t("Prices in {currency}. A minimum above the maximum is swapped.", { currency })}</p>}
            <div className="flex items-center gap-2">
              <Input aria-label={t("Minimum price")} defaultValue={f.priceMin ?? ""} min={0} name="price_min" placeholder={currency ? t("Min {currency}", { currency }) : t("Min")} step="any" type="number" />
              <span aria-hidden>–</span>
              <Input aria-label={t("Maximum price")} defaultValue={f.priceMax ?? ""} min={0} name="price_max" placeholder={currency ? t("Max {currency}", { currency }) : t("Max")} step="any" type="number" />
            </div>
            <button className="h-9 rounded-md bg-primary px-3 text-sm font-medium text-primary-foreground" type="submit">
              {t("Apply")}
            </button>
          </form>
        </PopoverContent>
      </Popover>
    ) : null,
    difficulty: levels.length > 1 || f.difficulty ? (
      <FilterChip
        filtered={Boolean(f.difficulty)}
        key="difficulty"
        label={t("Level")}
        options={[
          all("difficulty", f.difficulty),
          ...levels.map((d) => ({ label: text(d), href: to({ difficulty: d }), active: f.difficulty === d })),
        ]}
      />
    ) : null,
    price: priced ? (
      <FilterChip
        filtered={Boolean(f.price)}
        key="price"
        label={t("Price")}
        options={[all("price", f.price), ...PRICES.map((p) => ({ label: text(p), href: to({ price: p }), active: f.price === p }))]}
      />
    ) : null,
    status: (
      <FilterChip
        filtered={Boolean(f.status)}
        key="status"
        label={t("Show")}
        options={[
          all("status", f.status),
          { label: t("Enrolled"), href: to({ status: "enrolled" }), active: f.status === "enrolled" },
          { label: t("Not started"), href: to({ status: "new" }), active: f.status === "new" },
        ]}
      />
    ),
    sort: (
      <FilterChip
        filtered={f.sort !== "newest"}
        key="sort"
        label={t("Sort")}
        options={sorts.map((o) => ({ label: t(o.label), href: to({ sort: o.value }), active: f.sort === o.value }))}
      />
    ),
  };

  return (
    <nav aria-label={t("Filter courses")} className="mb-6 flex flex-wrap items-center gap-2">
      {fields.map((k) => chips[k])}
      {hasActiveFilters(f) && (
        <Link className="px-1 text-xs font-medium text-primary hover:underline" href={basePath} replace scroll={false}>
          {t("Clear")}
        </Link>
      )}
    </nav>
  );
}
