"use client";

import { PLACEHOLDER_DOMAIN } from "@/lib/constants";
import Link from "next/link";
import { useActionState, startTransition, useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { withLocalizedErrors } from "@/lib/i18n/resolver";
import { Loader2 } from "lucide-react";

import { loginAction, type LoginState } from "@/app/login/actions";
import { AuthFormError } from "@/components/auth/auth-form-error";
import { SocialLoginButtons } from "@/components/auth/social-login-buttons";
import { PasskeyAutofill } from "@/components/auth/passkey-autofill";
import { TurnstileWidget, takeCaptchaToken } from "@/components/auth/turnstile-widget";
import { CAPTCHA_FORM_FIELD } from "@nayanjaiswal1/kit/lib/captcha";
import { AUTH_COPY, loginSchema, type LoginInput } from "@/lib/validation/auth";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import ROUTES from "@/lib/routes";
import { useI18n } from "@/lib/i18n/context";

const INITIAL_STATE: LoginState = {};

interface LoginFormProps {
  oauthError?: string;
  next?: string;
  adding?: boolean;
  captchaSiteKey: string;
}

const OAUTH_ERROR_MESSAGES: Record<string, string> = {
  state_mismatch: "Login failed due to a security check. Please try again.",
  exchange_failed: "Could not complete social login. Please try again.",
  missing_code: "OAuth provider did not return a code. Please try again.",
  unknown_provider: "Unknown social login provider.",
  account_error: "Could not create or link your account. Please try again.",
  userinfo_failed: "Could not retrieve your profile from the provider.",
  network: "Network error during social login. Please try again.",
  server_error: "A server error occurred. Please try again.",
  missing_token: "Session token missing. Please try again.",
  age_required: "No MindForge account is linked to that login yet. Confirm you are 18 or older above to create one, or use \"Create an account\" below.",
  mfa_expired: "Your sign-in expired. Please sign in again.",
  signup_closed: AUTH_COPY.signupClosed,
  sso_required: "Your organization signs in with single sign-on. Use \"Sign in with SSO\" below.",
  sso_unavailable: "Single sign-on is not set up for that email or organization.",
  sso_rejected: "Your organization's sign-in was not accepted. Ask your administrator to check your account.",
  sso_seats: "Your organization has no free seats. Ask your administrator to add one.",
  config: "Authentication is not configured. Contact support.",
};

export function LoginForm({ oauthError, next, adding, captchaSiteKey }: LoginFormProps) {
  const { t, text, rich } = useI18n();
  const [state, formAction, isPending] = useActionState(loginAction, INITIAL_STATE);
  const [socialPending, setSocialPending] = useState(false);
  const locked = isPending || socialPending;
  const signingUp = oauthError === "age_required";
  const [ageDeclared, setAgeDeclared] = useState(false);

  const form = useForm<LoginInput>({
    resolver: withLocalizedErrors(zodResolver(loginSchema), text),
    defaultValues: { email: "", password: "" },
    values: state.email === undefined ? undefined : { email: state.email, password: "" },
    mode: "onTouched",
  });

  const onSubmit = form.handleSubmit((values, event) => {
    const data = new FormData();
    data.set("email", values.email);
    data.set("password", values.password);
    data.set(CAPTCHA_FORM_FIELD, takeCaptchaToken(event?.target));
    if (next) data.set("next", next);
    startTransition(() => formAction(data));
  });

  const oauthMessage = oauthError
    ? (OAUTH_ERROR_MESSAGES[oauthError] ?? "Social login failed. Please try again.")
    : undefined;

  return (
    <div className="form-stack">
      <PasskeyAutofill next={next} />
      {signingUp && (
        <div className="flex items-start gap-2.5">
          <Checkbox
            checked={ageDeclared}
            className="mt-0.5"
            disabled={locked}
            id="login-age-declared"
            onCheckedChange={(checked) => setAgeDeclared(checked === true)}
          />
          <label className="text-sm leading-relaxed text-muted-foreground" htmlFor="login-age-declared">
            {rich("I confirm that I am 18 years of age or older and agree to the {terms} and {privacy}.", {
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
          </label>
        </div>
      )}
      <SocialLoginButtons
        adding={adding}
        ageDeclared={signingUp ? ageDeclared : undefined}
        disabled={locked}
        onProviderSelect={() => setSocialPending(true)}
      />

      <Button asChild variant="outline">
        <Link href={ROUTES.LOGIN_SSO}>{t("Sign in with SSO")}</Link>
      </Button>

      <div className="divider-label">{t("or continue with email")}</div>

      <Form {...form}>
        <form noValidate className="form-stack" onSubmit={onSubmit}>
          <AuthFormError message={state.error ?? oauthMessage} />

          <FormInputField
            autoComplete="email webauthn"
            control={form.control}
            disabled={locked}
            inputMode="email"
            label={t("Email")}
            name="email"
            placeholder={`you@${PLACEHOLDER_DOMAIN}`}
            serverError={state.fieldErrors?.email && text(state.fieldErrors?.email)}
            type="email"
          />

          <FormInputField
            autoComplete="current-password"
            control={form.control}
            disabled={locked}
            label={t("Password")}
            name="password"
            placeholder={t("Enter your password")}
            serverError={state.fieldErrors?.password && text(state.fieldErrors?.password)}
            type="password"
          />

          <TurnstileWidget siteKey={captchaSiteKey} />

          <Link
            className="-mt-2 self-end text-xs font-medium"
            href={ROUTES.FORGOT_PASSWORD}
          >
            {t("Forgot password?")}
          </Link>

          <Button className="mt-1 w-full" disabled={locked} size="lg" type="submit">
            {isPending ? (
              <>
                <Loader2 aria-hidden className="animate-spin" />
                {t("Signing in…")}
              </>
            ) : (
              t("Sign in")
            )}
          </Button>
        </form>
      </Form>
    </div>
  );
}
