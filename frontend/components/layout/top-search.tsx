"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Search } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Command, CommandEmpty, CommandInput, CommandItem, CommandList } from "@/components/ui/command";
import { Dialog, DialogContent, DialogTitle } from "@/components/ui/dialog";
import { useAllVisibleNavItems } from "@/lib/nav";

/** Search icon for the top bar: opens a page finder over every destination the user can reach. */
export function TopSearch() {
  const router = useRouter();
  const items = useAllVisibleNavItems();
  const [open, setOpen] = useState(false);

  return (
    <>
      <Button aria-label="Search pages" className="h-9 w-9 shrink-0" size="icon" variant="ghost" onClick={() => setOpen(true)}>
        <Search aria-hidden className="h-4 w-4" />
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="top-24 translate-y-0 gap-0 p-0 sm:max-w-lg">
          <DialogTitle className="sr-only">Search pages</DialogTitle>
          <Command>
            <CommandInput placeholder="Search pages…" />
            <CommandList>
              <CommandEmpty>No pages found.</CommandEmpty>
              {items.map((item) => (
                <CommandItem
                  className="gap-3 px-3 py-2"
                  key={item.href}
                  value={`${item.label} ${item.description ?? ""}`}
                  onSelect={() => {
                    setOpen(false);
                    router.push(item.href);
                  }}
                >
                  <item.icon aria-hidden className="h-4 w-4 text-muted-foreground" />
                  <span className="flex-1 truncate">{item.label}</span>
                  {item.description && <span className="truncate text-xs text-muted-foreground">{item.description}</span>}
                </CommandItem>
              ))}
            </CommandList>
          </Command>
        </DialogContent>
      </Dialog>
    </>
  );
}
