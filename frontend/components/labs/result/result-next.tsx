import Link from "next/link"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import ROUTES from "@/lib/routes"
import type { ResultOrigin } from "@/lib/labs/result-origin"

interface ResultNextProps {
  labId: string
  origin: ResultOrigin
}

/** Where to go from here: back to where the lab was opened from, or another attempt. */
export function ResultNext({ labId, origin }: ResultNextProps) {
  return (
    <section aria-labelledby="result-next" className="flex flex-col gap-3">
      <h2 className="subsection-title" id="result-next">
        Next
      </h2>
      <div className="flex flex-col gap-2 sm:flex-row">
        <Button asChild className="min-h-11">
          <Link href={ROUTES.lab(labId)}>Try again</Link>
        </Button>
        <Button asChild className="min-h-11" variant="outline">
          <Link href={origin.href}>Back to {origin.label}</Link>
        </Button>
      </div>
    </section>
  )
}
