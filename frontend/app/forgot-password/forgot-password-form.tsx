"use client";

import { PLACEHOLDER_DOMAIN } from "@/lib/constants";
import { useActionState, startTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { withLocalizedErrors } from "@/lib/i18n/resolver";
import { Loader2, MailCheck } from "lucide-react";

import { forgotPasswordAction, type ForgotPasswordState } from "@/app/forgot-password/actions";
import { AuthFormError } from "@/components/auth/auth-form-error";
import { TurnstileWidget, takeCaptchaToken } from "@/components/auth/turnstile-widget";
import { CAPTCHA_FORM_FIELD } from "@nayanjaiswal1/kit/lib/captcha";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { forgotPasswordSchema, type ForgotPasswordInput, AUTH_COPY } from "@/lib/validation/auth";
import { useI18n } from "@/lib/i18n/context";

const INITIAL_STATE: ForgotPasswordState = {};

export function ForgotPasswordForm({ captchaSiteKey }: { captchaSiteKey: string }) {
  const { t, text } = useI18n();
  const [state, formAction, isPending] = useActionState(forgotPasswordAction, INITIAL_STATE);

  const form = useForm<ForgotPasswordInput>({
    resolver: withLocalizedErrors(zodResolver(forgotPasswordSchema), text),
    defaultValues: { email: "" },
    mode: "onTouched",
  });

  const onSubmit = form.handleSubmit((values, event) => {
    const data = new FormData();
    data.set("email", values.email);
    data.set(CAPTCHA_FORM_FIELD, takeCaptchaToken(event?.target));
    startTransition(() => formAction(data));
  });

  if (state.sent) {
    return (
      <output
        className="flex items-start gap-3 rounded-lg border border-border bg-muted p-4"
      >
        <MailCheck aria-hidden className="mt-0.5 h-5 w-5 shrink-0 text-primary" />
        <p className="text-sm text-muted-foreground">{t(AUTH_COPY.resetLinkSent)}</p>
      </output>
    );
  }

  return (
    <Form {...form}>
      <form noValidate className="form-stack" onSubmit={onSubmit}>
        <AuthFormError message={state.error} />

        <FormInputField
          autoComplete="email"
          control={form.control}
          disabled={isPending}
          inputMode="email"
          label={t("Email")}
          name="email"
          placeholder={`you@${PLACEHOLDER_DOMAIN}`}
          serverError={state.fieldErrors?.email && text(state.fieldErrors?.email)}
          type="email"
        />

        <TurnstileWidget siteKey={captchaSiteKey} />

        <Button className="w-full" disabled={isPending} size="lg" type="submit">
          {isPending ? (
            <>
              <Loader2 aria-hidden className="animate-spin" />
              {t("Sending…")}
            </>
          ) : (
            t("Send reset link")
          )}
        </Button>
      </form>
    </Form>
  );
}
