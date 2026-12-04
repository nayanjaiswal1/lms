"use client";

import { useState } from "react";
import { toast } from "sonner";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { BANNER_MESSAGE_MAX, type Maintenance } from "@/lib/site-status";
import { setMaintenanceAction } from "./actions";

interface MaintenanceCardProps {
  maintenance: Maintenance;
}

/** The read-only switch: while on, everyone but platform staff gets a 503 with this message on any write. */
export function MaintenanceCard({ maintenance }: MaintenanceCardProps) {
  const [message, setMessage] = useState(maintenance.message);
  const [pending, setPending] = useState(false);
  const next = !maintenance.enabled;

  async function apply() {
    setPending(true);
    const result = await setMaintenanceAction({ enabled: next, message });
    setPending(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success(next ? "Maintenance mode is on." : "Maintenance mode is off.");
  }

  return (
    <div className="card-base p-5">
      <h2 className="section-title">Maintenance mode</h2>
      <p className="mt-1 text-sm text-muted-foreground">
        {maintenance.enabled
          ? "On: learners can read but not change anything, and every page shows the message below. Platform staff and sign-in still work."
          : "Off. Turning it on makes the whole app read-only for everyone except platform staff and shows the message below on every page."}
      </p>
      <Textarea
        aria-label="Maintenance message"
        className="mt-4"
        maxLength={BANNER_MESSAGE_MAX}
        placeholder="Leave empty for the default message"
        rows={3}
        value={message}
        onChange={(e) => setMessage(e.target.value)}
      />
      <AlertDialog>
        <AlertDialogTrigger asChild>
          <Button className="mt-4" disabled={pending} variant={next ? "destructive" : "default"}>
            {next ? "Turn on maintenance mode" : "Turn off maintenance mode"}
          </Button>
        </AlertDialogTrigger>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{next ? "Make the app read-only?" : "Resume normal operation?"}</AlertDialogTitle>
            <AlertDialogDescription>
              {next
                ? "Every learner and org admin will be unable to save changes until you turn this off."
                : "Writes are accepted again right away and the maintenance notice disappears."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction onClick={apply}>{next ? "Turn on" : "Turn off"}</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
