import Link from "next/link";
import { WeakSpotList } from "@/app/(app)/learning/(hub)/_components/weak-spot-list";
import { ACCESS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";
import type { WeakSpotView } from "@/lib/server/mistakes";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

export const metadata = { title: "Mistakes" };

const VIEWS: { view: WeakSpotView; label: string }[] = [
  { view: "open", label: "Weak spots" },
  { view: "improving", label: "Improving" },
  { view: "resolved", label: "Mastered" },
];

export default async function MistakesPage({ searchParams }: { searchParams: Promise<{ view?: string; offset?: string }> }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  const p = await searchParams;
  const view = VIEWS.find((v) => v.view === p.view)?.view ?? "open";
  const parsed = Number.parseInt(p.offset ?? "0", 10);
  const base = view === "open" ? ROUTES.LEARNING_MISTAKES : `${ROUTES.LEARNING_MISTAKES}?view=${view}`;
  return (
    <>
      <nav aria-label="Mistake views" className="mb-4 flex gap-2">
        {VIEWS.map((v) => (
          <Link
            aria-current={v.view === view ? "page" : undefined}
            className={cn("rounded-pill border px-3 py-1 text-xs", v.view === view ? "border-primary bg-primary/10 text-primary" : "text-muted-foreground hover:text-foreground")}
            href={v.view === "open" ? ROUTES.LEARNING_MISTAKES : `${ROUTES.LEARNING_MISTAKES}?view=${v.view}`}
            key={v.view}
          >
            {v.label}
          </Link>
        ))}
      </nav>
      <WeakSpotList basePath={base} offset={Number.isFinite(parsed) && parsed > 0 ? parsed : 0} view={view} />
    </>
  );
}
