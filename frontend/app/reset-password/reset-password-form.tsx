"use client";

import { useActionState, startTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { withLocalizedErrors } from "@/lib/i18n/resolver";
import { Loader2 } from "lucide-react";

import { resetPasswordAction, type ResetPasswordState } from "@/app/reset-password/actions";
import { AuthFormError } from "@/components/auth/auth-form-error";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { resetPasswordSchema, type ResetPasswordInput } from "@/lib/validation/auth";
import { useI18n } from "@/lib/i18n/context";

const INITIAL_STATE: ResetPasswordState = {};

interface ResetPasswordFormProps {
  token: string;
}

export function ResetPasswordForm({ token }: ResetPasswordFormProps) {
  const { t, text } = useI18n();
  const [state, formAction, isPending] = useActionState(resetPasswordAction, INITIAL_STATE);

  const form = useForm<ResetPasswordInput>({
    resolver: withLocalizedErrors(zodResolver(resetPasswordSchema), text),
    defaultValues: { newPassword: "", confirmPassword: "" },
    mode: "onTouched",
  });

  const onSubmit = form.handleSubmit((values) => {
    const data = new FormData();
    data.set("token", token);
    data.set("newPassword", values.newPassword);
    data.set("confirmPassword", values.confirmPassword);
    startTransition(() => formAction(data));
  });

  return (
    <Form {...form}>
      <form noValidate className="form-stack" onSubmit={onSubmit}>
        <AuthFormError message={state.error} />

        <FormInputField
          autoComplete="new-password"
          control={form.control}
          description={t("8–72 characters")}
          disabled={isPending}
          label={t("New password")}
          name="newPassword"
          placeholder={t("Create a new password")}
          serverError={state.fieldErrors?.newPassword && text(state.fieldErrors?.newPassword)}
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

        <Button className="w-full" disabled={isPending} size="lg" type="submit">
          {isPending ? (
            <>
              <Loader2 aria-hidden className="animate-spin" />
              {t("Updating…")}
            </>
          ) : (
            t("Reset password")
          )}
        </Button>
      </form>
    </Form>
  );
}
