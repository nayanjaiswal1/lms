"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { createGroupAction, updateGroupAction } from "@/app/(app)/groups/actions";
import type { Group, OrgMemberSummary } from "@/lib/server/groups";

const NONE = "__none__";

function isoToLocalInput(iso: string | null): string {
  if (!iso) return "";
  const d = new Date(iso);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function localInputToIso(value: string | undefined): string | null {
  return value ? new Date(value).toISOString() : null;
}

function trimmedOrNull(value: string | undefined): string | null {
  const v = value?.trim();
  return v ? v : null;
}

const Schema = z
  .object({
    name: z.string().min(2, "Name is too short."),
    description: z.string().optional(),
    level_label: z.string().optional(),
    parent_id: z.string().optional(),
    mentor_id: z.string().optional(),
    starts_at: z.string().optional(),
    ends_at: z.string().optional(),
    max_members: z.string().regex(/^\d*$/, "Whole number only.").refine((v) => v === "" || Number(v) >= 1, "At least 1, or empty for no limit."),
  })
  .refine((v) => !v.starts_at || !v.ends_at || v.ends_at > v.starts_at, {
    message: "End date must be after the start date.",
    path: ["ends_at"],
  });
type FormValues = z.infer<typeof Schema>;

interface GroupFormProps {
  groups: Group[];
  orgMembers?: OrgMemberSummary[];
  presetParentId?: string;
  onDone: () => void;
  editingGroup?: Group;
}

export function GroupForm({ groups, orgMembers = [], presetParentId, onDone, editingGroup }: GroupFormProps) {
  const form = useForm<FormValues>({
    resolver: zodResolver(Schema),
    defaultValues: {
      name: editingGroup?.name ?? "",
      description: editingGroup?.description ?? "",
      level_label: editingGroup?.level_label ?? "",
      parent_id: presetParentId ?? NONE,
      mentor_id: NONE,
      starts_at: isoToLocalInput(editingGroup?.starts_at ?? null),
      ends_at: isoToLocalInput(editingGroup?.ends_at ?? null),
      max_members: editingGroup?.max_members ? String(editingGroup.max_members) : "",
    },
  });

  const onSubmit = async (data: FormValues) => {
    const common = {
      name: data.name,
      description: trimmedOrNull(data.description),
      level_label: trimmedOrNull(data.level_label),
      starts_at: localInputToIso(data.starts_at),
      ends_at: localInputToIso(data.ends_at),
      max_members: data.max_members ? Number(data.max_members) : null,
    };
    const res = editingGroup
      ? await updateGroupAction(editingGroup.id, common)
      : await createGroupAction({
          ...common,
          parent_id: data.parent_id && data.parent_id !== NONE ? data.parent_id : null,
          mentor_id: data.mentor_id && data.mentor_id !== NONE ? data.mentor_id : null,
        });
    if (res.error) {
      toast.error(res.error);
      return;
    }
    toast.success(editingGroup ? "Group updated." : "Group created.");
    form.reset();
    onDone();
  };

  return (
    <Form {...form}>
      <form className="form-stack" onSubmit={form.handleSubmit(onSubmit)}>
        <FormInputField control={form.control} label="Name" name="name" placeholder="Class 10" />
        <FormInputField
          control={form.control}
          description="Free text, e.g. Class, Section, Program. Shown next to the name."
          label="Level label (optional)"
          name="level_label"
          placeholder="Class"
        />
        <FormField
          control={form.control}
          name="description"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Description</FormLabel>
              <FormControl>
                <Textarea placeholder="Optional…" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        {!editingGroup && (
          <>
            <OptionSelect
              control={form.control}
              label="Parent group"
              name="parent_id"
              noneLabel="— Top level —"
              options={groups.map((g) => ({ value: g.id, label: g.name }))}
            />
            <OptionSelect
              control={form.control}
              label="Mentor"
              name="mentor_id"
              noneLabel="— None —"
              options={orgMembers.map((m) => ({ value: m.user_id, label: `${m.name} (${m.email})` }))}
            />
          </>
        )}
        <FormInputField
          control={form.control}
          description="Students past this join a waitlist and get a seat, first come first served, when one frees up."
          inputMode="numeric"
          label="Student capacity (optional)"
          name="max_members"
          placeholder="No limit"
        />
        <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
          <FormField
            control={form.control}
            name="starts_at"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Starts</FormLabel>
                <FormControl>
                  <Input type="datetime-local" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name="ends_at"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Ends</FormLabel>
                <FormControl>
                  <Input type="datetime-local" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        </div>
        <Button disabled={form.formState.isSubmitting} type="submit">
          {form.formState.isSubmitting ? "Saving…" : editingGroup ? "Save changes" : "Create group"}
        </Button>
      </form>
    </Form>
  );
}

interface OptionSelectProps {
  control: ReturnType<typeof useForm<FormValues>>["control"];
  name: "parent_id" | "mentor_id";
  label: string;
  noneLabel: string;
  options: { value: string; label: string }[];
}

function OptionSelect({ control, name, label, noneLabel, options }: OptionSelectProps) {
  return (
    <FormField
      control={control}
      name={name}
      render={({ field }) => (
        <FormItem>
          <FormLabel>{label}</FormLabel>
          <Select value={field.value || NONE} onValueChange={field.onChange}>
            <FormControl>
              <SelectTrigger>
                <SelectValue placeholder={noneLabel} />
              </SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem value={NONE}>{noneLabel}</SelectItem>
              {options.map((o) => (
                <SelectItem key={o.value} value={o.value}>
                  {o.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <FormMessage />
        </FormItem>
      )}
    />
  );
}
