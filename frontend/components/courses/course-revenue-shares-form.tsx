"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { saveRevenueSharesAction } from "@/lib/billing/actions";
import type { RevenueShare } from "@/lib/billing/types";

interface CourseRevenueSharesFormProps {
  courseId: string;
  initial: RevenueShare[];
  people: { id: string; name: string }[];
}

export function CourseRevenueSharesForm({ courseId, initial, people }: CourseRevenueSharesFormProps) {
  const [shares, setShares] = useState(initial);
  const [pending, start] = useTransition();
  const left = people.filter((p) => !shares.some((s) => s.user_id === p.id));
  const total = shares.reduce((sum, s) => sum + s.share_bp, 0) / 100;
  const save = () =>
    start(async () => {
      const { error } = await saveRevenueSharesAction(courseId, shares);
      if (error) toast.error(error);
      else toast.success("Revenue split saved");
    });
  return (
    <section className="card-base mt-6 flex flex-col gap-4 p-6">
      <div>
        <h2 className="subsection-title">Revenue split</h2>
        <p className="text-sm text-muted-foreground">Who gets a part of each sale. When it is empty, the course author gets the share from your organization settings.</p>
      </div>
      <ul className="flex flex-col gap-3">
        {shares.map((s) => (
          <li className="flex items-center gap-3" key={s.user_id}>
            <span className="min-w-0 flex-1 truncate">{s.name}</span>
            <Input
              aria-label={`Share of ${s.name} in percent`}
              className="w-24"
              max={100}
              min={0.01}
              step="any"
              type="number"
              value={s.share_bp / 100}
              onChange={(e) => setShares(shares.map((o) => (o.user_id === s.user_id ? { ...o, share_bp: Math.round(Number(e.target.value) * 100) } : o)))}
            />
            <Button size="sm" variant="ghost" onClick={() => setShares(shares.filter((o) => o.user_id !== s.user_id))}>Remove</Button>
          </li>
        ))}
      </ul>
      {left.length > 0 && (
        <Select
          value=""
          onValueChange={(id) => {
            const person = people.find((p) => p.id === id);
            if (person) setShares([...shares, { user_id: person.id, name: person.name, share_bp: 1000 }]);
          }}
        >
          <SelectTrigger aria-label="Add a person" className="w-60"><SelectValue placeholder="Add a person" /></SelectTrigger>
          <SelectContent>{left.map((p) => <SelectItem key={p.id} value={p.id}>{p.name}</SelectItem>)}</SelectContent>
        </Select>
      )}
      <div className="flex items-center gap-4">
        <Button disabled={pending || total > 100} onClick={save}>{pending ? "Saving…" : "Save split"}</Button>
        {total > 100 && <p className="text-sm text-destructive" role="alert">The shares add up to {total}%.</p>}
      </div>
    </section>
  );
}
