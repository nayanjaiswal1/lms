"use client";

import { useState } from "react";
import { Hand } from "lucide-react";
import { useBuddyMarks } from "@/components/paths/buddy-marks-context";
import { BuddyLinkToggle } from "@/components/paths/buddy-link-toggle";
import { BuddyManageDialog } from "@/components/paths/buddy-manage-dialog";
import { Person } from "@/components/paths/buddy-person";
import { WavingBuddy } from "@/components/paths/waving-buddy";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Switch } from "@/components/ui/switch";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { BUDDY_COPY } from "@/lib/constants";
import type { BuddyLink, PathBuddy } from "@/lib/server/paths";

interface BuddyPanelProps {
  pathId: string;
  /** Live (pending or accepted) buddies; empty when none yet. */
  buddies: PathBuddy[];
  /** The caller's join link. */
  link: BuddyLink;
}

/** Header icon: opens a popover with the join-link switch and a Manage button for the people on this path. */
export function BuddyPanel({ pathId, buddies, link }: BuddyPanelProps) {
  const [popoverOpen, setPopoverOpen] = useState(false);
  const [manageOpen, setManageOpen] = useState(false);
  const { available, show, setShow } = useBuddyMarks();
  const joined = buddies.filter((b) => b.status === "accepted").length;
  const requests = buddies.filter((b) => b.status === "pending");
  return (
    <>
    <Popover open={popoverOpen} onOpenChange={setPopoverOpen}>
      <PopoverTrigger asChild>
        <Button aria-label={BUDDY_COPY.title} className="group" size="sm" type="button" variant="ghost">
          <Hand aria-hidden className="hand-wave h-4 w-4" />
          {joined > 0 && <span className="text-xs">{joined}</span>}
          {requests.some((r) => r.role === "inviter") && <span aria-hidden className="h-2 w-2 rounded-full bg-primary" />}
        </Button>
      </PopoverTrigger>
      {/* focus stays on the panel, not the first control, or the info tooltip would open by itself */}
      <PopoverContent align="end" className="flex max-h-[80vh] w-80 flex-col gap-3 overflow-y-auto" onOpenAutoFocus={(e) => e.preventDefault()}>
        <div className="flex items-center gap-3">
          <WavingBuddy className="h-16 w-16 shrink-0" />
          <h2 className="section-title text-base">{BUDDY_COPY.title}</h2>
        </div>
        <BuddyLinkToggle key={link.token ?? "off"} link={link} pathId={pathId} />
        {buddies.length === 0 ? (
          <p className="text-sm text-muted-foreground">{BUDDY_COPY.empty}</p>
        ) : (
          <ul className="flex flex-col gap-2">
            {buddies.map((b) => (
              <li key={b.id} className="flex items-center justify-between gap-2">
                <Person name={b.display_name} />
                {b.status === "pending" && <span className="shrink-0 text-xs text-muted-foreground">{BUDDY_COPY.pendingTag}</span>}
              </li>
            ))}
          </ul>
        )}
        {available && (
          <div className="flex items-center justify-between gap-3">
            <Label htmlFor={`show-buddies-${pathId}`}>{BUDDY_COPY.showProgress}</Label>
            <Switch checked={show} id={`show-buddies-${pathId}`} onCheckedChange={setShow} />
          </div>
        )}
        {/* one layer at a time: the popover closes as the manage dialog opens */}
        <Button
          type="button"
          variant="outline"
          onClick={() => {
            setPopoverOpen(false);
            setManageOpen(true);
          }}
        >
          {BUDDY_COPY.manage}
        </Button>
      </PopoverContent>
    </Popover>
    <BuddyManageDialog buddies={buddies} open={manageOpen} pathId={pathId} onOpenChange={setManageOpen} />
    </>
  );
}
