"use client"

import { useActionState, useState } from "react"
import { toast } from "sonner"

export interface SaveResult {
  error?: string
  success?: boolean
}

interface Props {
  action: (formData: FormData) => Promise<SaveResult>
  successMessage: string
  className?: string
  children: React.ReactNode
}

export function SaveActionForm({ action, successMessage, className, children }: Props) {
  const [state, dispatch] = useActionState(async (_prev: SaveResult, formData: FormData) => {
    const result = await action(formData)
    if (result.error) toast.error(result.error)
    else toast.success(successMessage)
    return result
  }, {})
  const [dismissed, setDismissed] = useState<SaveResult | null>(null)
  const error = dismissed === state ? undefined : state.error

  return (
    <form action={dispatch} className={className} onInput={() => setDismissed(state)}>
      {children}
      {error && (
        <p className="text-sm text-destructive" role="alert">
          {error}
        </p>
      )}
    </form>
  )
}
