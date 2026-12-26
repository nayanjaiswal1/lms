"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import * as React from "react";
import { X, Lightbulb, Clock, AlertCircle } from "lucide-react";

interface TimeBlockingGuideProps {
  onDismiss?: () => void;
}

export function TimeBlockingGuide({ onDismiss }: TimeBlockingGuideProps) {
  const [dismissed, setDismissed] = React.useState(false);

  if (dismissed) return null;

  return (
    <div className="rounded-lg border border-ai/20 bg-ai/5 p-4 sm:p-6">
      <div className="flex items-start justify-between gap-4">
        <div className="flex-1 space-y-4">
          <div className="flex items-center gap-2">
            <Lightbulb className="h-5 w-5 text-ai" />
            <h3 className="subsection-title">Time-Blocking Tips</h3>
          </div>

          <div className="space-y-3 text-sm">
            <div className="flex gap-3">
              <div className="mt-0.5 flex-shrink-0">
                <Clock className="h-4 w-4 text-ai" />
              </div>
              <div>
                <p className="font-medium">Estimate realistic durations</p>
                <p className="text-xs text-muted-foreground">Add 20% buffer time for breaks and context switching</p>
              </div>
            </div>

            <div className="flex gap-3">
              <div className="mt-0.5 flex-shrink-0">
                <AlertCircle className="h-4 w-4 text-ai" />
              </div>
              <div>
                <p className="font-medium">Avoid back-to-back blocks</p>
                <p className="text-xs text-muted-foreground">Leave 15-30 min between intensive tasks for recovery</p>
              </div>
            </div>

            <div className="flex gap-3">
              <div className="mt-0.5 flex-shrink-0">
                <Clock className="h-4 w-4 text-ai" />
              </div>
              <div>
                <p className="font-medium">Block time earlier in the day</p>
                <p className="text-xs text-muted-foreground">Most people are most productive in the morning</p>
              </div>
            </div>
          </div>

          <div className="rounded-md bg-background/50 p-3">
            <p className="text-xs font-medium text-muted-foreground mb-2">Quick start:</p>
            <ol className="space-y-1.5 text-xs text-muted-foreground">
              <li>1. Type a task in the capture box and press Catch. It lands in the Inbox.</li>
              <li>2. Press Plan it to move an Inbox task into the Backlog.</li>
              <li>3. Drag Backlog tasks to rank them, most important first.</li>
              <li>4. Drag a task onto the timeline, or click an empty time slot to add a block there.</li>
              <li>5. Drag a block&apos;s bottom edge to change its length, or drag it back to the Backlog to unschedule it.</li>
            </ol>
          </div>
        </div>

        <Button aria-label="Dismiss guide"
          className="flex-shrink-0 text-muted-foreground transition-colors hover:text-foreground"
          variant="unstyled"
          onClick={() => {
            setDismissed(true);
            onDismiss?.();
          }}
        >
          <X className="h-5 w-5" />
        </Button>
      </div>
    </div>
  );
}
