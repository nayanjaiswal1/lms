"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { parseAsBoolean, useQueryState } from "nuqs";
import { toast } from "sonner";
import { PlusCircle } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@nayanjaiswal1/kit/ui/dialog";
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from "@nayanjaiswal1/kit/ui/form";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { createSupportTicketAction } from "@/lib/tickets/actions";

const CreateTicketSchema = z.object({
  subject: z.string().min(3, "Subject must be at least 3 characters.").max(200),
  message: z.string().min(1, "Tell us what's going on.").max(4000),
});
type CreateTicketFormData = z.infer<typeof CreateTicketSchema>;

const ERROR_REF = /^[A-Za-z0-9._-]{1,64}$/;

export function CreateTicketDialog() {
  const [open, setOpen] = useQueryState("new-ticket", parseAsBoolean.withDefault(false));
  const [, setTicket] = useQueryState("ticket");
  const [errorRef, setErrorRef] = useQueryState("error-ref");
  const ref = errorRef && ERROR_REF.test(errorRef) ? errorRef : null;
  const form = useForm<CreateTicketFormData>({
    resolver: zodResolver(CreateTicketSchema),
    defaultValues: ref
      ? { subject: "A page showed an error", message: `\n\nError ID: ${ref}` }
      : { subject: "", message: "" },
  });

  async function onSubmit(data: CreateTicketFormData) {
    const result = await createSupportTicketAction(data.subject, data.message);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success("Ticket submitted.");
    void setOpen(null);
    void setErrorRef(null);
    form.reset({ subject: "", message: "" });
    if (result.data) void setTicket(result.data.id);
  }

  return (
    <Dialog open={open} onOpenChange={(next) => void setOpen(next || null)}>
      <DialogTrigger asChild>
        <Button className="gap-2">
          <PlusCircle aria-hidden className="h-4 w-4" />
          New ticket
        </Button>
      </DialogTrigger>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>Raise a support ticket</DialogTitle>
          <DialogDescription>
            Tell us what&apos;s going on and a team member will follow up here.
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form className="form-stack" onSubmit={form.handleSubmit(onSubmit)}>
            <FormField
              control={form.control}
              name="subject"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Subject</FormLabel>
                  <FormControl>
                    <Input placeholder="Short summary of the issue" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="message"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Message</FormLabel>
                  <FormControl>
                    <Textarea placeholder="Describe what's happening, and any steps to reproduce it…" rows={5} {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <DialogFooter>
              <Button disabled={form.formState.isSubmitting} type="submit">
                {form.formState.isSubmitting ? "Submitting…" : "Submit ticket"}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
