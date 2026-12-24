"use client";

import { useState, useTransition } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { z } from "zod";

import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form } from "@nayanjaiswal1/kit/ui/form";
import { FormSelectField } from "@nayanjaiswal1/kit/ui/form-select-field";
import { FEATURE_META, type Feature } from "@/lib/features";
import type { FeatureGroup } from "@/lib/feature-groups";
import { setGroupFeatureAction } from "../actions";
import { RolloutForm } from "./rollout-form";

const addFeatureSchema = z.object({ key: z.string().min(1, "Pick a feature.") });
type AddFeatureInput = z.infer<typeof addFeatureSchema>;

interface GroupFeaturesProps {
  group: FeatureGroup;
  available: string[];
  heldElsewhere: string[];
}

interface PendingChange {
  key: string;
  assigned: boolean;
}

const labelOf = (key: string) => FEATURE_META[key as Feature]?.label ?? key;

function consequenceOf({ assigned }: PendingChange, releases: boolean): string {
  if (assigned) return "People outside this feature's groups lose access to it straight away. Their data is kept.";
  if (releases) return "No other group holds it, so it is released to everyone.";
  return "Another group still holds it, so only this group's members are affected.";
}

export function GroupFeatures({ group, available, heldElsewhere }: GroupFeaturesProps) {
  const [change, setChange] = useState<PendingChange | null>(null);
  const [isPending, startTransition] = useTransition();
  const form = useForm<AddFeatureInput>({ resolver: zodResolver(addFeatureSchema), defaultValues: { key: "" } });
  const options = available.filter((key) => !group.features.includes(key)).map((key) => ({ value: key, label: labelOf(key) }));
  const releases = change !== null && !change.assigned && !heldElsewhere.includes(change.key);

  function apply({ key, assigned }: PendingChange) {
    startTransition(async () => {
      const result = await setGroupFeatureAction(group.slug, key, assigned);
      if (result.ok) {
        toast.success(`${labelOf(key)} updated.`);
        form.reset();
      } else {
        toast.error(result.error ?? "Couldn't update this feature.");
      }
      setChange(null);
    });
  }

  return (
    <>
      {group.features.length === 0 ? (
        <p className="mt-2 text-sm text-muted-foreground">No features in preview.</p>
      ) : (
        <ul className="list-stack mt-4">
          {group.features.map((key) => (
            <li className="card-base flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between" key={key}>
              <div className="min-w-0">
                <p className="font-medium text-foreground">{labelOf(key)}</p>
                <p className="text-sm text-muted-foreground">{FEATURE_META[key as Feature]?.description}</p>
              </div>
              <div className="flex shrink-0 items-end gap-2">
                <RolloutForm featureKey={key} featureLabel={labelOf(key)} rolloutPct={group.rollout[key] ?? 0} slug={group.slug} />
                <Button disabled={isPending} size="sm" variant="ghost" onClick={() => setChange({ key, assigned: false })}>
                  Remove
                </Button>
              </div>
            </li>
          ))}
        </ul>
      )}

      {options.length > 0 && (
        <Form {...form}>
          <form
            noValidate
            className="card-base mt-4 flex flex-col gap-3 p-5 sm:flex-row sm:items-end"
            onSubmit={form.handleSubmit(({ key }) => setChange({ key, assigned: true }))}
          >
            <div className="min-w-0 flex-1">
              <FormSelectField control={form.control} label="Feature" name="key" options={options} placeholder="Pick a feature" />
            </div>
            <Button disabled={isPending} type="submit">
              Add to preview
            </Button>
          </form>
        </Form>
      )}

      <ConfirmDialog
        confirmLabel={change?.assigned ? "Add to preview" : "Remove"}
        description={change ? consequenceOf(change, releases) : ""}
        destructive={releases}
        open={change !== null}
        pending={isPending}
        title={change ? `${change.assigned ? "Add" : "Remove"} ${labelOf(change.key)}?` : ""}
        onConfirm={() => change && apply(change)}
        onOpenChange={(open) => !open && setChange(null)}
      />
    </>
  );
}
