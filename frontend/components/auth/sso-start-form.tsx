"use client";

import { formString } from "@nayanjaiswal1/kit/lib/form-data";
import type { FormEvent } from "react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { useI18n } from "@/lib/i18n/context";

export function SSOStartForm() {
  const { t } = useI18n();
  function start(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const email = formString(new FormData(event.currentTarget), "email");
    window.location.assign(`/api/auth/sso/start?email=${encodeURIComponent(email)}`);
  }
  return (
    <form className="form-stack" onSubmit={start}>
      <Label htmlFor="sso-email">{t("Work email")}</Label>
      <Input required autoComplete="email" id="sso-email" name="email" type="email" />
      <Button type="submit">{t("Continue")}</Button>
    </form>
  );
}
