"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@nayanjaiswal1/kit/ui/form";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@nayanjaiswal1/kit/ui/select";
import { ORG_ROLE_OPTIONS, PLACEHOLDER_DOMAIN } from "@/lib/constants";

const Schema = z.object({
  emailsRaw: z.string().min(1, "Enter at least one email address"),
  role: z.string().min(1, "Select a role"),
});

type FormData = z.infer<typeof Schema>;

function parseEmails(raw: string): string[] {
  return raw
    .split(/[\n,;]+/)
    .map((e) => e.trim().toLowerCase())
    .filter((e) => e.length > 0 && e.includes("@"));
}

interface InviteSendFormProps {
  onSend: (emails: string[], role: string) => Promise<void>;
}

export function InviteSendForm({ onSend }: InviteSendFormProps) {
  const form = useForm<FormData>({
    resolver: zodResolver(Schema),
    defaultValues: { emailsRaw: "", role: "student" },
  });

  async function onSubmit(data: FormData) {
    const emails = parseEmails(data.emailsRaw);
    if (emails.length === 0) {
      form.setError("emailsRaw", { message: "No valid email addresses found" });
      return;
    }
    await onSend(emails, data.role);
    form.reset();
  }

  return (
    <section className="card-base p-6">
      <h2 className="section-title mb-4">Batch Invite</h2>
      <Form {...form}>
        <form className="form-stack" onSubmit={form.handleSubmit(onSubmit)}>
          <FormField
            control={form.control}
            name="emailsRaw"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Email addresses</FormLabel>
                <FormControl>
                  <Textarea
                    {...field}
                    className="font-mono text-sm resize-y"
                    placeholder={
                      `alice@${PLACEHOLDER_DOMAIN}\nbob@${PLACEHOLDER_DOMAIN}\n\nor paste CSV: alice@x.com, bob@x.com`
                    }
                    rows={5}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <div className="stack-md items-end">
            <FormField
              control={form.control}
              name="role"
              render={({ field }) => (
                <FormItem className="w-full sm:w-44">
                  <FormLabel>Role</FormLabel>
                  <Select value={field.value} onValueChange={field.onChange}>
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="Select a role" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {ORG_ROLE_OPTIONS.map((opt) => (
                        <SelectItem key={opt.value} value={opt.value}>
                          {opt.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            <Button
              className="w-full sm:w-auto"
              disabled={form.formState.isSubmitting}
              type="submit"
            >
              {form.formState.isSubmitting ? "Sending…" : "Send Invites"}
            </Button>
          </div>
        </form>
      </Form>
    </section>
  );
}
