"use client";

import { PLACEHOLDER_DOMAIN } from "@/lib/constants";
import Link from "next/link";
import { useActionState, startTransition } from "react";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { withLocalizedErrors } from "@/lib/i18n/resolver";
import { Loader2 } from "lucide-react";

import { registerAction, type RegisterState } from "@/app/register/actions";
import { AuthFormError } from "@/components/auth/auth-form-error";
import { HAS_SOCIAL_LOGIN, SocialLoginButtons } from "@/components/auth/social-login-buttons";
import {
  TurnstileWidget,
  takeCaptchaToken,
} from "@/components/auth/turnstile-widget";
import { CAPTCHA_FORM_FIELD } from "@nayanjaiswal1/kit/lib/captcha";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { LabeledCheckboxField } from "@/components/shared/labeled-checkbox-field";
import ROUTES from "@/lib/routes";
import { registerSchema, type RegisterInput } from "@/lib/validation/auth";
import { useI18n } from "@/lib/i18n/context";

const INITIAL_STATE: RegisterState = {};

export function RegisterForm({ captchaSiteKey }: { captchaSiteKey: string }) {
  const { t, text, rich } = useI18n();
  const [state, formAction, isPending] = useActionState(
    registerAction,
    INITIAL_STATE,
  );

  const form = useForm<RegisterInput>({
    resolver: withLocalizedErrors(zodResolver(registerSchema), text),
    defaultValues: {
      name: "",
      email: "",
      password: "",
      confirmPassword: "",
      acceptTerms: false,
      ageDeclared: false,
    },
    mode: "onTouched",
  });

  const ageDeclared = useWatch({ control: form.control, name: "ageDeclared" });

  const onSubmit = form.handleSubmit((values, event) => {
    const data = new FormData();
    data.set("name", values.name);
    data.set("email", values.email);
    data.set("password", values.password);
    data.set("confirmPassword", values.confirmPassword);
    data.set("acceptTerms", String(values.acceptTerms));
    data.set("ageDeclared", String(values.ageDeclared));
    data.set(CAPTCHA_FORM_FIELD, takeCaptchaToken(event?.target));
    startTransition(() => formAction(data));
  });

  return (
    <Form {...form}>
      <div className="form-stack">
        <LabeledCheckboxField
          control={form.control}
          disabled={isPending}
          label={t("I confirm that I am 18 years of age or older.")}
          name="ageDeclared"
          serverError={state.fieldErrors?.ageDeclared && text(state.fieldErrors?.ageDeclared)}
        />
        <SocialLoginButtons ageDeclared={ageDeclared} disabled={isPending} />
        {HAS_SOCIAL_LOGIN && <div className="divider-label">{t("or sign up with email")}</div>}

        <form noValidate className="form-stack" onSubmit={onSubmit}>
          <AuthFormError message={state.error} />

          <FormInputField
            autoComplete="name"
            control={form.control}
            disabled={isPending}
            label={t("Full name")}
            name="name"
            placeholder="Alex Morgan"
            serverError={state.fieldErrors?.name && text(state.fieldErrors?.name)}
          />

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

          <FormInputField
            autoComplete="new-password"
            control={form.control}
            description={t("8–72 characters")}
            disabled={isPending}
            label={t("Password")}
            name="password"
            placeholder={t("Create a password")}
            serverError={state.fieldErrors?.password && text(state.fieldErrors?.password)}
            type="password"
          />

          <FormInputField
            autoComplete="new-password"
            control={form.control}
            disabled={isPending}
            label={t("Confirm password")}
            name="confirmPassword"
            placeholder={t("Enter it again")}
            serverError={state.fieldErrors?.confirmPassword && text(state.fieldErrors?.confirmPassword)}
            type="password"
          />

          <LabeledCheckboxField
            control={form.control}
            disabled={isPending}
            label={
              <span className="leading-normal">
                {rich("I agree to the {terms} and {privacy}.", {
                  terms: (
                    <Link className="font-medium" href={ROUTES.LEGAL_TERMS} key="terms" target="_blank">
                      {t("Terms of Service")}
                    </Link>
                  ),
                  privacy: (
                    <Link className="font-medium" href={ROUTES.LEGAL_PRIVACY} key="privacy" target="_blank">
                      {t("Privacy Policy")}
                    </Link>
                  ),
                })}
              </span>
            }
            name="acceptTerms"
            serverError={state.fieldErrors?.acceptTerms && text(state.fieldErrors?.acceptTerms)}
          />

          <TurnstileWidget siteKey={captchaSiteKey} />

          <Button
            className="w-full"
            disabled={isPending}
            size="lg"
            type="submit"
          >
            {isPending ? (
              <>
                <Loader2 aria-hidden className="animate-spin" />
                {t("Creating account…")}
              </>
            ) : (
              t("Create account")
            )}
          </Button>
        </form>
      </div>
    </Form>
  );
}
