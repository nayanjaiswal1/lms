"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@nayanjaiswal1/kit/ui/select";
import { ORG_TYPE_OPTIONS } from "@/lib/constants";
import { updateOrgTypeAction } from "@/app/(app)/org/settings/actions";

interface OrgTypeCardProps {
  orgId: string;
  orgType: string | null;
}

export function OrgTypeCard({ orgId, orgType }: OrgTypeCardProps) {
  const [value, setValue] = useState(orgType ?? "");
  const [isPending, startTransition] = useTransition();

  const onSave = () => {
    if (!value) return;
    startTransition(async () => {
      const res = await updateOrgTypeAction(orgId, value);
      if (res.error) {
        toast.error(res.error);
        return;
      }
      toast.success("Organization type saved.");
    });
  };

  return (
    <div className="card-base p-6">
      <h3 className="text-base font-semibold text-foreground">Organization Type</h3>
      <p className="text-sm text-muted-foreground mt-0.5 mb-4">
        Changes the wording across the app — e.g. &quot;Teacher&quot; and &quot;Class&quot; for a
        school, &quot;Trainer&quot; and &quot;Team&quot; for a company.
      </p>
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
        <div className="flex-1 space-y-1.5">
          <Label htmlFor="org-type">Type</Label>
          <Select value={value || undefined} onValueChange={setValue}>
            <SelectTrigger aria-label="Select organization type" className="w-full sm:w-64" id="org-type">
              <SelectValue placeholder="Select a type…" />
            </SelectTrigger>
            <SelectContent>
              {ORG_TYPE_OPTIONS.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <Button disabled={isPending || !value || value === orgType} type="button" onClick={onSave}>
          {isPending ? "Saving…" : "Save"}
        </Button>
      </div>
    </div>
  );
}
