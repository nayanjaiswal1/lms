"use client";

import { useState } from "react";
import { Award } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { issueCertificateAction } from "@/lib/mentoring/actions";

interface IssueCertificateControlProps {
  courseId: string;
  studentId: string;
}

export function IssueCertificateControl({ courseId, studentId }: IssueCertificateControlProps) {
  const [pending, setPending] = useState(false);

  async function handleIssue() {
    setPending(true);
    const result = await issueCertificateAction(courseId, studentId);
    setPending(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success("Certificate issued.");
  }

  return (
    <Button disabled={pending} size="sm" variant="outline" onClick={handleIssue}>
      <Award aria-hidden className="h-4 w-4" />
      {pending ? "Issuing…" : "Issue certificate"}
    </Button>
  );
}
