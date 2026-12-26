"use client";

import * as React from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import Link from "next/link";
import { CalendarPlus } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@nayanjaiswal1/kit/ui/dialog";
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from "@nayanjaiswal1/kit/ui/form";
import { FormInputField } from "@nayanjaiswal1/kit/ui/form-input-field";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import ROUTES from "@/lib/routes";
import { useIsTutorOrg } from "@/lib/terminology-context";
import {
  bookGroupSessionAction,
  bookSessionAction,
  type Slot,
} from "@/lib/server/sessions";
import { SlotPicker } from "./slot-picker";

const BookSchema = z.object({
  title: z.string().max(200, "Keep the title under 200 characters.").optional(),
  agenda: z.string().max(2000, "Keep the agenda under 2000 characters.").optional(),
});
type BookFormData = z.infer<typeof BookSchema>;

interface BookSessionDialogProps {
  mentorId?: string;
  mentorName?: string;
  requireCredits: boolean;
  balance: number;
  studentId?: string;
  groupId?: string;
  mentors?: { value: string; label: string }[];
  triggerLabel?: string;
  className?: string;
}

interface Selection {
  mentorId: string;
  slot: Slot | null;
}

export function BookSessionDialog({
  mentorId,
  mentorName,
  requireCredits,
  balance,
  studentId,
  groupId,
  mentors,
  triggerLabel = "Book a session",
  className,
}: BookSessionDialogProps) {
  const router = useRouter();
  const tutor = useIsTutorOrg();

  const [open, setOpen] = React.useState(false);
  const [pick, setPick] = React.useState<Selection>({
    mentorId: mentorId ?? mentors?.[0]?.value ?? "",
    slot: null,
  });

  const form = useForm<BookFormData>({
    resolver: zodResolver(BookSchema),
    defaultValues: { title: "", agenda: "" },
  });

  async function onSubmit(data: BookFormData) {
    if (!pick.slot) {
      toast.error("Pick a time first.");
      return;
    }
    const slotPayload = {
      starts_at: pick.slot.starts_at,
      ends_at: pick.slot.ends_at,
      title: data.title || (tutor ? "Class" : undefined),
      agenda: data.agenda || undefined,
    };
    const result = groupId
      ? await bookGroupSessionAction(groupId, { mentor_id: pick.mentorId, ...slotPayload })
      : await bookSessionAction({ mentor_id: pick.mentorId, student_id: studentId, ...slotPayload });

    if (!result.ok) {
      const message = result.error ?? "Could not book the session.";
      if (/credit/i.test(message)) {
        toast.error(message, {
          action: { label: "Buy credits", onClick: () => router.push(ROUTES.SESSION_CREDITS) },
        });
      } else {
        toast.error(message);
      }
      return;
    }

    const bookedWith = mentors?.find((m) => m.value === pick.mentorId)?.label ?? mentorName;
    toast.success(groupId ? "Session scheduled for the whole group." : `Session booked with ${bookedWith}.`);
    form.reset({ title: "", agenda: "" });
    setPick((p) => ({ ...p, slot: null }));
    setOpen(false);
  }

  if (!groupId && requireCredits && balance <= 0) {
    return (
      <Button asChild className={className} size="default">
        <Link href={ROUTES.SESSION_CREDITS}>Buy credits to book a session</Link>
      </Button>
    );
  }

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button className={className} size="default">
          <CalendarPlus aria-hidden className="me-1.5 h-4 w-4" />
          {triggerLabel}
        </Button>
      </DialogTrigger>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>
            {groupId ? "Schedule a session for this group" : `Book a ${tutor ? "class" : "session"} with ${mentorName}`}
          </DialogTitle>
          <DialogDescription>
            {groupId
              ? "Every member of the group is invited and the session lands on their calendar. Pick a day, then an open slot."
              : "Pick a day, then an open time slot."}
          </DialogDescription>
        </DialogHeader>

        {mentors && mentors.length > 0 && (
          <div className="flex flex-col gap-2">
            <Label htmlFor="group-session-mentor">Mentor</Label>
            <Select
              value={pick.mentorId}
              onValueChange={(next) => setPick({ mentorId: next, slot: null })}
            >
              <SelectTrigger id="group-session-mentor">
                <SelectValue placeholder="Choose a mentor" />
              </SelectTrigger>
              <SelectContent>
                {mentors.map((m) => (
                  <SelectItem key={m.value} value={m.value}>
                    {m.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        )}

        <SlotPicker mentorId={pick.mentorId} onSelect={(slot) => setPick((p) => ({ ...p, slot }))} />

        <Form {...form}>
          <form className="form-stack" onSubmit={form.handleSubmit(onSubmit)}>
            <FormInputField control={form.control} label="Title (optional)" name="title" placeholder={tutor ? "Class" : "Mentor session"} />
            <FormField
              control={form.control}
              name="agenda"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Agenda (optional)</FormLabel>
                  <FormControl>
                    <Textarea placeholder="What do you want to cover?" rows={3} {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <DialogFooter>
              <Button
                disabled={form.formState.isSubmitting || !pick.slot || !pick.mentorId}
                type="submit"
              >
                {form.formState.isSubmitting ? "Booking…" : groupId ? "Schedule session" : "Book session"}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
