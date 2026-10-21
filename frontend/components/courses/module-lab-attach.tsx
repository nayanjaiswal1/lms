"use client";

import { useTransition } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { setNotesModuleLabAction } from "@/lib/courses/actions";

const NO_LAB = "none";

interface ModuleLabAttachProps {
  moduleId: string;
  currentLabId: string | null;
  options: { label: string; value: string }[];
}

/** Picks the lab a notes lesson launches — via a `[[lab]]` marker in its body,
 * or the right-rail Launch Lab card when the body has no marker. */
export function ModuleLabAttach({ moduleId, currentLabId, options }: ModuleLabAttachProps) {
  const router = useRouter();
  const [isPending, startTransition] = useTransition();

  function handleChange(value: string) {
    startTransition(async () => {
      const result = await setNotesModuleLabAction(moduleId, value === NO_LAB ? null : value);
      if (!result.ok) {
        toast.error(result.error ?? "Failed to attach lab.");
        return;
      }
      router.refresh();
    });
  }

  return (
    <Select disabled={isPending} value={currentLabId ?? NO_LAB} onValueChange={handleChange}>
      <SelectTrigger aria-label="Attached lab" className="h-8 w-full text-xs sm:w-48">
        <SelectValue placeholder="No lab" />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value={NO_LAB}>No lab</SelectItem>
        {options.map((o) => (
          <SelectItem key={o.value} value={o.value}>
            {o.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
