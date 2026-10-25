import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { requireAnyPermission } from "@/lib/server/permissions";
import { ACCESS } from "@/lib/auth/permission-codes";
import { getCurrentUser } from "@/lib/server/auth";
import { getFeatureConfig } from "@/lib/server/features";
import { FEATURES } from "@/lib/features";
import { CalendarHeader } from "@/app/(app)/calendar/calendar-header";
import { SessionsSection } from "@/components/sessions/sessions-section";

export const metadata: Metadata = { title: "My sessions" };

export default async function CalendarSessionsPage({ searchParams }: { searchParams: Promise<{ when?: string }> }) {
  await requireAnyPermission(ACCESS.CALENDAR);
  const { when } = await searchParams;
  const [currentUser, features] = await Promise.all([getCurrentUser(), getFeatureConfig()]);
  const showSessions =
    features.orgFeatures.includes(FEATURES.SESSION_BOOKING) &&
    features.entitlements.includes(FEATURES.SESSION_BOOKING);
  if (!showSessions) notFound();

  return (
    <main className="page-container">
      <CalendarHeader active="sessions" showSessions />
      <SessionsSection currentUserId={currentUser?.id ?? ""} when={when === "past" ? "past" : "upcoming"} />
    </main>
  );
}
