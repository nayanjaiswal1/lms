"use client";

import { useRouter } from "next/navigation";
import { ShieldCheck } from "lucide-react";

import { beginMfaSetupAction, enableMfaAction } from "@/app/(app)/settings/security/actions";
import { MfaRecoveryRegenerate } from "@/components/settings/mfa-recovery-regenerate";
import { MfaDisableForm } from "@/components/settings/mfa-disable-form";
import { MfaEnrollment } from "@/components/shared/mfa-enrollment";
import { useI18n } from "@/lib/i18n/context";

export interface MfaStatus {
  enabled: boolean;
  required: boolean;
  recovery_codes_remaining: number;
}

interface MfaCardProps {
  status: MfaStatus;
}

export function MfaCard({ status }: MfaCardProps) {
  const { t, plural } = useI18n();
  const router = useRouter();
  const refresh = () => router.refresh();

  return (
    <section aria-labelledby="mfa-heading" className="card-base space-y-5 p-6">
      <div>
        <h2 className="flex items-center gap-2 text-lg font-semibold text-foreground" id="mfa-heading">
          <ShieldCheck aria-hidden className="h-5 w-5 text-primary" />
          {t("Two-factor authentication")}
        </h2>
        <p className="text-sm text-muted-foreground">
          {t("Require a code from an authenticator app, in addition to your password, when you sign in.")}
          {status.required && ` ${t("It is required for your role.")}`}
        </p>
      </div>

      {status.enabled ? (
        <>
          <p className="text-sm text-foreground">
            {plural({ one: "Enabled. {count} recovery code remaining.", other: "Enabled. {count} recovery codes remaining." }, status.recovery_codes_remaining)}
          </p>
          <MfaRecoveryRegenerate onDone={refresh} />
          {!status.required && <MfaDisableForm onDisabled={refresh} />}
        </>
      ) : (
        <MfaEnrollment
          begin={beginMfaSetupAction}
          continueLabel={t("Done")}
          finish={enableMfaAction}
          startLabel={t("Set up two-factor authentication")}
          onComplete={refresh}
        />
      )}
    </section>
  );
}
