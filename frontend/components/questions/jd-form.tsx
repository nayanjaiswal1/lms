"use client";

import { useActionState } from "react";
import { useRouter } from "next/navigation";
import { Plus } from "lucide-react";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@nayanjaiswal1/kit/ui/dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { useIdempotencyKey } from "@nayanjaiswal1/kit/hooks/use-idempotency-key";
import { analyzeJDAction } from "@/lib/questions/actions";
import { formText } from "@/lib/questions/types";
import ROUTES from "@/lib/routes";

const JD_MAX = 10000;

export function JDForm() {
  const router = useRouter();
  const withKey = useIdempotencyKey();
  const [error, action, pending] = useActionState(async (_: string | null, fd: FormData) => {
    const jd_text = formText(fd, "jd_text");
    if (!jd_text) return "Paste the job description.";
    const res = await withKey((key) =>
      analyzeJDAction({ jd_text, title: formText(fd, "title"), company: formText(fd, "company") }, key),
    );
    if (!res.ok || !res.data) return res.error ?? "Couldn't analyze the JD.";
    router.push(ROUTES.learningJD(res.data.id));
    return null;
  }, null);

  return (
    <form action={action} className="form-stack" onReset={(e) => error && e.preventDefault()}>
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="jd-title">Role (optional)</Label>
          <Input id="jd-title" maxLength={200} name="title" placeholder="SDE-2" />
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="jd-company">Company (optional)</Label>
          <Input id="jd-company" maxLength={120} name="company" />
        </div>
      </div>
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="jd-text">Job description</Label>
        <Textarea id="jd-text" maxLength={JD_MAX} name="jd_text" required rows={8} />
      </div>
      {error && <p className="text-sm text-destructive" role="alert">{error}</p>}
      <p className="text-xs text-muted-foreground">
        Questions you already have are matched, not duplicated; only missing ones are added to your questions. Takes up to a minute.
      </p>
      <Button className="self-start" disabled={pending} type="submit">{pending ? "Analyzing…" : "Analyze"}</Button>
    </form>
  );
}

export function NewJDDialog({ label = "New JD analysis" }: { label?: string }) {
  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button><Plus aria-hidden className="me-2 h-4 w-4" />{label}</Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-2xl">
        <DialogHeader><DialogTitle>Analyze a job description</DialogTitle></DialogHeader>
        <JDForm />
      </DialogContent>
    </Dialog>
  );
}
