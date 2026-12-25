import { proxyCsv } from "@/lib/server/csv-proxy";

export const dynamic = "force-dynamic";

export async function GET() {
  return proxyCsv("/api/analytics/courses/export.csv", "course-analytics.csv", "Could not export course analytics.");
}
