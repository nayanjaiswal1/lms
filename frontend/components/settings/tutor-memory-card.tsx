"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Switch } from "@nayanjaiswal1/kit/ui/switch";
import {
  clearTutorMemoryAction,
  setTutorMemoryEnabledAction,
  type TutorMemory,
} from "@/app/(app)/settings/privacy/actions";

interface TutorMemoryCardProps {
  memory: TutorMemory;
}

export function TutorMemoryCard({ memory }: TutorMemoryCardProps) {
  const [pending, startTransition] = useTransition();
  const empty = memory.summary === "" && memory.weak_topics.length === 0;

  function run(action: () => Promise<{ error?: string }>, done: string) {
    startTransition(async () => {
      const result = await action();
      if (result.error) toast.error(result.error);
      else toast.success(done);
    });
  }

  return (
    <section aria-labelledby="tutor-memory-heading" className="card-base p-6 space-y-4">
      <div>
        <h2 className="text-lg font-semibold text-foreground" id="tutor-memory-heading">
          AI tutor memory
        </h2>
        <p className="text-sm text-muted-foreground">
          The AI tutor keeps a short note about what you found hard in earlier sessions, so it can pick up where you
          left off. It never stores full conversations, stays within this organisation, and turning it off deletes it.
        </p>
      </div>
      <label className="flex items-center gap-3 text-sm text-foreground">
        <Switch
          checked={memory.enabled}
          disabled={pending}
          onCheckedChange={(next) =>
            run(() => setTutorMemoryEnabledAction(next), next ? "Tutor memory turned on" : "Tutor memory turned off and deleted")
          }
        />
        {memory.enabled ? "Tutor memory is on" : "Tutor memory is off"}
      </label>
      {memory.enabled && (
        <div className="ai-surface space-y-3 p-4">
          {empty ? (
            <p className="text-sm text-muted-foreground">Nothing remembered yet.</p>
          ) : (
            <>
              {memory.summary && <p className="whitespace-pre-line text-sm">{memory.summary}</p>}
              {memory.weak_topics.length > 0 && (
                <ul aria-label="Topics you found hard" className="flex flex-wrap gap-2">
                  {memory.weak_topics.map((t) => (
                    <li className="ai-badge" key={t}>{t}</li>
                  ))}
                </ul>
              )}
            </>
          )}
          <Button disabled={pending || empty} onClick={() => run(clearTutorMemoryAction, "Tutor memory cleared")} size="sm" variant="outline">
            Clear memory
          </Button>
        </div>
      )}
    </section>
  );
}
