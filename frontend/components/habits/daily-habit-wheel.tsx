"use client";

import { useEffect, useState } from "react";
import { CalendarDays, CalendarRange, Sun, X } from "lucide-react";
import { polarToCartesian, ringArcPath, wedgePath } from "@/components/habits/wedge-path";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { HabitColorValue } from "@/lib/constants";
import { dateAt, daysInMonth, firstOfMonth, weekDayRange, weekdayOfDay, weekStarts, elapsedDays } from "@/lib/habits/dates";
import type { Habit } from "@/lib/server/habits";
import { cn } from "@/lib/utils";
import { HABIT_FILL_CLASS, HABIT_SWATCH_CLASS, HabitColorPicker } from "@/components/habits/habit-color-picker";
import { HabitIcon } from "@/components/habits/habit-icon";
import { HABIT_TYPE_ICON, hasEntryForm } from "@/lib/habits/type-schemas";
import styles from "./daily-habit-wheel.module.css";

export const CADENCE_ORDER: Record<Habit["cadence"], number> = { monthly: 0, weekly: 1, daily: 2 };
export const CADENCE_ICON: Record<Habit["cadence"], typeof Sun> = { daily: Sun, weekly: CalendarDays, monthly: CalendarRange };

export interface WheelCell {
  period: string;
  startDay: number;
  endDay: number;
  label: string;
  interactive: boolean;
}

export function cellsForHabit(habit: Habit, month: string, days: number): WheelCell[] {
  if (habit.cadence === "weekly" && habit.weekdays.length > 0) {
    const scheduled = new Set(habit.weekdays);
    return Array.from({ length: days }, (_, i) => {
      const day = i + 1;
      return {
        period: dateAt(month, day),
        startDay: day,
        endDay: day,
        label: `day ${day}`,
        interactive: scheduled.has(weekdayOfDay(month, day)),
      };
    });
  }
  if (habit.cadence === "weekly") {
    return weekStarts(month).map((week, i) => {
      const [startDay, endDay] = weekDayRange(week, month, days);
      return { period: week, startDay, endDay, label: `week ${i + 1}`, interactive: true };
    });
  }
  if (habit.cadence === "monthly") {
    return [{ period: firstOfMonth(month), startDay: 1, endDay: days, label: "this month", interactive: true }];
  }
  return Array.from({ length: days }, (_, i) => {
    const day = i + 1;
    return { period: dateAt(month, day), startDay: day, endDay: day, label: `day ${day}`, interactive: true };
  });
}

const HOLE_RADIUS = 83;
const RING_THICKNESS = 40;
const LABEL_AREA_WIDTH = 300;
const RIM_MARGIN = 34;
const GAP_ANGLE = 80;
const GAP_CENTER = 300;
const SWEEP_START = GAP_CENTER + GAP_ANGLE / 2;
const SWEEP_ANGLE = 360 - GAP_ANGLE;
const LABEL_ANCHOR_ANGLE = SWEEP_START;
const LABEL_WIDTH = 200;
const MAX_STAGGER_MS = 400;
let hasPlayedIntro = false;

const GRID_LINE = "stroke-foreground/35";
const RING_LINE = "stroke-primary/70";
const SEAM_OVERLAP = 0.25;

interface DailyHabitWheelProps {
  habits: Habit[];
  month: string;
  today: string;
  counts: Map<string, number>;
  editable: boolean;
  onColorChange: (habitId: string, color: HabitColorValue) => void;
  onDelete: (habitId: string) => void;
  onToggle: (habitId: string, period: string, done: boolean) => void;
}

export function DailyHabitWheel({
  habits,
  month,
  today,
  counts,
  editable,
  onColorChange,
  onDelete,
  onToggle,
}: DailyHabitWheelProps) {
  const [skipIntro] = useState(hasPlayedIntro);
  useEffect(() => {
    hasPlayedIntro = true;
  }, []);
  const days = daysInMonth(month);
  const elapsed = elapsedDays(month, days, today);
  const dayAngle = SWEEP_ANGLE / days;
  const orderedHabits = [...habits].sort((a, b) => CADENCE_ORDER[a.cadence] - CADENCE_ORDER[b.cadence]);
  const ringCount = Math.max(orderedHabits.length, 1);
  const ringThickness = RING_THICKNESS;
  const gridOuterRadius = HOLE_RADIUS + ringCount * ringThickness;
  const sideMargin = orderedHabits.length > 0 ? LABEL_AREA_WIDTH : RIM_MARGIN;
  const CENTER_X = sideMargin + gridOuterRadius;
  const CENTER_Y = gridOuterRadius + RIM_MARGIN;
  const SIZE_W = CENTER_X + gridOuterRadius + sideMargin;
  const SIZE_H = CENTER_Y + gridOuterRadius + RIM_MARGIN;
  const spokes = orderedHabits.flatMap((habit, ringIndex) => {
    const innerR = HOLE_RADIUS + ringIndex * ringThickness;
    const cells = cellsForHabit(habit, month, days);
    const target = habit.cadence === "weekly" && habit.weekdays.length === 0 ? habit.target_count : 1;
    const cellDone = (cell: WheelCell) => (counts.get(`${habit.id}:${cell.period}`) ?? 0) >= target;
    const boundaryDays = [cells[0].startDay - 1, ...cells.map((cell) => cell.endDay)];
    return boundaryDays.flatMap((boundaryDay, i) => {
      const isInternalSeam = i > 0 && i < boundaryDays.length - 1;
      if (isInternalSeam && cellDone(cells[i - 1]) && cellDone(cells[i])) return [];
      const angle = SWEEP_START + boundaryDay * dayAngle;
      return [{
        key: `spoke-${habit.id}-${boundaryDay}`,
        inner: polarToCartesian(CENTER_X, CENTER_Y, innerR, angle),
        outer: polarToCartesian(CENTER_X, CENTER_Y, innerR + ringThickness, angle),
      }];
    });
  });
  const spokeStart = ringCount + 1;
  const leaderStart = spokeStart + spokes.length;
  const labelLineLength = Math.min(28, gridOuterRadius * 0.35);

  return (
    <section>
      <div className="overflow-x-auto">
        <svg className="mx-auto block" height={SIZE_H} viewBox={`0 0 ${SIZE_W} ${SIZE_H}`} width={SIZE_W}>
          <g transform={`rotate(2 ${CENTER_X} ${CENTER_Y})`}>
          {orderedHabits.map((habit, ringIndex) => {
            const innerR = HOLE_RADIUS + ringIndex * ringThickness;
            const outerR = innerR + ringThickness;
            const target = habit.cadence === "weekly" && habit.weekdays.length === 0 ? habit.target_count : 1;
            const showCount = target > 1;
            return cellsForHabit(habit, month, days).map((cell) => {
              const count = counts.get(`${habit.id}:${cell.period}`) ?? 0;
              const done = count >= target;
              const startAngle = SWEEP_START + (cell.startDay - 1) * dayAngle;
              const endAngle = SWEEP_START + cell.endDay * dayAngle;
              const midR = (innerR + outerR) / 2;
              const midAngle = (startAngle + endAngle) / 2;
              const countPos = showCount ? polarToCartesian(CENTER_X, CENTER_Y, midR, midAngle) : null;
              const future = cell.startDay > elapsed;
              const clickable = cell.interactive && !future;
              return (
                <g key={`${habit.id}-${cell.period}`}>
                  <path
                    aria-label={
                      !cell.interactive
                        ? `${habit.name}, ${cell.label}, not scheduled`
                        : showCount
                          ? `${habit.name}, ${cell.label}, ${count} of ${target}`
                          : `${habit.name}, ${cell.label}, ${done ? "done" : "not done"}`
                    }
                    className={cn(
                      !skipIntro && styles.fadeIn,
                      "stroke-transparent stroke-2 outline-none transition-colors duration-fast",
                      !cell.interactive
                        ? "fill-muted/20"
                        : cn(
                            clickable && (done ? "hover:brightness-110" : "hover:fill-accent"),
                            future && "opacity-50",
                            clickable && "cursor-pointer focus-visible:stroke-ring",
                            done ? HABIT_FILL_CLASS[habit.color] : "fill-card",
                          ),
                    )}
                    d={wedgePath(
                      CENTER_X,
                      CENTER_Y,
                      innerR,
                      outerR,
                      startAngle - SEAM_OVERLAP,
                      endAngle + SEAM_OVERLAP,
                      cell.startDay === 1 && cell.startDay === cell.endDay,
                    )}
                    role={clickable ? "button" : undefined}
                    // eslint-disable-next-line no-restricted-syntax -- staggering the draw-on-load reveal needs a per-element delay
                    style={{ animationDelay: "550ms" }}
                    tabIndex={clickable ? 0 : -1}
                    onClick={clickable ? () => onToggle(habit.id, cell.period, done) : undefined}
                    onKeyDown={
                      clickable
                        ? (e) => {
                            if (e.key === "Enter" || e.key === " ") {
                              e.preventDefault();
                              onToggle(habit.id, cell.period, done);
                            }
                          }
                        : undefined
                    }
                  />
                  {countPos && (
                    <text
                      className={cn(
                        "pointer-events-none select-none fill-foreground/70 text-xs",
                        !skipIntro && styles.fadeIn,
                      )}
                      dominantBaseline="middle"
                      // eslint-disable-next-line no-restricted-syntax -- matches the wedge's own staggered reveal delay
                      style={{ animationDelay: "550ms" }}
                      textAnchor="middle"
                      x={countPos.x}
                      y={countPos.y}
                    >
                      {count}/{target}
                    </text>
                  )}
                </g>
              );
            });
          })}

          <g fill="none">
            {Array.from({ length: ringCount + 1 }, (_, i) => {
              const delay = Math.min(i * 35, MAX_STAGGER_MS);
              return (
                <path
                  className={cn(RING_LINE, !skipIntro && styles.gridLine, "pointer-events-none")}
                  d={ringArcPath(CENTER_X, CENTER_Y, HOLE_RADIUS + i * ringThickness, SWEEP_START, SWEEP_START + SWEEP_ANGLE, dayAngle)}
                  key={`ring-${i}`}
                  pathLength={1}
                  strokeWidth={1}
                  // eslint-disable-next-line no-restricted-syntax -- staggered stroke-draw reveal needs a per-element delay
                  style={{ animationDelay: `${delay}ms` }}
                />
              );
            })}
          </g>

          <g>
            {spokes.map((spoke, i) => (
              <line
                className={cn(GRID_LINE, !skipIntro && styles.gridLine, "pointer-events-none")}
                key={spoke.key}
                pathLength={1}
                strokeWidth={1}
                // eslint-disable-next-line no-restricted-syntax -- staggered stroke-draw reveal needs a per-element delay
                style={{ animationDelay: `${Math.min((spokeStart + i) * 8, MAX_STAGGER_MS)}ms` }}
                x1={spoke.inner.x}
                x2={spoke.outer.x}
                y1={spoke.inner.y}
                y2={spoke.outer.y}
              />
            ))}
          </g>

          <g>
            {orderedHabits.map((habit, ringIndex) => {
              const boundaryR = HOLE_RADIUS + ringIndex * ringThickness;
              const anchor = polarToCartesian(CENTER_X, CENTER_Y, boundaryR, LABEL_ANCHOR_ANGLE);
              const lineEndX = anchor.x - labelLineLength;
              const labelStartX = lineEndX - LABEL_WIDTH;
              const delay = Math.min((leaderStart + ringIndex) * 35, MAX_STAGGER_MS);
              const wheelFallbackIcon = hasEntryForm(habit) ? HABIT_TYPE_ICON[habit.type] : CADENCE_ICON[habit.cadence];
              return (
                <g key={habit.id}>
                  <line
                    className={cn(GRID_LINE, !skipIntro && styles.gridLine, "pointer-events-none")}
                    pathLength={1}
                    strokeWidth={1}
                    // eslint-disable-next-line no-restricted-syntax -- staggered stroke-draw reveal needs a per-element delay
                    style={{ animationDelay: `${delay}ms` }}
                    x1={anchor.x}
                    x2={labelStartX}
                    y1={anchor.y}
                    y2={anchor.y}
                  />
                  <foreignObject
                    className={cn(!skipIntro && styles.fadeIn)}
                    height={40}
                    // eslint-disable-next-line no-restricted-syntax -- staggered reveal needs a per-element delay, position is computed from wheel geometry, and overflow:visible lets the delete button's touch-target padding extend past this box on hover instead of being clipped
                    style={{ animationDelay: "650ms", overflow: "visible" }}
                    width={LABEL_WIDTH}
                    x={labelStartX}
                    y={anchor.y - 40}
                  >
                    <div className="group relative flex h-full items-end justify-end gap-1">
                      <span className="translate-y-4 self-end">
                        {editable ? (
                          <HabitColorPicker
                            color={habit.color}
                            habitName={habit.name}
                            onChange={(color) => onColorChange(habit.id, color)}
                          />
                        ) : (
                          <span aria-hidden className={cn("size-3 rounded-full", HABIT_SWATCH_CLASS[habit.color])} />
                        )}
                      </span>
                      <HabitIcon className="mb-0.5 size-3 shrink-0 self-end text-muted-foreground" fallback={wheelFallbackIcon} icon={habit.icon} />
                      <span className="max-w-36 truncate pb-0.5 pr-5 text-xs leading-none">{habit.name}</span>
                      {editable && (
                        <Button
                          aria-label={`Delete ${habit.name}`}
                          className="touch-target absolute -bottom-4 right-0 opacity-0 transition-opacity duration-fast hover:bg-transparent group-hover:opacity-100 focus-visible:opacity-100"
                          size="icon"
                          variant="ghost"
                          onClick={() => onDelete(habit.id)}
                        >
                          <X aria-hidden className="size-3.5" />
                        </Button>
                      )}
                    </div>
                  </foreignObject>
                </g>
              );
            })}
          </g>

          <g className={cn(!skipIntro && styles.fadeIn)} style={{ animationDelay: "650ms" } as React.CSSProperties}>
            {Array.from({ length: days }, (_, i) => {
              const day = i + 1;
              const angle = SWEEP_START + i * dayAngle + dayAngle / 2;
              const { x, y } = polarToCartesian(CENTER_X, CENTER_Y, gridOuterRadius + 16, angle);
              return (
                <text className="fill-foreground/70 text-xs" dominantBaseline="middle" key={`label-${day}`} textAnchor="middle" x={x} y={y}>
                  {day}
                </text>
              );
            })}
          </g>

          {orderedHabits.length === 0 && (
            <text className="fill-muted-foreground text-xs" textAnchor="middle" x={CENTER_X + 20} y={CENTER_Y}>
              <tspan dy="-0.3em" x={CENTER_X + 20}>{"Add a habit "}</tspan>
              <tspan dy="1.2em" x={CENTER_X + 20}>to start</tspan>
            </text>
          )}
          </g>
        </svg>
      </div>
    </section>
  );
}
