"use client";

import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Wallet } from "lucide-react";
import { formatMoney, toMajorUnits, toMinorUnits } from "@nayanjaiswal1/kit/lib/money";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useCurrency } from "@nayanjaiswal1/kit/ui/currency-context";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@nayanjaiswal1/kit/ui/dialog";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import type { CreditPack } from "@/lib/server/sessions";
import { recordPaymentAction } from "@/lib/tutor/actions";

const schema = z.object({
  amount: z.coerce.number().positive("Enter the money you received"),
  credits: z.coerce.number().int("Use a whole number").min(1, "Enter at least 1 class").max(1000),
  note: z.string().max(500),
});
type FormInput = z.input<typeof schema>;
type FormData = z.output<typeof schema>;

interface PaymentDialogProps {
  studentId: string;
  studentName: string;
  packs: CreditPack[];
}

export function PaymentDialog({ studentId, studentName, packs }: PaymentDialogProps) {
  const [open, setOpen] = useState(false);
  const currency = useCurrency();
  const form = useForm<FormInput, unknown, FormData>({ resolver: zodResolver(schema), defaultValues: { amount: "", credits: 1, note: "" } });

  const onSubmit = form.handleSubmit(async (v) => {
    const result = await recordPaymentAction({ user_id: studentId, credits: v.credits, amount_cents: toMinorUnits(v.amount, currency), note: v.note });
    if (!result.data) {
      toast.error(result.error ?? "Couldn't save the payment.");
      return;
    }
    toast.success(`Payment saved. ${studentName} now has ${result.data.balance} paid ${result.data.balance === 1 ? "class" : "classes"} left.`);
    form.reset();
    setOpen(false);
  });

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button variant="outline"><Wallet aria-hidden className="me-1.5 h-4 w-4" />Record payment</Button>
      </DialogTrigger>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>Record a payment</DialogTitle>
          <DialogDescription>For money {studentName} paid you directly, such as cash, UPI or a bank transfer.</DialogDescription>
        </DialogHeader>
        <Form {...form}>
          <form noValidate className="form-stack" onSubmit={onSubmit}>
            {packs.length > 0 && (
              <div className="flex flex-wrap gap-2">
                {packs.map((p) => (
                  <Button
                    key={p.id}
                    size="sm"
                    type="button"
                    variant="secondary"
                    onClick={() => {
                      form.setValue("amount", toMajorUnits(p.price_cents, p.currency));
                      form.setValue("credits", p.sessions);
                    }}
                  >
                    {p.name} · {formatMoney(p.price_cents, p.currency)}
                  </Button>
                ))}
              </div>
            )}
            <div className="grid gap-4 sm:grid-cols-2">
              <FormInputField control={form.control} label={`Money received (${currency})`} min={0} name="amount" step="any" type="number" />
              <FormInputField control={form.control} label="Classes it pays for" min={1} name="credits" type="number" />
            </div>
            <FormInputField control={form.control} label="Note (optional)" name="note" placeholder="UPI, January classes" />
            <Button disabled={form.formState.isSubmitting} type="submit">{form.formState.isSubmitting ? "Saving…" : "Save payment"}</Button>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
