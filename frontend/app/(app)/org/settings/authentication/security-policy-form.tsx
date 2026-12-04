"use client";

import { useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@/components/ui/form";
import { FormInputField } from "@/components/ui/form-input-field";
import { FormSwitchField } from "@/components/ui/form-switch-field";
import { FormTextareaField } from "@/components/ui/form-textarea-field";
import { ConfirmDialog } from "@/components/shared/confirm-dialog";
import type { OrgSecurityPolicy } from "@/lib/orgs/types";
import {
  saveSecurityPolicyAction,
  type SecurityPolicyInput,
} from "@/app/(app)/org/settings/authentication/security-policy-actions";

// Blank means "no limit"; limits mirror the backend (orgpolicy package).
const optionalMinutes = (min: number, max: number, label: string) =>
  z
    .string()
    .regex(/^\d*$/, `${label} must be a whole number of minutes`)
    .refine((v) => v === "" || (Number(v) >= min && Number(v) <= max), `${label} must be ${min}–${max} minutes`);

const Schema = z.object({
  require_mfa: z.boolean(),
  mfa_grace_days: z.string().regex(/^\d+$/, "Enter a whole number of days").refine((v) => Number(v) <= 90, "At most 90 days"),
  session_max_minutes: optionalMinutes(15, 43200, "Session lifetime"),
  session_idle_minutes: optionalMinutes(5, 10080, "Idle timeout"),
  ip_allowlist: z.string(),
});
type FormData = z.infer<typeof Schema>;

interface SecurityPolicyFormProps {
  orgId: string;
  policy: OrgSecurityPolicy;
}

function toInput(data: FormData, confirmLockout: boolean): SecurityPolicyInput {
  return {
    require_mfa: data.require_mfa,
    mfa_grace_days: Number(data.mfa_grace_days),
    session_max_minutes: data.session_max_minutes === "" ? null : Number(data.session_max_minutes),
    session_idle_minutes: data.session_idle_minutes === "" ? null : Number(data.session_idle_minutes),
    ip_allowlist: data.ip_allowlist.split(/[\s,]+/).filter(Boolean),
    confirm_lockout: confirmLockout,
  };
}

export function SecurityPolicyForm({ orgId, policy }: SecurityPolicyFormProps) {
  // The submitted values held while the admin confirms an allowlist that excludes their own IP.
  const [lockout, setLockout] = useState<FormData | null>(null);
  const form = useForm<FormData>({
    resolver: zodResolver(Schema),
    defaultValues: {
      require_mfa: policy.require_mfa,
      mfa_grace_days: String(policy.mfa_grace_days),
      session_max_minutes: policy.session_max_minutes?.toString() ?? "",
      session_idle_minutes: policy.session_idle_minutes?.toString() ?? "",
      ip_allowlist: policy.ip_allowlist.join("\n"),
    },
  });

  const save = async (data: FormData, confirmLockout: boolean) => {
    const res = await saveSecurityPolicyAction(orgId, toInput(data, confirmLockout));
    if (res.code === "ip_lockout") {
      setLockout(data);
      return;
    }
    if (!res.ok) {
      toast.error(res.error ?? "Failed to save the security policy.");
      return;
    }
    setLockout(null);
    form.reset(data);
    toast.success("Security policy saved.");
  };

  const requireMfa = useWatch({ control: form.control, name: "require_mfa" });

  return (
    <Form {...form}>
      <form className="form-stack" onSubmit={form.handleSubmit((d) => save(d, false))}>
        <FormSwitchField
          control={form.control}
          description={
            policy.members_without_mfa > 0
              ? `${policy.members_without_mfa} active member${policy.members_without_mfa === 1 ? " has" : "s have"} no MFA yet.`
              : "Every active member already has MFA."
          }
          label="Require MFA for all members"
          name="require_mfa"
        />
        {requireMfa && (
          <FormInputField
            control={form.control}
            description="Members without MFA can keep signing in for this many days, then must set it up first. 0 means their next sign-in."
            inputMode="numeric"
            label="MFA grace period (days)"
            name="mfa_grace_days"
          />
        )}
        <div className="grid-responsive-2">
          <FormInputField
            control={form.control}
            description="Members are signed out this long after they signed in. Leave blank for no limit."
            inputMode="numeric"
            label="Session lifetime (minutes)"
            name="session_max_minutes"
          />
          <FormInputField
            control={form.control}
            description="Members are signed out after this long without activity. Leave blank for no limit."
            inputMode="numeric"
            label="Idle timeout (minutes)"
            name="session_idle_minutes"
          />
        </div>
        <FormTextareaField
          className="font-mono"
          control={form.control}
          description={`One IP address or CIDR range per line (e.g. 203.0.113.0/24). Members outside the list are refused. Leave empty to allow any network. You are connecting from ${policy.your_ip}.`}
          label="Allowed IP ranges"
          name="ip_allowlist"
          rows={4}
        />
        <div className="flex justify-end">
          <Button disabled={form.formState.isSubmitting || !form.formState.isDirty} type="submit">
            {form.formState.isSubmitting ? "Saving…" : "Save policy"}
          </Button>
        </div>
      </form>
      <ConfirmDialog
        confirmLabel="Save and risk lock-out"
        description={`Your current address (${policy.your_ip}) is not in this list. Once saved, you will not be able to open this organization from here.`}
        destructive
        open={lockout !== null}
        pending={form.formState.isSubmitting}
        title="Lock yourself out?"
        onConfirm={() => lockout && save(lockout, true)}
        onOpenChange={(open) => !open && setLockout(null)}
      />
    </Form>
  );
}
