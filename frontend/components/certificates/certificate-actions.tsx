"use client";

import { Copy, Download, ExternalLink } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";

interface Props {
  verifyUrl: string;
  linkedInUrl?: string;
}

export function CertificateActions({ verifyUrl, linkedInUrl }: Props) {

  const copyLink = () => {
    void navigator.clipboard.writeText(verifyUrl).then(() => toast.success("Verification link copied."));
  };

  return (
    <div className="flex flex-wrap items-center justify-center gap-3 print:hidden">
      <Button size="sm" onClick={() => window.print()}>
        <Download aria-hidden className="h-4 w-4" />
        Download / Export PDF
      </Button>
      <Button size="sm" variant="outline" onClick={copyLink}>
        <Copy aria-hidden className="h-4 w-4" />
        Copy link
      </Button>
      {linkedInUrl && (
        <Button asChild size="sm" variant="outline">
          <a href={linkedInUrl} rel="noopener noreferrer" target="_blank">
            <ExternalLink aria-hidden className="h-4 w-4" />
            Add to LinkedIn
          </a>
        </Button>
      )}
    </div>
  );
}
