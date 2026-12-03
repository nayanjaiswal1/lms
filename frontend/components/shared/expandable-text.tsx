"use client";

import { useState } from "react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";

/** A paragraph cut to 3 lines with Show more / Show less. The button appears only when the text really is cut. */
export function ExpandableText({ text, className }: { text: string; className?: string }) {
  const [open, setOpen] = useState(false);
  const [cut, setCut] = useState(false);

  return (
    <div className="flex flex-col items-start gap-1">
      <p
        className={cn(className, !open && "line-clamp-3")}
        // measured while cut: the clamp hides the overflow, so scrollHeight is larger only when text is hidden
        ref={(el) => {
          if (el && !open) setCut(el.scrollHeight > el.clientHeight + 1);
        }}
      >
        {text}
      </p>
      {cut && (
        <Button
          aria-expanded={open}
          className="h-auto p-0 text-xs"
          type="button"
          variant="link"
          onClick={() => setOpen((v) => !v)}
        >
          {open ? "Show less" : "Show more"}
        </Button>
      )}
    </div>
  );
}
