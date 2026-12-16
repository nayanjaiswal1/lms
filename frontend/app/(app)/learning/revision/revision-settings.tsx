"use client";

import { Settings2 } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Popover, PopoverContent, PopoverTrigger } from "@nayanjaiswal1/kit/ui/popover";
import { Switch } from "@nayanjaiswal1/kit/ui/switch";
import { saveMcq, useMcqPreference } from "@/components/review/review-session";
import { ReviewCap } from "./review-cap";

export function RevisionSettings({ cap }: { cap: number }) {
  const mcq = useMcqPreference();
  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button className="shrink-0" variant="outline">
          <Settings2 aria-hidden className="size-4" />
          Settings
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="flex w-80 flex-col gap-4">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <Label htmlFor="review-mcq">Multiple choice</Label>
            <p className="text-xs text-muted-foreground">Pick from 4 answers instead of recalling. Used when a card has enough similar cards.</p>
          </div>
          <Switch checked={mcq} id="review-mcq" onCheckedChange={saveMcq} />
        </div>
        <ReviewCap saved={cap} />
      </PopoverContent>
    </Popover>
  );
}
