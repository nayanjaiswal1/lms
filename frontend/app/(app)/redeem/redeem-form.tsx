"use client";

import { formString } from "@nayanjaiswal1/kit/lib/form-data";
import { useRouter } from "next/navigation";
import { useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { redeemGiftAction } from "@/lib/billing/actions";
import ROUTES from "@/lib/routes";

export function RedeemForm({ code }: { code: string }) {
  const router = useRouter();
  const [pending, start] = useTransition();
  const submit = (data: FormData) =>
    start(async () => {
      const result = await redeemGiftAction(formString(data, "code"));
      if (result.error || !result.data) {
        toast.error(result.error ?? "Couldn't use this code.");
        return;
      }
      toast.success("The course is yours");
      router.push(ROUTES.course(result.data.course_slug));
    });
  return (
    <form action={submit} className="card-base form-stack mt-6 p-5">
      <Label htmlFor="gift-code">Gift code</Label>
      <Input required autoCapitalize="characters" autoComplete="off" defaultValue={code} id="gift-code" maxLength={32} name="code" spellCheck={false} />
      <Button className="self-start" disabled={pending} type="submit">{pending ? "Checking…" : "Get the course"}</Button>
    </form>
  );
}
