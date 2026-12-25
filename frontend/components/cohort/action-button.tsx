"use client";

import { useTransition, type ComponentProps } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { ActionResult } from "@/lib/server/api";

interface ActionButtonProps extends Omit<ComponentProps<typeof Button>, "onClick" | "action"> {
  run: () => Promise<ActionResult<unknown>>;
  success?: string;
}

export function ActionButton({ run, success, children, disabled, ...props }: ActionButtonProps) {
  const [pending, startTransition] = useTransition();
  return (
    <Button
      type="button"
      {...props}
      disabled={disabled || pending}
      onClick={() =>
        startTransition(async () => {
          const result = await run();
          if (result.error) toast.error(result.error);
          else if (success) toast.success(success);
        })
      }
    >
      {children}
    </Button>
  );
}
