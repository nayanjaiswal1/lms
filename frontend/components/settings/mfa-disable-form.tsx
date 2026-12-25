"use client";

import { useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { withLocalizedErrors } from "@/lib/i18n/resolver";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import { disableMfaAction } from "@/app/(app)/settings/security/actions";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { mfaCodeSchema, type MfaCodeInput } from "@/lib/validation/auth";
import { useI18n } from "@/lib/i18n/context";

interface MfaDisableFormProps {
  onDisabled: () => void;
}

export function MfaDisableForm({ onDisabled }: MfaDisableFormProps) {
  const { t, text } = useI18n();
  const [pending, startTransition] = useTransition();
  const form = useForm<MfaCodeInput>({
    resolver: withLocalizedErrors(zodResolver(mfaCodeSchema), text),
    defaultValues: { code: "" },
  });

  const onSubmit = form.handleSubmit(({ code }) => {
    startTransition(async () => {
      const res = await disableMfaAction(code);
      if (res.error) {
        toast.error(text(res.error));
        return;
      }
      toast.success(t("Two-factor authentication turned off."));
      onDisabled();
    });
  });

  return (
    <Form {...form}>
      <form noValidate className="form-stack" onSubmit={onSubmit}>
        <FormInputField
          autoComplete="one-time-code"
          control={form.control}
          description={t("Enter a code from your authenticator app, or a recovery code, to turn it off.")}
          disabled={pending}
          label={t("Authentication code")}
          name="code"
        />
        <Button className="touch-target self-start" disabled={pending} type="submit" variant="destructive">
          {pending && <Loader2 aria-hidden className="animate-spin" />}
          {t("Turn off two-factor authentication")}
        </Button>
      </form>
    </Form>
  );
}
