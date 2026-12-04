"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { SUPPORT_STATUS_OPTIONS } from "@/lib/constants";
import type { TicketStatus } from "@/lib/constants";
import { updateSupportTicketStatusAction } from "@/lib/tickets/actions";

interface TicketStatusSelectProps {
  ticketId: string;
  status: TicketStatus;
}

export function TicketStatusSelect({ ticketId, status }: TicketStatusSelectProps) {
  const [pending, setPending] = useState(false);

  async function handleChange(next: string) {
    setPending(true);
    const result = await updateSupportTicketStatusAction(ticketId, next as TicketStatus);
    setPending(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
  }

  return (
    <Select disabled={pending} value={status} onValueChange={handleChange}>
      <SelectTrigger aria-label="Ticket status" className="w-full sm:w-40">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {SUPPORT_STATUS_OPTIONS.map((opt) => (
          <SelectItem key={opt.value} value={opt.value}>{opt.label}</SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
