"use client";

import { Link2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";

export function CopyLinkButton({ path, label }: { path: string; label: string }) {
  return (
    <Button
      variant="outline"
      onClick={() =>
        void navigator.clipboard.writeText(`${window.location.origin}${path}`).then(
          () => toast.success("Link copied. Send it to your students."),
          () => toast.error("Copy failed. Please try again."),
        )
      }
    >
      <Link2 aria-hidden className="me-1.5 h-4 w-4" />
      {label}
    </Button>
  );
}
