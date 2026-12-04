"use client";

import { useState, useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { z } from "zod";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@/components/ui/form";
import { FormInputField } from "@/components/ui/form-input-field";
import { lookupStaffCandidateAction, setPlatformStaffRoleAction, type StaffCandidate } from "./staff-actions";

const addStaffSchema = z.object({ email: z.string().trim().email("Enter the person's email address.") });
type AddStaffInput = z.infer<typeof addStaffSchema>;

/** Promotes an existing account to platform staff, after a confirmation. */
export function AddStaffForm() {
  const [candidate, setCandidate] = useState<StaffCandidate | null>(null);
  const [isPending, startTransition] = useTransition();
  const form = useForm<AddStaffInput>({
    resolver: zodResolver(addStaffSchema),
    defaultValues: { email: "" },
    mode: "onTouched",
  });

  function lookup({ email }: AddStaffInput) {
    startTransition(async () => {
      const result = await lookupStaffCandidateAction(email);
      if (!result.ok || !result.data) {
        form.setError("email", { message: result.fieldErrors?.email ?? result.error ?? "No account with that email." });
        return;
      }
      if (result.data.platform_role !== "user") {
        form.setError("email", { message: "That person is already platform staff." });
        return;
      }
      setCandidate(result.data);
    });
  }

  function promote() {
    const target = candidate;
    if (!target) return;
    startTransition(async () => {
      const result = await setPlatformStaffRoleAction(target.id, "platform_admin");
      if (result.ok) {
        toast.success("Added to platform staff.");
        form.reset();
      } else {
        toast.error(result.error ?? "Couldn't add this person to staff.");
      }
      setCandidate(null);
    });
  }

  return (
    <>
      <Form {...form}>
        <form
          noValidate
          className="card-base flex flex-col gap-3 p-5 sm:flex-row sm:items-end"
          onSubmit={form.handleSubmit(lookup)}
        >
          <div className="min-w-0 flex-1">
            <FormInputField
              control={form.control}
              description="The account must already exist and have a verified email."
              label="Email"
              name="email"
              placeholder="name@example.com"
              spellCheck={false}
              type="email"
            />
          </div>
          <Button disabled={isPending} type="submit">
            Find person
          </Button>
        </form>
      </Form>

      <AlertDialog open={candidate !== null} onOpenChange={(open) => !open && setCandidate(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Give {candidate?.name} platform staff access?</AlertDialogTitle>
            <AlertDialogDescription>
              {candidate?.email}. Staff can approve or reject organisation change requests and manage access requests, pricing and features across every organisation.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction onClick={promote}>Add to staff</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
