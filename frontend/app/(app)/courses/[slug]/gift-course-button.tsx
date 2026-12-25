"use client";

import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useMoney } from "@nayanjaiswal1/kit/ui/currency-context";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@nayanjaiswal1/kit/ui/dialog";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import type { CheckoutOptions } from "./use-course-checkout";

const schema = z.object({
  recipient_email: z.email("Enter a valid email"),
  message: z.string().trim().max(500),
});
type GiftForm = z.infer<typeof schema>;

interface GiftCourseButtonProps {
  priceCents: number;
  disabled: boolean;
  onStart: (options: CheckoutOptions) => Promise<void>;
}

export function GiftCourseButton({ priceCents, disabled, onStart }: GiftCourseButtonProps) {
  const [open, setOpen] = useState(false);
  const money = useMoney();
  const form = useForm<GiftForm>({ resolver: zodResolver(schema), defaultValues: { recipient_email: "", message: "" } });
  const onSubmit = form.handleSubmit(async (gift) => {
    setOpen(false);
    await onStart({ priceCents, gift });
  });
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button className="w-full" disabled={disabled} variant="outline">Buy as a gift</Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Buy as a gift</DialogTitle>
          <DialogDescription>We email them a code once you have paid. You can also copy it from your invoices page.</DialogDescription>
        </DialogHeader>
        <Form {...form}>
          <form noValidate className="form-stack" onSubmit={onSubmit}>
            <FormInputField control={form.control} label="Their email" name="recipient_email" type="email" />
            <FormTextareaField control={form.control} label="Message (optional)" name="message" rows={3} />
            <Button disabled={form.formState.isSubmitting} type="submit">{`Continue: ${money(priceCents)}`}</Button>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
