import { Check } from "lucide-react";

// Proctored test setup and the auto-graded result. Mirrors ProctoringConfig in
// backend/internal/assessment/models.go. Sits on the always-dark ink panel, so it uses terminal tokens.
const RULES = [
  "Fullscreen required",
  "Copy and paste blocked",
  "Camera check before start",
  "Auto-submit after 3 tab switches",
] as const;

const RESULT_ROWS = [
  { label: "Multiple choice", value: "18 / 20" },
  { label: "Coding", value: "5 / 6 tests pass" },
] as const;

export function OrgAssessmentMock() {
  return (
    <div
      aria-hidden
      className="mx-auto grid w-full max-w-2xl gap-px overflow-hidden rounded-xl border border-terminal-border bg-terminal-border text-left shadow-lg sm:grid-cols-2"
    >
      <div className="bg-terminal p-6 text-terminal-foreground">
        <p className="font-mono text-xs uppercase tracking-widest text-terminal-muted-foreground">Proctoring</p>
        <ul className="mt-4 flex flex-col gap-3">
          {RULES.map((rule) => (
            <li className="flex items-start gap-2.5 text-sm" key={rule}>
              <Check className="mt-0.5 h-4 w-4 shrink-0 text-fanout-olive" />
              {rule}
            </li>
          ))}
        </ul>
      </div>
      <div className="bg-terminal p-6 text-terminal-foreground">
        <p className="font-mono text-xs uppercase tracking-widest text-terminal-muted-foreground">Graded on submit</p>
        <dl className="mt-4 flex flex-col gap-3 text-sm">
          {RESULT_ROWS.map(({ label, value }) => (
            <div className="flex items-center justify-between gap-3 border-b border-terminal-border pb-3" key={label}>
              <dt className="text-terminal-muted-foreground">{label}</dt>
              <dd className="font-medium">{value}</dd>
            </div>
          ))}
        </dl>
        <p className="mt-4 text-sm text-terminal-muted-foreground">Attempt log: 1 tab switch, 0 fullscreen exits.</p>
      </div>
    </div>
  );
}
