import { Eye, Keyboard } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import type { LabAttachment, SharingDecision } from "@/lib/labs/sharing"
import { decideAttachmentAction } from "@/lib/labs/sharing-actions"
import type { ActionResult } from "@/lib/server/api"

interface AttachmentRowProps {
  attachment: LabAttachment
  pending: boolean
  run: (action: () => Promise<ActionResult<unknown>>) => void
}

interface Choice {
  decision: SharingDecision
  label: string
  variant: "default" | "outline" | "destructive"
}

function describe({ status, can_write, mentor_name }: LabAttachment): { text: string; choices: Choice[] } {
  if (status === "requested") {
    return {
      text: `${mentor_name} asks to watch your terminal, including what is on it now.`,
      choices: [
        { decision: "accept", label: "Allow", variant: "default" },
        { decision: "decline", label: "Decline", variant: "outline" },
      ],
    }
  }
  return {
    text: `${mentor_name} ${can_write ? "can watch and type in" : "can watch"} your terminal.`,
    choices: [
      can_write
        ? { decision: "revoke", label: "Stop typing", variant: "outline" }
        : { decision: "grant", label: "Let them type", variant: "outline" },
      { decision: "end", label: "Stop watching", variant: "destructive" },
    ],
  }
}

export function AttachmentRow({ attachment, pending, run }: AttachmentRowProps) {
  const { text, choices } = describe(attachment)
  const Icon = attachment.can_write ? Keyboard : Eye
  return (
    <li className="flex flex-wrap items-center gap-2">
      <span className="flex min-w-0 items-center gap-2 font-medium">
        <Icon aria-hidden className="h-4 w-4 shrink-0 text-primary" />
        <span className="min-w-0 break-words">{text}</span>
      </span>
      <span className="flex gap-2">
        {choices.map(({ decision, label, variant }) => (
          <Button
            aria-label={`${label}: ${attachment.mentor_name}`}
            className="min-h-11"
            disabled={pending}
            key={decision}
            size="sm"
            variant={variant}
            onClick={() => run(() => decideAttachmentAction(attachment.id, decision))}
          >
            {label}
          </Button>
        ))}
      </span>
    </li>
  )
}
