"use client";

import { useActionState } from "react";
import { Loader2 } from "lucide-react";

import {
  resendVerificationAction,
  verifyEmailAction,
  type ResendVerificationState,
  type VerifyEmailState,
} from "@/app/verify-email/actions";
import { AuthFormError } from "@/components/auth/auth-form-error";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { useI18n } from "@/lib/i18n/context";

const INITIAL_STATE: VerifyEmailState = {};
const RESEND_INITIAL: ResendVerificationState = {};

interface VerifyEmailFormProps {
  email: string;
}

export function VerifyEmailForm({ email }: VerifyEmailFormProps) {
  const { t } = useI18n();
  const [state, formAction, isPending] = useActionState(verifyEmailAction, INITIAL_STATE);
  const [resend, resendAction, isResending] = useActionState(
    resendVerificationAction,
    RESEND_INITIAL,
  );

  return (
    <div className="flex flex-col gap-4">
      <form action={formAction} className="form-stack">
        <AuthFormError message={state.error} />

        {email ? (
          <input name="email" type="hidden" value={email} />
        ) : (
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="email">{t("Email")}</Label>
            <Input
              autoComplete="email"
              disabled={isPending}
              id="email"
              name="email"
              required
              type="email"
            />
          </div>
        )}

        <div className="flex flex-col gap-1.5">
          <Label htmlFor="code">{t("Verification code")}</Label>
          <Input
            autoComplete="one-time-code"
            className="font-mono tracking-widest"
            disabled={isPending}
            id="code"
            inputMode="numeric"
            maxLength={6}
            name="code"
            pattern="[0-9]{6}"
            placeholder="123456"
            required
            type="text"
          />
        </div>

        <Button className="w-full" disabled={isPending} size="lg" type="submit">
          {isPending ? (
            <>
              <Loader2 aria-hidden className="animate-spin" />
              {t("Verifying…")}
            </>
          ) : (
            t("Verify email")
          )}
        </Button>
      </form>

      {email ? (
        <form action={resendAction} className="flex flex-col gap-2 text-sm text-muted-foreground">
          <AuthFormError message={resend.error} />
          <input name="email" type="hidden" value={email} />
          {resend.sent ? (
            <output>{t("A new code is on its way if that address has an unverified account.")}</output>
          ) : (
            <p className="flex flex-wrap items-center gap-x-1">
              {t("Didn't get it?")}
              <Button disabled={isResending} size="sm" type="submit" variant="link">
                {isResending ? t("Sending…") : t("Send a new code")}
              </Button>
            </p>
          )}
        </form>
      ) : null}
    </div>
  );
}
