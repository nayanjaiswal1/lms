"use client";

import { useState, useTransition } from "react";
import { Plus, Search } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { searchContestProblemsAction } from "@/lib/contests/actions";
import type { ProblemOption } from "@/lib/contests/types";

interface ContestProblemPickerProps {
  chosenIds: ReadonlySet<string>;
  onAdd: (problem: ProblemOption) => void;
}

export function ContestProblemPicker({ chosenIds, onAdd }: ContestProblemPickerProps) {
  const [search, setSearch] = useState<{ query: string; results: ProblemOption[] | null }>({ query: "", results: null });
  const [pending, startTransition] = useTransition();

  const run = () =>
    startTransition(async () => {
      const res = await searchContestProblemsAction(search.query.trim());
      if (!res.ok || !res.data) {
        toast.error(res.error ?? "Couldn't search problems.");
        return;
      }
      const results = res.data;
      setSearch((s) => ({ ...s, results }));
    });

  return (
    <div className="space-y-3">
      <div className="flex gap-2">
        <Input
          aria-label="Search coding problems"
          placeholder="Search problems or courses"
          value={search.query}
          onChange={(e) => setSearch((s) => ({ ...s, query: e.target.value }))}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              run();
            }
          }}
        />
        <Button disabled={pending} type="button" variant="outline" onClick={run}>
          <Search aria-hidden className="size-4" />
          Search
        </Button>
      </div>
      {search.results?.length === 0 && <p className="text-sm text-muted-foreground">No coding problems match.</p>}
      {search.results && search.results.length > 0 && (
        <ul className="card-base flex max-h-64 flex-col divide-y divide-border overflow-y-auto p-0">
          {search.results.map((p) => (
            <li className="flex items-center gap-3 px-4 py-2" key={p.id}>
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium">{p.title}</p>
                <p className="truncate text-xs text-muted-foreground">{p.course_title} · {p.difficulty}</p>
              </div>
              <Button
                aria-label={`Add ${p.title}`}
                disabled={chosenIds.has(p.id)}
                size="sm"
                type="button"
                variant="ghost"
                onClick={() => onAdd(p)}
              >
                <Plus aria-hidden className="size-4" />
                {chosenIds.has(p.id) ? "Added" : "Add"}
              </Button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
