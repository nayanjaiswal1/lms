"use client";

import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { decideApplicationAction, scoreApplicationAction } from "@/lib/cohort/actions";
import { APPLICATION_LABELS } from "@/lib/cohort/labels";
import type { Application } from "@/lib/cohort/types";
import { formatDate } from "@/lib/tickets/format";

interface ApplicationCardProps {
  groupId: string;
  application: Application;
}

interface Values {
  note: string;
  points: Record<string, string>;
}

export function ApplicationCard({ groupId, application: a }: ApplicationCardProps) {
  const { register, handleSubmit, getValues, formState } = useForm<Values>({
    defaultValues: { note: a.decision_note ?? "", points: Object.fromEntries(Object.entries(a.points).map(([k, v]) => [k, String(v)])) },
  });
  const busy = formState.isSubmitting;
  const textQuestions = a.questions.filter((q) => q.type === "text");
  const canDecide = a.status === "pending" || a.status === "waitlisted";

  const saveScore = handleSubmit(async ({ points }) => {
    const filled = Object.entries(points).filter(([, v]) => v !== "").map(([k, v]) => [k, Number(v)] as const);
    const result = await scoreApplicationAction(groupId, a.id, Object.fromEntries(filled));
    if (result.error) toast.error(result.error);
    else toast.success("Score saved.");
  });

  const decide = (status: "accepted" | "waitlisted" | "rejected") =>
    handleSubmit(async () => {
      const result = await decideApplicationAction(groupId, a.id, { status, note: getValues("note") });
      if (result.error) toast.error(result.error);
      else toast.success(`${a.name}: ${APPLICATION_LABELS[status].toLowerCase()}.`);
    });

  return (
    <details className="card-base p-4">
      <summary className="flex cursor-pointer flex-wrap items-center gap-2">
        <span className="font-medium">{a.name}</span>
        <span className="text-sm text-muted-foreground">{a.email} · applied {formatDate(a.applied_at)}</span>
        <span className="ms-auto flex gap-2">
          {a.score !== null && <Badge variant="outline">{a.score}%</Badge>}
          {a.suggested && <Badge variant="outline">Suggested: {a.suggested === "accepted" ? "accept" : "waiting list"}</Badge>}
          <Badge variant="secondary">{APPLICATION_LABELS[a.status]}</Badge>
        </span>
      </summary>
      <div className="mt-4 flex flex-col gap-4 text-sm">
        <p className="whitespace-pre-wrap break-words">{a.motivation}</p>
        {a.questions.map((q) => (
          <div className="flex flex-col gap-1" key={q.id}>
            <p className="font-medium">{q.prompt}</p>
            <p className="whitespace-pre-wrap break-words text-muted-foreground">{a.answers[q.id] ?? "No answer"}</p>
            {q.type === "mcq" ? (
              a.answers[q.id] !== q.correct && <p className="text-xs text-muted-foreground">Correct: {q.correct}</p>
            ) : (
              <label className="flex items-center gap-2 text-xs">
                Points (0 to {q.points})
                <Input className="w-20" max={q.points} min={0} type="number" {...register(`points.${q.id}`)} />
              </label>
            )}
          </div>
        ))}
        {textQuestions.length > 0 && <Button className="w-fit" disabled={busy} size="sm" type="button" variant="outline" onClick={saveScore}>Save points</Button>}
        {canDecide && (
          <div className="flex flex-col gap-3 border-t border-border pt-4">
            <label className="flex flex-col gap-1" htmlFor={`application-note-${a.id}`}>
              Note to the applicant (required to reject)
              <Textarea id={`application-note-${a.id}`} rows={2} {...register("note")} />
            </label>
            <div className="flex flex-wrap gap-2">
              <Button disabled={busy} size="sm" type="button" onClick={decide("accepted")}>Accept</Button>
              {a.status === "pending" && <Button disabled={busy} size="sm" type="button" variant="outline" onClick={decide("waitlisted")}>Waiting list</Button>}
              <Button disabled={busy} size="sm" type="button" variant="destructive" onClick={decide("rejected")}>Reject</Button>
            </div>
          </div>
        )}
      </div>
    </details>
  );
}
