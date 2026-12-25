import Link from "next/link"
import { Circle } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Popover, PopoverContent, PopoverTrigger } from "@nayanjaiswal1/kit/ui/popover"
import { Switch } from "@nayanjaiswal1/kit/ui/switch"
import type { RecordingControl } from "@/lib/labs/sharing"
import { setRecordingAction } from "@/lib/labs/sharing-actions"
import ROUTES from "@/lib/routes"
import type { ActionResult } from "@/lib/server/api"

interface RecordingControlsProps {
  sessionId: string
  recording: RecordingControl
  pending: boolean
  run: (action: () => Promise<ActionResult<unknown>>) => void
}

function recordingLabel({ on, full }: RecordingControl): string {
  if (on) return "Recording"
  return full ? "Recording full" : "Recording off"
}

export function RecordingControls({ sessionId, recording, pending, run }: RecordingControlsProps) {
  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button className="min-h-11" size="sm" variant="ghost">
          <Circle aria-hidden className={recording.on ? "fill-destructive text-destructive" : "text-muted-foreground"} />
          {recordingLabel(recording)}
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="flex flex-col gap-3 text-sm">
        <div className="flex-between min-h-11 gap-3">
          <label className="font-medium" htmlFor="lab-recording">
            Record this session
          </label>
          <Switch
            checked={recording.on}
            disabled={pending || recording.full}
            id="lab-recording"
            onCheckedChange={(on) => run(() => setRecordingAction(sessionId, on))}
          />
        </div>
        <p>You can replay it, and so can mentors and instructors who are allowed to ask to watch your labs.</p>
        <p className="text-muted-foreground">
          It keeps everything the terminal prints, not the keys you press. It is deleted after 30 days, or sooner if you
          delete it.
        </p>
        {recording.full && <p>This session reached the 5 MB limit, so recording stopped.</p>}
        <Link className="underline" href={ROUTES.LAB_RECORDINGS} target="_blank">
          Your recordings
        </Link>
      </PopoverContent>
    </Popover>
  )
}
