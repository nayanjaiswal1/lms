"use client";

import { useState, useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { withLocalizedErrors } from "@/lib/i18n/resolver";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import { regenerateRecoveryCodesAction } from "@/app/(app)/settings/security/actions";
import { MfaRecoveryCodes } from "@nayanjaiswal1/kit/ui/mfa-recovery-codes";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { mfaCodeSchema, type MfaCodeInput } from "@/lib/validation/auth";
import { useI18n } from "@/lib/i18n/context";

interface MfaRecoveryRegenerateProps {
  onDone: () => void;
}

export function MfaRecoveryRegenerate({ onDone }: MfaRecoveryRegenerateProps) {
  const { t, text } = useI18n();
  const [pending, startTransition] = useTransition();
  const [codes, setCodes] = useState<string[] | null>(null);
  const form = useForm<MfaCodeInput>({
    resolver: withLocalizedErrors(zodResolver(mfaCodeSchema), text),
    defaultValues: { code: "" },
  });

  const onSubmit = form.handleSubmit(({ code }) => {
    startTransition(async () => {
      const res = await regenerateRecoveryCodesAction(code);
      if (res.ok && res.data) {
        form.reset();
        setCodes(res.data.recoveryCodes);
      } else {
        toast.error(text(res.error ?? "Couldn't generate new recovery codes."));
      }
    });
  });

  if (codes) {
    return (
      <MfaRecoveryCodes
        codes={codes}
        continueLabel={t("Done")}
        onContinue={() => {
          setCodes(null);
          onDone();
        }}
      />
    );
  }

  return (
    <Form {...form}>
      <form noValidate className="form-stack" onSubmit={onSubmit}>
        <FormInputField
          autoComplete="one-time-code"
          control={form.control}
          description={t("Enter a code from your authenticator app to replace your recovery codes. The old ones stop working.")}
          disabled={pending}
          inputMode="numeric"
          label={t("Authenticator code")}
          name="code"
        />
        <Button className="touch-target self-start" disabled={pending} type="submit" variant="outline">
          {pending && <Loader2 aria-hidden className="animate-spin" />}
          {t("Generate new recovery codes")}
        </Button>
      </form>
    </Form>
  );
}
