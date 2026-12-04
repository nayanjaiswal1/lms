"use client";

import { useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { Loader2, ShieldCheck } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@/components/ui/form";
import { FormInputField } from "@/components/ui/form-input-field";
import { importLeetcodeAction } from "@/app/(app)/settings/integrations/actions";
import { leetcodeImportSchema, syncSummary, type LeetcodeImportInput } from "@/lib/validation/leetcode";

/**
 * One-shot full-history import with the user's LEETCODE_SESSION cookie. The field is a password input,
 * is cleared after every attempt, and the backend uses the value once without storing it.
 */
export function LeetcodeImportForm() {
  const [isPending, startTransition] = useTransition();
  const form = useForm<LeetcodeImportInput>({
    resolver: zodResolver(leetcodeImportSchema),
    defaultValues: { session: "" },
  });

  const onSubmit = form.handleSubmit((values) =>
    startTransition(async () => {
      const result = await importLeetcodeAction(values);
      form.reset({ session: "" });
      if (result.fieldErrors?.session) {
        form.setError("session", { message: result.fieldErrors.session });
        return;
      }
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Couldn't import from LeetCode.");
        return;
      }
      toast.success(`Imported @${result.data.account.username}'s history. ${syncSummary(result.data)}`);
    }),
  );

  return (
    <div className="space-y-4">
      <ol className="list-decimal space-y-1 pl-5 text-sm text-muted-foreground">
        <li>Sign in at leetcode.com in this browser.</li>
        <li>Open developer tools → Application (Storage in Firefox) → Cookies → https://leetcode.com.</li>
        <li>Copy the value of <code>LEETCODE_SESSION</code> and paste it below.</li>
      </ol>
      <p className="flex items-start gap-2 rounded-md bg-muted p-3 text-xs text-muted-foreground">
        <ShieldCheck aria-hidden className="mt-0.5 h-4 w-4 flex-shrink-0 text-success" />
        The cookie is sent to leetcode.com once to read your solved list, then discarded. MindForge never
        stores or logs it. It signs you in to LeetCode, so never share it anywhere else; signing out of
        LeetCode afterwards invalidates it.
      </p>
      <Form {...form}>
        <form noValidate className="form-stack" onSubmit={onSubmit}>
          <FormInputField
            autoComplete="off"
            control={form.control}
            disabled={isPending}
            label="LEETCODE_SESSION cookie"
            name="session"
            placeholder="eyJ0eXAiOiJKV1Qi…"
            spellCheck={false}
            type="password"
          />
          <Button className="touch-target self-start" disabled={isPending} type="submit" variant="outline">
            {isPending && <Loader2 aria-hidden className="animate-spin" />}
            {isPending ? "Importing…" : "Import full history"}
          </Button>
        </form>
      </Form>
    </div>
  );
}
