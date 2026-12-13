"use client";

import Link from "next/link";
import { Check, ChevronDown } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@nayanjaiswal1/kit/ui/dropdown-menu";

interface Option {
  label: string;
  href: string;
  active: boolean;
}

export function FilterMenu({ label, options }: { label: string; options: Option[] }) {
  const current = options.find((o) => o.active);
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button className="gap-1.5" size="sm" variant="outline">
          <span className="text-muted-foreground">{label}</span>
          <span className="font-medium">{current?.label ?? "All"}</span>
          <ChevronDown aria-hidden className="size-3.5 text-muted-foreground" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start">
        {options.map((o) => (
          <DropdownMenuItem asChild key={o.label}>
            <Link className="flex items-center justify-between gap-6" href={o.href}>
              {o.label}
              {o.active && <Check aria-hidden className="size-4" />}
            </Link>
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
