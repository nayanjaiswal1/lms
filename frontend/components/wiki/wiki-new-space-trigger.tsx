"use client";

import { useQueryState } from "nuqs";
import { Plus } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { WikiNewSpaceDialog } from "@/components/wiki/wiki-new-space-dialog";

export function WikiNewSpaceTrigger() {
  const [open, setOpen] = useQueryState("newSpace", { defaultValue: "" });
  const isOpen = open === "1";

  return (
    <>
      <Button onClick={() => void setOpen("1")}>
        <Plus aria-hidden className="me-2 h-4 w-4" />
        New space
      </Button>
      <WikiNewSpaceDialog open={isOpen} onClose={() => void setOpen("")} />
    </>
  );
}
