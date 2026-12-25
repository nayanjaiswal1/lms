"use client";

import { useState, useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { withLocalizedErrors } from "@/lib/i18n/resolver";
import { CheckCircle2, Loader2 } from "lucide-react";

import { requestAccessAction } from "@/app/register/request-access-actions";
import { AuthFormError } from "@/components/auth/auth-form-error";
import { TurnstileWidget, takeCaptchaToken } from "@/components/auth/turnstile-widget";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { CAPTCHA_FORM_FIELD } from "@nayanjaiswal1/kit/lib/captcha";
import { PLACEHOLDER_DOMAIN } from "@/lib/constants";
import type { ActionResult } from "@/lib/server/api";
import { AUTH_COPY, requestAccessSchema, type RequestAccessInput } from "@/lib/validation/auth";
import { useI18n } from "@/lib/i18n/context";

export function RequestAccessForm({ captchaSiteKey }: { captchaSiteKey: string }) {
  const { t, text } = useI18n();
  const [result, setResult] = useState<ActionResult<{ message: string }> | null>(null);
  const [isPending, startTransition] = useTransition();

  const form = useForm<RequestAccessInput>({
    resolver: withLocalizedErrors(zodResolver(requestAccessSchema), text),
    defaultValues: { name: "", email: "", reason: "" },
    mode: "onTouched",
  });

  const onSubmit = form.handleSubmit((values, event) => {
    const data = new FormData();
    data.set("name", values.name);
    data.set("email", values.email);
    data.set("reason", values.reason);
    data.set(CAPTCHA_FORM_FIELD, takeCaptchaToken(event?.target));
    startTransition(async () => setResult(await requestAccessAction(data)));
  });

  if (result?.ok) {
    return (
      <output className="flex items-start gap-2 text-sm text-foreground">
        <CheckCircle2 aria-hidden className="mt-0.5 size-4 shrink-0 text-success" />
        {t(AUTH_COPY.accessRequested)}
      </output>
    );
  }

  return (
    <Form {...form}>
      <form noValidate className="form-stack" onSubmit={onSubmit}>
        <AuthFormError message={result?.fieldErrors ? undefined : result?.error} />
        <FormInputField
          autoComplete="name"
          control={form.control}
          disabled={isPending}
          label={t("Full name")}
          name="name"
          placeholder="Alex Morgan"
          serverError={result?.fieldErrors?.name && text(result?.fieldErrors?.name)}
        />
        <FormInputField
          autoComplete="email"
          control={form.control}
          disabled={isPending}
          inputMode="email"
          label={t("Email")}
          name="email"
          placeholder={`you@${PLACEHOLDER_DOMAIN}`}
          serverError={result?.fieldErrors?.email && text(result?.fieldErrors?.email)}
          type="email"
        />
        <FormTextareaField
          control={form.control}
          description={t("Optional. What would you like to use MindForge for?")}
          disabled={isPending}
          label={t("Why you'd like access")}
          name="reason"
          rows={3}
        />
        <TurnstileWidget siteKey={captchaSiteKey} />
        <Button className="w-full" disabled={isPending} size="lg" type="submit">
          {isPending ? (
            <>
              <Loader2 aria-hidden className="animate-spin" />
              {t("Sending…")}
            </>
          ) : (
            t("Request access")
          )}
        </Button>
      </form>
    </Form>
  );
}
