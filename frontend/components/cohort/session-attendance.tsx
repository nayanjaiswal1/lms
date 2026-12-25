"use client";

import { ActionButton } from "@/components/cohort/action-button";
import { AttendanceMarker } from "@/components/cohort/attendance-marker";
import { checkInAction } from "@/lib/cohort/actions";
import { ATTENDANCE_LABELS } from "@/lib/cohort/labels";
import type { AttendanceRow } from "@/lib/cohort/types";

interface SessionAttendanceProps {
  groupId: string;
  sessionId: string;
  canMark: boolean;
  running: boolean;
  rows: AttendanceRow[];
}

export function SessionAttendance({ groupId, sessionId, canMark, running, rows }: SessionAttendanceProps) {
  if (canMark) {
    return (
      <section className="flex flex-col gap-3">
        <h2 className="section-title">Attendance</h2>
        <AttendanceMarker groupId={groupId} rows={rows} sessionId={sessionId} />
      </section>
    );
  }
  const mine = rows[0];
  if (!mine || (!running && !mine.status)) return null;
  const inside = Boolean(mine.joined_at) && !mine.left_at;
  return (
    <section className="card-raised flex flex-wrap items-center justify-between gap-3">
      <p className="text-sm">{mine.status ? `Your attendance: ${ATTENDANCE_LABELS[mine.status]}` : "Check in when you join the session."}</p>
      {running && (
        <ActionButton run={() => checkInAction(groupId, sessionId, inside)} size="sm" variant={inside ? "outline" : "default"}>
          {inside ? "I'm leaving" : "Check in"}
        </ActionButton>
      )}
    </section>
  );
}
