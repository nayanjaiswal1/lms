"use client"

import { useState, useSyncExternalStore } from "react"
import { Pause, Play } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Segmented } from "@nayanjaiswal1/kit/ui/segmented"
import { Slider } from "@nayanjaiswal1/kit/ui/slider"
import { TerminalPicker } from "@/components/labs/sharing/terminal-picker"
import { TerminalScreen } from "@/components/labs/sharing/terminal-screen"
import { createReplay, formatClock } from "@/lib/labs/replay"
import type { RecordingEvent } from "@/lib/labs/sharing"

interface ReplayPlayerProps {
  events: RecordingEvent[]
}

const SPEEDS = ["1", "2", "4"].map((value) => ({ value, label: `${value}x` }))

export function ReplayPlayer({ events }: ReplayPlayerProps) {
  const [replay] = useState(() => createReplay(events))
  const { playing, position, speed, terminal } = useSyncExternalStore(replay.subscribe, replay.getSnapshot, replay.getSnapshot)

  return (
    <div className="flex flex-col gap-3">
      <TerminalPicker selected={terminal} terminals={replay.terminals} onSelect={replay.setTerminal} />
      <TerminalScreen label="Recorded terminal" source={replay} />
      <div className="flex flex-wrap items-center gap-3">
        <Button aria-label={playing ? "Pause" : "Play"} className="min-h-11 min-w-11" size="icon" onClick={replay.toggle}>
          {playing ? <Pause aria-hidden /> : <Play aria-hidden />}
        </Button>
        <Slider
          className="min-h-11 min-w-40 flex-1"
          max={replay.duration}
          step={100}
          thumbLabel="Position"
          value={[position]}
          onValueChange={([ms]) => replay.seek(ms ?? 0)}
        />
        <span className="text-sm tabular-nums text-muted-foreground">
          {formatClock(position)} / {formatClock(replay.duration)}
        </span>
        <Segmented
          showLabels
          ariaLabel="Speed"
          itemWidth="3rem"
          options={SPEEDS}
          value={String(speed)}
          onChange={(value) => replay.setSpeed(Number(value))}
        />
      </div>
    </div>
  )
}
