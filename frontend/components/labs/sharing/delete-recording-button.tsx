"use client"

import { useState, useTransition } from "react"
import { useRouter } from "next/navigation"
import { Trash2 } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog"
import { deleteRecordingAction } from "@/lib/labs/sharing-actions"
import ROUTES from "@/lib/routes"

interface DeleteRecordingButtonProps {
  id: string
  labTitle: string
}

export function DeleteRecordingButton({ id, labTitle }: DeleteRecordingButtonProps) {
  const router = useRouter()
  const [confirming, setConfirming] = useState(false)
  const [pending, startTransition] = useTransition()

  function remove() {
    startTransition(async () => {
      const result = await deleteRecordingAction(id)
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't delete the recording.")
        return
      }
      toast.success("Recording deleted.")
      router.push(ROUTES.LAB_RECORDINGS)
    })
  }

  return (
    <>
      <Button
        aria-label={`Delete the recording of ${labTitle}`}
        className="min-h-11 min-w-11"
        disabled={pending}
        size="icon"
        variant="ghost"
        onClick={() => setConfirming(true)}
      >
        <Trash2 aria-hidden className="text-destructive" />
      </Button>
      <ConfirmDialog
        destructive
        confirmLabel="Delete"
        description="No one will be able to replay it, and it cannot be brought back."
        open={confirming}
        pending={pending}
        title="Delete this recording?"
        onConfirm={remove}
        onOpenChange={setConfirming}
      />
    </>
  )
}
