"use client";

import { useActionState } from "react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import type { MessageKey } from "@/lib/i18n/messages/en";
import { saveNomineeAction, type Nominee, type NomineeState } from "@/app/(app)/settings/privacy/actions";
import { useI18n } from "@/lib/i18n/context";

const INITIAL_STATE: NomineeState = {};

const FIELDS: { name: keyof Nominee; label: MessageKey; input?: { pattern: string; title: MessageKey } }[] = [
  { name: "name", label: "Full name" },
  { name: "relationship", label: "Relationship" },
  {
    name: "contact",
    label: "Email or phone",
    input: {
      pattern: "[^@\\s]+@[^@\\s]+\\.[^@\\s]+|\\+?[0-9][0-9 \\(\\)\\-]{6,19}",
      title: "Enter an email address or a phone number",
    },
  },
];

interface NomineeCardProps {
  nominee: Nominee | null;
}

export function NomineeCard({ nominee }: NomineeCardProps) {
  const { t, text } = useI18n();
  const [state, formAction, pending] = useActionState(saveNomineeAction, INITIAL_STATE);
  const values = state.values ?? nominee;

  return (
    <section aria-labelledby="nominee-heading" className="card-base space-y-4">
      <div>
        <h2 className="section-title" id="nominee-heading">
          {t("Nominee")}
        </h2>
        <p className="text-sm text-muted-foreground">
          {t("Name someone who can exercise your data rights if you die or become incapacitated. Leave all fields blank to remove your nominee.")}
        </p>
      </div>
      <form action={formAction} className="space-y-4" onReset={(e) => e.preventDefault()}>
        <div className="grid gap-4 md:grid-cols-3">
          {FIELDS.map((f) => {
            const error = state.fieldErrors?.[f.name];
            const errorId = `nominee-${f.name}-error`;
            return (
              <div className="space-y-2" key={f.name}>
                <Label htmlFor={`nominee-${f.name}`}>{t(f.label)}</Label>
                <Input
                  aria-describedby={error ? errorId : undefined}
                  aria-invalid={error ? true : undefined}
                  defaultValue={values?.[f.name] ?? ""}
                  disabled={pending}
                  id={`nominee-${f.name}`}
                  maxLength={200}
                  name={f.name}
                  {...(f.input && { pattern: f.input.pattern, title: t(f.input.title) })}
                />
                {error ? (
                  <p className="text-sm text-destructive" id={errorId}>
                    {text(error)}
                  </p>
                ) : null}
              </div>
            );
          })}
        </div>
        {state.error ? (
          <p className="text-sm text-destructive" role="alert">
            {text(state.error)}
          </p>
        ) : null}
        {state.saved ? (
          <output className="text-sm text-muted-foreground">{t("Nominee saved.")}</output>
        ) : null}
        <Button disabled={pending} size="sm" type="submit">
          {t("Save nominee")}
        </Button>
      </form>
    </section>
  );
}
