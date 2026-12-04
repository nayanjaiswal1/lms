import type { ComponentProps } from "react";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { PATH_ITEM_LIMITS, PATH_PLAN_COPY } from "@/lib/constants";
import type { FieldErrors, ItemFormValues } from "@/lib/paths/plan";
import { cn } from "@/lib/utils";

interface ItemFieldProps extends ComponentProps<typeof Input> {
  id: string;
  label: string;
  error?: string;
}

/** A labelled input with its error under it; the error is announced and tied to the input. */
export function ItemField({ id, label, error, className, ...input }: ItemFieldProps) {
  return (
    <div className={cn("flex min-w-0 flex-col gap-1", className)}>
      <Label className="text-xs text-muted-foreground" htmlFor={id}>
        {label}
      </Label>
      <Input aria-describedby={error ? `${id}-error` : undefined} aria-invalid={error ? true : undefined} id={id} {...input} />
      {error && (
        <p className="text-xs text-destructive" id={`${id}-error`} role="alert">
          {error}
        </p>
      )}
    </div>
  );
}

interface ItemSelectProps {
  id: string;
  name: string;
  label: string;
  options: readonly { label: string; value: string }[];
  defaultValue?: string | null;
  disabled?: boolean;
}

/** A labelled select that submits with the form; "None" (no value) is always offered. */
export function ItemSelect({ id, name, label, options, defaultValue, disabled }: ItemSelectProps) {
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <Label className="text-xs text-muted-foreground" htmlFor={id}>
        {label}
      </Label>
      <Select defaultValue={defaultValue ?? NONE} disabled={disabled} name={name}>
        <SelectTrigger id={id}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={NONE}>{PATH_PLAN_COPY.noneOption}</SelectItem>
          {options.map((o) => (
            <SelectItem key={o.value} value={o.value}>
              {o.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}

const NONE = "none";

interface PlanFieldsProps {
  idPrefix: string;
  disabled?: boolean;
  errors?: FieldErrors;
  /** The item's current values (edit); `day_offset` is shown 1-based. */
  defaults?: Partial<Pick<ItemFormValues, "day_offset" | "cue_text" | "estimated_minutes">>;
}

/** Day, cue and minutes: the optional planning fields of a path item. */
export function PlanFields({ idPrefix, disabled, errors, defaults }: PlanFieldsProps) {
  return (
    <div className="grid grid-cols-2 gap-2 sm:grid-cols-[6rem_1fr_6rem]">
      <ItemField
        defaultValue={typeof defaults?.day_offset === "number" ? defaults.day_offset + 1 : undefined}
        disabled={disabled}
        error={errors?.day_offset}
        id={`${idPrefix}-day`}
        inputMode="numeric"
        label={PATH_PLAN_COPY.day}
        max={PATH_ITEM_LIMITS.dayOffsetMax + 1}
        min={1}
        name="day"
        type="number"
      />
      <ItemField
        className="order-last col-span-2 sm:order-none sm:col-span-1"
        defaultValue={defaults?.cue_text ?? undefined}
        disabled={disabled}
        error={errors?.cue_text}
        id={`${idPrefix}-cue`}
        label={PATH_PLAN_COPY.cue}
        maxLength={PATH_ITEM_LIMITS.cueMax}
        name="cue_text"
        placeholder={`${PATH_PLAN_COPY.cuePlaceholder}…`}
      />
      <ItemField
        defaultValue={defaults?.estimated_minutes ?? undefined}
        disabled={disabled}
        error={errors?.estimated_minutes}
        id={`${idPrefix}-minutes`}
        inputMode="numeric"
        label={PATH_PLAN_COPY.minutes}
        max={PATH_ITEM_LIMITS.minutesMax}
        min={1}
        name="estimated_minutes"
        type="number"
      />
    </div>
  );
}
