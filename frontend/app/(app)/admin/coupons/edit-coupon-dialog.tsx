"use client";

import { useState } from "react";
import { parseAsString, useQueryState } from "nuqs";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@nayanjaiswal1/kit/ui/dialog";
import { Form, FormItem } from "@nayanjaiswal1/kit/ui/form";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { MultiSelectDropdown } from "@nayanjaiswal1/kit/ui/multi-select-dropdown";
import type { ChecklistOption } from "@nayanjaiswal1/kit/ui/checklist-grid";
import type { Coupon } from "@/lib/server/coupons";
import { useCurrency, useMoney } from "@nayanjaiswal1/kit/ui/currency-context";
import { toMajorUnits, toMinorUnits } from "@nayanjaiswal1/kit/lib/money";
import { updateCouponAction } from "./actions";
import { couponLimitsShape, limitsFromCoupon, limitsToPayload } from "./coupon-limits";

const Schema = z.object({
  description: z.string().max(255).optional(),
  max_discount: z.coerce.number().positive().optional(),
  max_redemptions: z.coerce.number().int().positive().optional(),
  ...couponLimitsShape,
});
type FormInput = z.input<typeof Schema>;
type FormData = z.output<typeof Schema>;

interface EditCouponDialogProps {
  coupon: Coupon;
  courseOptions: ChecklistOption[];
}

export function EditCouponDialog({ coupon, courseOptions }: EditCouponDialogProps) {
  const [openId, setOpenId] = useQueryState("edit-coupon", parseAsString);
  const isOpen = openId === coupon.id;
  const [courseIDs, setCourseIDs] = useState<Set<string>>(new Set(coupon.course_ids));
  const currency = useCurrency();
  const money = useMoney();

  const maxDiscount = coupon.max_discount_cents ? toMajorUnits(coupon.max_discount_cents, currency) : undefined;

  const form = useForm<FormInput, unknown, FormData>({
    resolver: zodResolver(Schema),
    defaultValues: {
      description: coupon.description,
      max_discount: maxDiscount,
      max_redemptions: coupon.max_redemptions,
      ...limitsFromCoupon(coupon, currency),
    },
  });

  const onSubmit = async (data: FormData) => {
    const res = await updateCouponAction(coupon.id, {
      description: data.description?.trim() ?? "",
      is_active: coupon.is_active,
      expires_at: coupon.expires_at,
      max_discount_cents:
        coupon.discount_type === "percent" && data.max_discount ? toMinorUnits(data.max_discount, currency) : undefined,
      max_redemptions: data.max_redemptions,
      ...limitsToPayload(data, currency),
      course_ids: Array.from(courseIDs),
    });
    if (res.error) {
      toast.error(res.error);
      return;
    }
    toast.success("Coupon updated.");
    void setOpenId(null);
  };

  return (
    <Dialog
      open={isOpen}
      onOpenChange={(next) => {
        if (!next) {
          void setOpenId(null);
          return;
        }
        form.reset({
          description: coupon.description,
          max_discount: maxDiscount,
          max_redemptions: coupon.max_redemptions,
          ...limitsFromCoupon(coupon, currency),
        });
        setCourseIDs(new Set(coupon.course_ids));
        void setOpenId(coupon.id);
      }}
    >
      <DialogTrigger asChild>
        <Button size="sm" variant="outline">
          Edit
        </Button>
      </DialogTrigger>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>Edit {coupon.code}</DialogTitle>
        </DialogHeader>
        <Form {...form}>
          <form className="form-stack" onSubmit={form.handleSubmit(onSubmit)}>
            <FormInputField
              control={form.control}
              label="Description (optional)"
              name="description"
              placeholder="What is this coupon for?"
            />
            {coupon.discount_type === "percent" && (
              <FormInputField
                control={form.control}
                label={`Max discount cap (${currency}, optional)`}
                name="max_discount"
                placeholder={`e.g. 200 caps it at ${money(toMinorUnits(200, currency))} off`}
                step="any"
                type="number"
              />
            )}
            <FormInputField
              control={form.control}
              label="Max redemptions (optional)"
              name="max_redemptions"
              placeholder="Leave blank for unlimited"
              type="number"
            />
            <FormInputField
              control={form.control}
              label={`Minimum purchase (${currency}, optional)`}
              name="min_purchase"
              placeholder="Leave blank for no minimum"
              step="any"
              type="number"
            />
            <FormInputField
              control={form.control}
              label="Uses per learner"
              name="max_per_user"
              type="number"
            />
            <FormItem>
              <Label>Courses (optional)</Label>
              <MultiSelectDropdown
                options={courseOptions}
                placeholder={courseOptions.length ? "Search courses…" : "No paid courses yet"}
                selected={courseIDs}
                onToggle={(id) =>
                  setCourseIDs((prev) => {
                    const next = new Set(prev);
                    if (next.has(id)) next.delete(id);
                    else next.add(id);
                    return next;
                  })
                }
              />
              <p className="text-xs text-muted-foreground">Leave empty to apply to any paid course in the org.</p>
            </FormItem>
            <Button disabled={form.formState.isSubmitting} type="submit">
              {form.formState.isSubmitting ? "Saving…" : "Save changes"}
            </Button>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
