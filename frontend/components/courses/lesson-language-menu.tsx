"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Check, ChevronDown, Languages } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from "@/components/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";

export interface LanguageOption {
  locale: string | null;
  label: string;
  href: string;
}

interface LessonLanguageMenuProps {
  options: LanguageOption[];
  activeLocale: string | null;
}

// Searchable language picker. Navigation (not state) selects the language: the
// choice lives in the URL (?lang=), so it survives refresh and can be shared.
export function LessonLanguageMenu({ options, activeLocale }: LessonLanguageMenuProps) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const active = options.find((o) => o.locale === activeLocale) ?? options[0];

  return (
    <Popover onOpenChange={setOpen} open={open}>
      <PopoverTrigger asChild>
        <Button aria-label="Lesson language" className="ml-auto gap-1.5 rounded-full" size="sm" variant="outline">
          <Languages aria-hidden className="h-4 w-4" />
          {active.label}
          <ChevronDown aria-hidden className="h-3.5 w-3.5" />
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-56 p-0">
        <Command>
          <CommandInput placeholder="Search language…" />
          <CommandList>
            <CommandEmpty>No language found.</CommandEmpty>
            <CommandGroup>
              {options.map((o) => (
                <CommandItem
                  key={o.locale ?? "original"}
                  onSelect={() => {
                    setOpen(false);
                    router.replace(o.href, { scroll: false });
                  }}
                  value={o.label}
                >
                  <Check aria-hidden className={o === active ? "h-4 w-4" : "h-4 w-4 invisible"} />
                  {o.label}
                </CommandItem>
              ))}
            </CommandGroup>
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  );
}
