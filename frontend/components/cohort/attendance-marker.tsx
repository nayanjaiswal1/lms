"use client";

import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { markAttendanceAction } from "@/lib/cohort/actions";
import { ATTENDANCE_LABELS } from "@/lib/cohort/labels";
import type { AttendanceRow, AttendanceStatus } from "@/lib/cohort/types";
import { formatTime } from "@/lib/sessions/format";

interface AttendanceMarkerProps {
  groupId: string;
  sessionId: string;
  rows: AttendanceRow[];
}

type Values = Record<string, AttendanceStatus | "">;

export function AttendanceMarker({ groupId, sessionId, rows }: AttendanceMarkerProps) {
  const { register, handleSubmit, reset, formState } = useForm<Values>({ defaultValues: Object.fromEntries(rows.map((r) => [r.user_id, r.override ?? ""])) });

  const onSubmit = handleSubmit(async (values) => {
    const marks = rows.filter((r) => (r.override ?? "") !== values[r.user_id]).map((r) => ({ user_id: r.user_id, status: values[r.user_id] || null }));
    const result = await markAttendanceAction(groupId, sessionId, marks);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    reset(values);
    toast.success("Attendance saved.");
  });

  if (rows.length === 0) return <p className="text-sm text-muted-foreground">This group has no students.</p>;
  return (
    <form className="flex flex-col gap-3" onSubmit={onSubmit}>
      <ul className="divide-y divide-border rounded-lg border border-border">
        {rows.map((r) => (
          <li className="flex flex-wrap items-center justify-between gap-3 p-3" key={r.user_id}>
            <div>
              <p className="text-sm font-medium">{r.name}</p>
              {r.joined_at && (
                <p className="text-xs text-muted-foreground">
                  Joined {formatTime(r.joined_at)}{r.left_at ? `, left ${formatTime(r.left_at)}` : ""}
                </p>
              )}
            </div>
            <select aria-label={`Attendance of ${r.name}`} className="h-9 rounded-md border border-input bg-background px-3 text-sm" {...register(r.user_id)}>
              <option value="">{r.status && !r.override ? `Automatic (${ATTENDANCE_LABELS[r.status].toLowerCase()})` : "Automatic"}</option>
              {Object.entries(ATTENDANCE_LABELS).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
            </select>
          </li>
        ))}
      </ul>
      <Button className="w-fit" disabled={!formState.isDirty || formState.isSubmitting} size="sm" type="submit">Save attendance</Button>
    </form>
  );
}
