"use client"

import { useActionState } from "react"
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

  return (
    <form action={dispatch} className={className}>
      {children}
      {state.error && (
        <p className="text-sm text-destructive" role="alert">
          {state.error}
        </p>
      )}
    </form>
  )
}
