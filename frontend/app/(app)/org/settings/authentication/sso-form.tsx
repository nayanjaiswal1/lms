"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useFieldArray, useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { FormSwitchField } from "@nayanjaiswal1/kit/ui/form-switch-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import type { OrgSSO } from "@/lib/orgs/types";
import { saveSSOAction } from "./sso-actions";

const ROLES = [
  { value: "learner", label: "Learner" },
  { value: "mentor", label: "Mentor" },
  { value: "instructor", label: "Instructor" },
];

const schema = z.object({
  issuer_url: z.string().trim().refine((v) => !v || v.startsWith("https://"), "Use a full https address"),
  client_id: z.string().trim(),
  client_secret: z.string(),
  saml_metadata_xml: z.string().trim(),
  role_claim: z.string().trim().max(200),
  roles: z.array(z.object({ value: z.string().trim().min(1, "Enter a value"), role: z.string() })),
  require_sso: z.boolean(),
});
type SSOFormValues = z.infer<typeof schema>;

function SetupValue({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex flex-wrap items-center gap-2 text-sm">
      <span className="text-muted-foreground">{label}</span>
      <code className="min-w-0 break-all">{value}</code>
      <CopyButton label={`Copy ${label.toLowerCase()}`} value={value} />
    </div>
  );
}

interface SSOFormProps {
  orgId: string;
  initial: OrgSSO;
  saml: boolean;
}

export function SSOForm({ orgId, initial, saml }: SSOFormProps) {
  const form = useForm<SSOFormValues>({
    resolver: zodResolver(schema),
    defaultValues: {
      issuer_url: initial.issuer_url,
      client_id: initial.client_id,
      client_secret: "",
      saml_metadata_xml: initial.saml_metadata_xml,
      role_claim: initial.role_claim,
      roles: Object.entries(initial.role_map).map(([value, role]) => ({ value, role })),
      require_sso: initial.require_sso,
    },
  });
  const roles = useFieldArray({ control: form.control, name: "roles" });
  const busy = form.formState.isSubmitting;

  const onSubmit = form.handleSubmit(async ({ roles: rows, ...v }) => {
    const result = await saveSSOAction(orgId, { ...v, role_map: Object.fromEntries(rows.map((r) => [r.value, r.role])) });
    if (result.error || result.fieldErrors) {
      toast.error(Object.values(result.fieldErrors ?? {})[0] ?? result.error);
      return;
    }
    form.resetField("client_secret");
    toast.success("Identity provider saved");
  });

  return (
    <Form {...form}>
      <form noValidate className="form-stack" onSubmit={onSubmit}>
        {saml ? (
          <>
            <SetupValue label="Entity ID" value={initial.entity_id} />
            <SetupValue label="Reply URL" value={initial.acs_url} />
            <FormTextareaField control={form.control} description="Copy it from your identity provider. New certificates need a new copy." label="Provider metadata (XML)" name="saml_metadata_xml" rows={6} />
          </>
        ) : (
          <>
            <SetupValue label="Redirect URL" value={initial.callback_url} />
            <FormInputField control={form.control} label="Issuer URL" name="issuer_url" placeholder="https://" />
            <FormInputField autoComplete="off" control={form.control} label="Client ID" name="client_id" />
            <FormInputField autoComplete="off" control={form.control} label="Client secret" name="client_secret" placeholder={initial.has_secret ? "Saved. Type to replace it." : undefined} type="password" />
          </>
        )}
        <FormInputField control={form.control} description="Optional. New members get a role from this value, such as their job title or group. Everyone else starts as a learner." label="Role attribute" name="role_claim" />
        {roles.fields.map((row, i) => (
          <div className="flex items-end gap-3" key={row.id}>
            <FormInputField className="flex-1" control={form.control} label="Value" name={`roles.${i}.value`} />
            <FormSelectField control={form.control} label="Role" name={`roles.${i}.role`} options={ROLES} />
            <Button type="button" variant="ghost" onClick={() => roles.remove(i)}>Remove</Button>
          </div>
        ))}
        <Button className="self-start" size="sm" type="button" variant="outline" onClick={() => roles.append({ value: "", role: "instructor" })}>Add role rule</Button>
        {initial.tested ? (
          <FormSwitchField
            control={form.control}
            description="People with an email on your verified domains can no longer use a password, passkey or social login."
            label="Require single sign-on"
            name="require_sso"
          />
        ) : (
          <p className="text-sm text-muted-foreground">You can require single sign-on after someone has signed in with it once.</p>
        )}
        <SetupValue label="Sign-in link" value={initial.login_url} />
        <Button className="self-start" disabled={busy} type="submit">{busy ? "Saving…" : "Save identity provider"}</Button>
      </form>
    </Form>
  );
}
