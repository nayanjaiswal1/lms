"use client"

import { RotateCcw } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Tooltip, TooltipContent, TooltipTrigger } from "@nayanjaiswal1/kit/ui/tooltip"
import {
  AlertDialog,
  AlertDialogTrigger,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogCancel,
  AlertDialogAction,
} from "@nayanjaiswal1/kit/ui/alert-dialog"
import { cn } from "@/lib/utils"

interface LabResetButtonProps {
  resetsLeft: number
  busy: boolean
  isResetting: boolean
  className?: string
  onReset: () => void
}

export function LabResetButton({ resetsLeft, busy, isResetting, className, onReset }: LabResetButtonProps) {
  if (resetsLeft <= 0) return null
  const plural = resetsLeft !== 1 ? "s" : ""
  const label = `Reset lab (${resetsLeft} reset${plural} left)`

  return (
    <AlertDialog>
      <Tooltip>
        <TooltipTrigger asChild>
          <AlertDialogTrigger asChild>
            <Button
              aria-label={label}
              className={cn("text-muted-foreground hover:text-foreground", className)}
              disabled={busy}
              size="icon"
              variant="ghost"
            >
              <RotateCcw aria-hidden />
            </Button>
          </AlertDialogTrigger>
        </TooltipTrigger>
        <TooltipContent>{label}</TooltipContent>
      </Tooltip>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Reset this lab?</AlertDialogTitle>
          <AlertDialogDescription>
            All task completions and your score will be cleared. Your code in the editor will also
            reset. This uses one of your {resetsLeft} remaining reset{plural} — this action cannot be
            undone.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            onClick={onReset}
          >
            {isResetting ? "Resetting…" : "Reset Lab"}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
