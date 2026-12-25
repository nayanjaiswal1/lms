"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { loginPasskeyBeginAction, loginPasskeyFinishAction } from "@/app/login/actions";
import { prepareRequestOptions, serializeAssertedCredential } from "@nayanjaiswal1/kit/lib/webauthn";
import ROUTES from "@/lib/routes";
import { useI18n } from "@/lib/i18n/context";

interface PasskeyAutofillProps {
  next?: string;
}

export function PasskeyAutofill({ next }: PasskeyAutofillProps) {
  const { t, text } = useI18n();
  const router = useRouter();

  useEffect(() => {
    if (typeof window === "undefined" || !("PublicKeyCredential" in window)) return;
    if (!("isConditionalMediationAvailable" in PublicKeyCredential)) return;

    const controller = new AbortController();

    (async () => {
      const available = await PublicKeyCredential.isConditionalMediationAvailable();
      if (!available || controller.signal.aborted) return;

      const begin = await loginPasskeyBeginAction();
      if (!begin.ok || !begin.data || controller.signal.aborted) return;

      const credential = (await navigator.credentials.get({
        ...prepareRequestOptions(begin.data.options),
        mediation: "conditional",
        signal: controller.signal,
      })) as PublicKeyCredential | null;
      if (!credential) return;

      const result = await loginPasskeyFinishAction(
        begin.data.handle,
        serializeAssertedCredential(credential),
        next,
      );
      if (result.error) {
        toast.error(text(result.error));
        return;
      }
      router.push(result.redirectTo ?? ROUTES.DASHBOARD);
    })().catch((err: unknown) => {
      if (err instanceof Error && err.name === "AbortError") return;
      if (err instanceof Error && (err.name === "SecurityError" || err.name === "NotSupportedError")) {
        console.warn("[passkey] autofill unavailable here:", err);
        return;
      }
      console.error("[passkey] conditional sign-in failed:", err);
      const detail = err instanceof Error ? `${err.name}: ${err.message}` : "";
      toast.error(detail ? t("Passkey sign-in failed: {detail}", { detail }) : t("Passkey sign-in failed. Please try again."));
    });

    return () => controller.abort();
  }, [next, router, t, text]);

  return null;
}
