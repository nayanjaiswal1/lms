import type { FieldErrors, FieldValues, Resolver } from "react-hook-form"

export function localizedErrors<T extends FieldValues>(errors: FieldErrors<T>, text: (english: string) => string): FieldErrors<T> {
  const entries = Object.entries(errors).map(([name, error]) => [
    name,
    error && typeof error.message === "string" ? { ...error, message: text(error.message) } : error,
  ])
  return Object.fromEntries(entries) as FieldErrors<T>
}

export function withLocalizedErrors<T extends FieldValues, C, O>(resolver: Resolver<T, C, O>, text: (english: string) => string): Resolver<T, C, O> {
  return async (values, context, options) => {
    const result = await resolver(values, context, options)
    return Object.keys(result.errors).length > 0 ? { values: {}, errors: localizedErrors(result.errors as FieldErrors<T>, text) } : result
  }
}


