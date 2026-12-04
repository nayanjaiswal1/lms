"use client";

import { useEffect, useReducer } from "react";
import { parseAsString, useQueryState } from "nuqs";
import { toast } from "sonner";
import {
  getDayPlanAction,
  getPlanInboxAction,
  reorderBacklogAction,
  scheduleTaskAction,
} from "@/lib/server/tasks";
import type { TodayResponse } from "@/lib/server/paths";
import type { DayPlan, PlanTask, SchedulePatch } from "@/lib/server/tasks";
import { CaptureSheet } from "@/components/tasks/capture-sheet";
import { PlanPathsLane } from "@/components/tasks/plan-paths-lane";
import { PlanBacklog } from "@/components/tasks/plan-backlog";
import { PlanTimeline } from "@/components/tasks/plan-timeline";
import { tasksApi } from "@/lib/tasks/client";
import { addDays, dateAtMinutes, isoDateParam, startOfDay } from "@/lib/tasks/day-math";

interface ResizePreview {
  taskId: string;
  deltaMinutes: number;
}

function tzOffsetMin(date: string): number {
  return -new Date(`${date}T00:00:00`).getTimezoneOffset();
}

interface PlanState {
  plan: DayPlan;
  inbox: PlanTask[];
  resizePreview: ResizePreview | null;
}

type PlanAction =
  | { type: "setPlan"; plan: DayPlan }
  | { type: "setInbox"; inbox: PlanTask[] }
  | { type: "applySchedule"; task: PlanTask; viewDate: string }
  | { type: "reorderUnscheduled"; tasks: PlanTask[]; removeInboxId?: string }
  | { type: "startResize"; taskId: string }
  | { type: "updateResize"; deltaMinutes: number }
  | { type: "clearResize" };

function planReducer(state: PlanState, action: PlanAction): PlanState {
  switch (action.type) {
    case "setPlan":
      return { ...state, plan: action.plan };
    case "setInbox":
      return { ...state, inbox: action.inbox };
    case "applySchedule": {
      const { task } = action;
      const scheduled = state.plan.scheduled.filter((t) => t.id !== task.id);
      const unscheduled = state.plan.unscheduled.filter((t) => t.id !== task.id);
      const inbox = state.inbox.filter((t) => t.id !== task.id);
      if (
        task.scheduled_start &&
        isoDateParam(new Date(task.scheduled_start)) === action.viewDate
      ) {
        scheduled.push(task);
        scheduled.sort((a, b) => (a.scheduled_start ?? "").localeCompare(b.scheduled_start ?? ""));
      } else if (!task.scheduled_start) {
        unscheduled.push(task);
      }
      return { ...state, plan: { ...state.plan, scheduled, unscheduled }, inbox };
    }
    case "reorderUnscheduled": {
      const inbox = action.removeInboxId
        ? state.inbox.filter((t) => t.id !== action.removeInboxId)
        : state.inbox;
      return { ...state, plan: { ...state.plan, unscheduled: action.tasks }, inbox };
    }
    case "startResize":
      return { ...state, resizePreview: { taskId: action.taskId, deltaMinutes: 0 } };
    case "updateResize":
      return state.resizePreview
        ? { ...state, resizePreview: { ...state.resizePreview, deltaMinutes: action.deltaMinutes } }
        : state;
    case "clearResize":
      return { ...state, resizePreview: null };
    default:
      return state;
  }
}

interface PlanDayAppProps {
  initialDate: string;
  initialDateExplicit: boolean;
  initialPlan: DayPlan;
  initialInbox: PlanTask[];
  initialError?: string;
  pathsToday: TodayResponse | null;
}

export function PlanDayApp({
  initialDate,
  initialDateExplicit,
  initialPlan,
  initialInbox,
  initialError,
  pathsToday,
}: PlanDayAppProps) {
  const [date, setDate] = useQueryState("date", parseAsString.withDefault(initialDate));

  useEffect(() => {
    if (!initialDateExplicit) {
      const localToday = isoDateParam(new Date());
      if (localToday !== initialDate) void setDate(localToday);
    }
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  const [state, dispatch] = useReducer(planReducer, {
    plan: initialPlan,
    inbox: initialInbox,
    resizePreview: null,
  });

  useEffect(() => {
    if (initialError) toast.error(initialError);
  }, [initialError]);

  useEffect(() => {
    const tz = tzOffsetMin(date);
    if (date === initialDate && tz === 0) return;
    let cancelled = false;
    void (async () => {
      const result = await getDayPlanAction(date, tz);
      if (cancelled) return;
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Could not load the day plan.");
        return;
      }
      dispatch({ type: "setPlan", plan: result.data });
    })();
    return () => {
      cancelled = true;
    };
  }, [date, initialDate]);

  function navigate(direction: 1 | -1) {
    void setDate(isoDateParam(addDays(new Date(`${date}T00:00:00`), direction)));
  }

  async function refreshInbox() {
    const result = await getPlanInboxAction();
    if (result.ok) dispatch({ type: "setInbox", inbox: result.data ?? [] });
  }

  async function reorderUnscheduled(nextOrder: PlanTask[]) {
    const ids = [...nextOrder.map((t) => t.id), ...state.plan.scheduled.map((t) => t.id)];
    const result = await reorderBacklogAction(ids);
    if (!result.ok) {
      toast.error(result.error ?? "Could not reorder the backlog.");
      return;
    }
    dispatch({ type: "reorderUnscheduled", tasks: nextOrder });
  }

  async function planInboxTask(task: PlanTask) {
    const allPlannedIds = [...state.plan.unscheduled, ...state.plan.scheduled].map((t) => t.id);
    const result = await reorderBacklogAction([...allPlannedIds, task.id]);
    if (!result.ok) {
      toast.error(result.error ?? "Could not add that to the plan.");
      return;
    }
    dispatch({
      type: "reorderUnscheduled",
      tasks: [...state.plan.unscheduled, { ...task, status: "planned" }],
      removeInboxId: task.id,
    });
  }

  async function scheduleTask(taskId: string, patch: SchedulePatch) {
    const result = await scheduleTaskAction(taskId, patch);
    if (!result.ok || !result.data) {
      toast.error(result.error ?? "Could not update the schedule.");
      return;
    }
    dispatch({ type: "applySchedule", task: result.data, viewDate: date });
  }

  async function createTaskAt(title: string, minutes: number) {
    try {
      const task = await tasksApi.captureTask(title);
      await scheduleTask(task.id, {
        scheduled_start: dateAtMinutes(
          startOfDay(new Date(`${date}T00:00:00`)),
          minutes,
        ).toISOString(),
        status: "planned",
      });
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not create the task.");
    }
  }

  return (
    <div className="stack-lg items-start">
      <div className="flex w-full flex-col gap-4 sm:w-72 sm:shrink-0">
        <PlanBacklog
          inbox={state.inbox}
          tasks={state.plan.unscheduled}
          onPlanInboxTask={(task) => void planInboxTask(task)}
          onReorder={(next) => void reorderUnscheduled(next)}
          onUnschedule={(taskId) => void scheduleTask(taskId, { scheduled_start: null })}
        />
        <CaptureSheet onCaptured={() => void refreshInbox()} />
        <PlanPathsLane today={pathsToday} />
      </div>
      <PlanTimeline
        date={date}
        resizePreview={state.resizePreview}
        tasks={state.plan.scheduled}
        onCreateAt={(title, minutes) => void createTaskAt(title, minutes)}
        onNavigate={navigate}
        onResizeEnd={() => dispatch({ type: "clearResize" })}
        onResizeMove={(deltaMinutes) => dispatch({ type: "updateResize", deltaMinutes })}
        onResizeStart={(taskId) => dispatch({ type: "startResize", taskId })}
        onSchedule={(taskId, patch) => void scheduleTask(taskId, patch)}
      />
    </div>
  );
}
