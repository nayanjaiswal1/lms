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
import { Button } from "@/components/ui/button";
import { Form } from "@/components/ui/form";
import { FormInputField } from "@/components/ui/form-input-field";
import { setPlatformStaffRoleAction } from "./actions";

const addStaffSchema = z.object({ userId: z.string().trim().uuid("Enter the person's user ID (a UUID).") });
type AddStaffInput = z.infer<typeof addStaffSchema>;

/** Promotes an existing account to platform staff, after a confirmation. */
export function AddStaffForm() {
  const [pendingId, setPendingId] = useState<string | null>(null);
  const [isPending, startTransition] = useTransition();
  const form = useForm<AddStaffInput>({
    resolver: zodResolver(addStaffSchema),
    defaultValues: { userId: "" },
    mode: "onTouched",
  });

  function promote() {
    const userId = pendingId;
    if (!userId) return;
    startTransition(async () => {
      const result = await setPlatformStaffRoleAction(userId, "platform_admin");
      if (result.ok) {
        toast.success("Added to platform staff.");
        form.reset();
      } else {
        toast.error(result.error ?? "Couldn't add this person to staff.");
      }
      setPendingId(null);
    });
  }

  return (
    <>
      <Form {...form}>
        <form
          noValidate
          className="card-base flex flex-col gap-3 p-5 sm:flex-row sm:items-end"
          onSubmit={form.handleSubmit((v) => setPendingId(v.userId))}
        >
          <div className="min-w-0 flex-1">
            <FormInputField
              control={form.control}
              description="The account must already exist. Copy the ID from the person's user profile."
              label="User ID"
              name="userId"
              placeholder="00000000-0000-0000-0000-000000000000"
              spellCheck={false}
            />
          </div>
          <Button disabled={isPending} type="submit">
            Add to staff
          </Button>
        </form>
      </Form>

      <AlertDialog open={pendingId !== null} onOpenChange={(open) => !open && setPendingId(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Give this account platform staff access?</AlertDialogTitle>
            <AlertDialogDescription>
              Staff can approve or reject organisation change requests and manage access requests, pricing and features across every organisation.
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
