"use client";

import { useTransition } from "react";
import { useRouter } from "next/navigation";
import { Trash2 } from "lucide-react";
import { toast } from "sonner";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@nayanjaiswal1/kit/ui/alert-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { ActionResult } from "@/lib/server/api";

interface DeleteWithConfirmProps {
  action: () => Promise<ActionResult>;
  title: string;
  description: string;
  successMessage: string;
  redirectTo?: string;
  label?: string;
  iconOnly?: boolean;
}

export function DeleteWithConfirm({ action, title, description, successMessage, redirectTo, label = "Delete", iconOnly = false }: DeleteWithConfirmProps) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();

  function confirm() {
    startTransition(async () => {
      let result: ActionResult;
      try {
        result = await action();
      } catch {
        toast.error("Couldn't delete it. Please try again.");
        return;
      }
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't delete it. Please try again.");
        return;
      }
      toast.success(successMessage);
      if (redirectTo) router.push(redirectTo);
      else router.refresh();
    });
  }

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button aria-label={iconOnly ? label : undefined} disabled={pending} size={iconOnly ? "icon" : "sm"} variant="ghost">
          <Trash2 aria-hidden className="h-4 w-4" />
          {!iconOnly && label}
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{description}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Keep it</AlertDialogCancel>
          <AlertDialogAction onClick={confirm}>{label}</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
