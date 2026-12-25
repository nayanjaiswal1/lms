import type { NextRequest } from "next/server";
import { proxyCsv } from "@/lib/server/csv-proxy";

export const dynamic = "force-dynamic";

export async function GET(req: NextRequest) {
  const p = req.nextUrl.searchParams;
  const month = p.get("month");
  const target = month
    ? `/api/me/monthly-recap/export.csv?month=${encodeURIComponent(month)}`
    : `/api/me/weekly-recap/export.csv?week=${encodeURIComponent(p.get("week") ?? "")}`;
  return proxyCsv(target, "learning-report.csv", "Could not export your report.");
}
