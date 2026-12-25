"use client";

import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { UserPlus } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@nayanjaiswal1/kit/ui/dialog";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import ROUTES from "@/lib/routes";
import { inviteStudentAction } from "@/lib/tutor/actions";

const schema = z.object({ email: z.string().trim().email("Enter the student's email address") });

export function AddStudentDialog() {
  const [open, setOpen] = useState(false);
  const [sent, setSent] = useState<{ email: string; link: string } | null>(null);
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { email: "" } });

  const onSubmit = form.handleSubmit(async ({ email }) => {
    const result = await inviteStudentAction(email);
    if (!result.data) {
      form.setError("email", { message: result.error ?? "Couldn't invite this student." });
      return;
    }
    setSent({ email, link: `${window.location.origin}${ROUTES.ORG_JOIN}?token=${encodeURIComponent(result.data.token)}` });
    form.reset();
  });

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        if (!next) setSent(null);
      }}
    >
      <DialogTrigger asChild>
        <Button><UserPlus aria-hidden className="me-1.5 h-4 w-4" />Add student</Button>
      </DialogTrigger>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>{sent ? "Invitation sent" : "Add a student"}</DialogTitle>
          <DialogDescription>
            {sent
              ? `We emailed ${sent.email}. You can also send the link yourself, for example on WhatsApp. It works for 7 days and only for this email address.`
              : "They get an email with a link to join."}
          </DialogDescription>
        </DialogHeader>
        {sent ? (
          <div className="flex flex-col gap-4">
            <p className="break-all rounded-md bg-muted p-3 text-sm">{sent.link}</p>
            <div className="flex flex-wrap gap-2">
              <CopyButton label="Copy link" value={sent.link} />
              <Button size="sm" variant="ghost" onClick={() => setSent(null)}>Add another</Button>
            </div>
          </div>
        ) : (
          <Form {...form}>
            <form noValidate className="form-stack" onSubmit={onSubmit}>
              <FormInputField control={form.control} label="Student's email" name="email" type="email" />
              <Button disabled={form.formState.isSubmitting} type="submit">{form.formState.isSubmitting ? "Sending…" : "Send invitation"}</Button>
            </form>
          </Form>
        )}
      </DialogContent>
    </Dialog>
  );
}
