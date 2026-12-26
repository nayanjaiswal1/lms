"use client";

import { useRef, useEffect, useActionState } from "react";
import { Loader2 } from "lucide-react";

import { verifyEmailAction, type VerifyEmailState } from "@/app/verify-email/actions";
import { AuthFormError } from "@/components/auth/auth-form-error";
import { useI18n } from "@/lib/i18n/context";

interface VerifyEmailAutoSubmitProps {
  token: string;
  email: string;
}

const INITIAL_STATE: VerifyEmailState = {};

export function VerifyEmailAutoSubmit({ token, email }: VerifyEmailAutoSubmitProps) {
  const { rich } = useI18n();
  const formRef = useRef<HTMLFormElement>(null);
  const [state, formAction, isPending] = useActionState(verifyEmailAction, INITIAL_STATE);

  useEffect(() => {
    formRef.current?.requestSubmit();
  }, []);

  return (
    <div className="flex flex-col gap-4">
      {isPending && (
        <p className="flex items-center gap-2 text-sm text-muted-foreground">
          <Loader2 aria-hidden className="h-4 w-4 animate-spin" />
          {rich("Verifying your email for {email}…", { email: <span className="font-medium text-foreground" key="email">{email}</span> })}
        </p>
      )}

      <AuthFormError message={state.error} />

      <form aria-hidden action={formAction} className="hidden" ref={formRef}>
        <input name="token" type="hidden" value={token} />
      </form>
    </div>
  );
}
