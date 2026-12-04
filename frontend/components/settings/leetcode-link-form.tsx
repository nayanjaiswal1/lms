"use client";

import { useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { Loader2 } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@/components/ui/form";
import { FormInputField } from "@/components/ui/form-input-field";
import { linkLeetcodeAction } from "@/app/(app)/settings/integrations/actions";
import { leetcodeLinkSchema, syncSummary, type LeetcodeLinkInput } from "@/lib/validation/leetcode";

interface LeetcodeLinkFormProps {
  /** The linked username when changing it; empty when linking for the first time. */
  defaultUsername?: string;
  onDone?: () => void;
}

/** Links a LeetCode username and imports its recent solves. */
export function LeetcodeLinkForm({ defaultUsername = "", onDone }: LeetcodeLinkFormProps) {
  const [isPending, startTransition] = useTransition();
  const form = useForm<LeetcodeLinkInput>({
    resolver: zodResolver(leetcodeLinkSchema),
    defaultValues: { username: defaultUsername },
  });

  const onSubmit = form.handleSubmit((values) =>
    startTransition(async () => {
      const result = await linkLeetcodeAction(values);
      if (result.fieldErrors?.username) {
        form.setError("username", { message: result.fieldErrors.username });
        return;
      }
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Couldn't link LeetCode.");
        return;
      }
      toast.success(`Linked @${result.data.account.username}. ${syncSummary(result.data)}`);
      onDone?.();
    }),
  );

  return (
    <Form {...form}>
      <form noValidate className="flex flex-col gap-3 sm:flex-row sm:items-start" onSubmit={onSubmit}>
        <div className="min-w-0 flex-1">
          <FormInputField
            autoCapitalize="none"
            autoComplete="off"
            control={form.control}
            description="Your public profile name, as in leetcode.com/u/<username>."
            disabled={isPending}
            label="LeetCode username"
            name="username"
            placeholder="your-username"
            spellCheck={false}
          />
        </div>
        <Button className="touch-target sm:mt-6" disabled={isPending} type="submit">
          {isPending && <Loader2 aria-hidden className="animate-spin" />}
          {isPending ? "Linking…" : "Link and sync"}
        </Button>
      </form>
    </Form>
  );
}
