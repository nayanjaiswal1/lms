"use client";

import { useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Form } from "@/components/ui/form";
import { FormInputField } from "@/components/ui/form-input-field";
import { BUDDY_COPY } from "@/lib/constants";
import { inviteBuddyAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";

const schema = z.object({ email: z.string().trim().email(BUDDY_COPY.emailInvalid).or(z.literal("")) });
type Values = z.infer<typeof schema>;

/** Invite one person: copy a link, or add an email. The answer to an email is always the same neutral line. */
export function BuddyInviteForm({ pathId }: { pathId: string }) {
  const [sent, setSent] = useState(false);
  const form = useForm<Values>({ resolver: zodResolver(schema), defaultValues: { email: "" } });

  async function copyLink() {
    const result = await inviteBuddyAction(pathId);
    const token = result.data?.token;
    if (!result.ok || !token) return void toast.error(result.error ?? BUDDY_COPY.failed);
    const url = `${window.location.origin}${ROUTES.PATHS}?buddyToken=${encodeURIComponent(token)}`;
    try {
      await navigator.clipboard.writeText(url);
      toast.success(BUDDY_COPY.linkCopied);
    } catch {
      toast.message(url);
    }
  }

  async function sendEmail({ email }: Values) {
    const result = await inviteBuddyAction(pathId, email || undefined);
    if (!result.ok) return void toast.error(result.error ?? BUDDY_COPY.failed);
    setSent(true);
  }

  return (
    <Form {...form}>
      <form className="flex flex-col gap-3" onSubmit={form.handleSubmit(sendEmail)}>
        <p className="text-sm text-muted-foreground">{BUDDY_COPY.inviteIntro}</p>
        <Button type="button" variant="outline" onClick={() => void copyLink()}>
          {BUDDY_COPY.copyLink}
        </Button>
        <FormInputField control={form.control} label={BUDDY_COPY.emailLabel} name="email" type="email" />
        <Button disabled={form.formState.isSubmitting} type="submit" variant="outline">
          {BUDDY_COPY.sendEmail}
        </Button>
        {sent && (
          <output className="text-sm text-muted-foreground">
            {BUDDY_COPY.emailNeutral}
          </output>
        )}
      </form>
    </Form>
  );
}
