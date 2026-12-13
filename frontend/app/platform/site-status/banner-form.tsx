"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Form, FormField, FormItem, FormMessage } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { Segmented } from "@nayanjaiswal1/kit/ui/segmented";
import { FormSwitchField } from "@nayanjaiswal1/kit/ui/form-switch-field";
import { FormTextareaField } from "@nayanjaiswal1/kit/ui/form-textarea-field";
import { BANNER_MESSAGE_MAX, BANNER_SEVERITY_OPTIONS, type AdminBanner } from "@/lib/site-status";
import { clearSiteBannerAction, saveSiteBannerAction } from "./actions";

const Schema = z
  .object({
    message: z.string().trim().min(1, "Required").max(BANNER_MESSAGE_MAX),
    severity: z.enum(["info", "warn", "critical"]),
    starts_at: z.string(),
    ends_at: z.string(),
    dismissible: z.boolean(),
  })
  .refine((v) => !v.starts_at || !v.ends_at || new Date(v.ends_at) > new Date(v.starts_at), {
    path: ["ends_at"],
    message: "Must be after the start time",
  });
type FormData = z.infer<typeof Schema>;

const EMPTY: FormData = { message: "", severity: "info", starts_at: "", ends_at: "", dismissible: true };

function isoToLocalInput(iso: string | null): string {
  if (!iso) return "";
  const d = new Date(iso);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function toFormValues(b: AdminBanner | null): FormData {
  if (!b) return EMPTY;
  return { ...b, starts_at: isoToLocalInput(b.starts_at), ends_at: isoToLocalInput(b.ends_at) };
}

function toPayload(v: FormData): AdminBanner {
  return {
    ...v,
    starts_at: v.starts_at ? new Date(v.starts_at).toISOString() : null,
    ends_at: v.ends_at ? new Date(v.ends_at).toISOString() : null,
  };
}

interface BannerFormProps {
  banner: AdminBanner | null;
}

export function BannerForm({ banner }: BannerFormProps) {
  const form = useForm<FormData>({ resolver: zodResolver(Schema), defaultValues: toFormValues(banner) });

  const onSubmit = async (data: FormData) => {
    const result = await saveSiteBannerAction(toPayload(data));
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success("Banner saved.");
  };

  const onClear = async () => {
    const result = await clearSiteBannerAction();
    if (result.error) {
      toast.error(result.error);
      return;
    }
    form.reset(EMPTY);
    toast.success("Banner removed.");
  };

  return (
    <div className="card-base p-5">
      <h2 className="section-title">Site banner</h2>
      <p className="mt-1 text-sm text-muted-foreground">
        Shown above every page, signed in or not, while it is inside its window. Saving it again shows it to people who dismissed it.
      </p>
      <Form {...form}>
        <form className="form-stack mt-4" onSubmit={form.handleSubmit(onSubmit)}>
          <FormTextareaField control={form.control} label="Message" maxLength={BANNER_MESSAGE_MAX} name="message" rows={3} />
          <FormField
            control={form.control}
            name="severity"
            render={({ field }) => (
              <FormItem>
                <p className="text-sm font-medium">Severity</p>
                <Segmented ariaLabel="Severity" options={BANNER_SEVERITY_OPTIONS} showLabels value={field.value} onChange={field.onChange} />
                <FormMessage />
              </FormItem>
            )}
          />
          <div className="grid gap-4 sm:grid-cols-2">
            <FormInputField control={form.control} description="Empty: shown right away." label="Starts" name="starts_at" type="datetime-local" />
            <FormInputField control={form.control} description="Empty: stays until you remove it." label="Ends" name="ends_at" type="datetime-local" />
          </div>
          <FormSwitchField control={form.control} description="Off keeps it on screen until the end time." label="Visitors can dismiss it" name="dismissible" />
          <div className="flex flex-wrap gap-2">
            <Button disabled={form.formState.isSubmitting} type="submit">
              {form.formState.isSubmitting ? "Saving…" : "Save banner"}
            </Button>
            {banner && (
              <Button disabled={form.formState.isSubmitting} type="button" variant="outline" onClick={onClear}>
                Remove banner
              </Button>
            )}
          </div>
        </form>
      </Form>
    </div>
  );
}
