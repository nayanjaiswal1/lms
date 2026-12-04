"use client";

import { useRef } from "react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { cn } from "@/lib/utils";

interface DatePickButtonProps {
  value: string;
  min?: string;
  max?: string;
  disabled?: boolean;
  label: string;
  className?: string;
  onPick: (date: string) => void;
  children: React.ReactNode;
}

export function DatePickButton({ value, min, max, disabled, label, className, onPick, children }: DatePickButtonProps) {
  const input = useRef<HTMLInputElement>(null);
  return (
    <span className="relative inline-flex">
      <Button
        aria-label={label}
        className={className}
        disabled={disabled}
        type="button"
        variant="ghost"
        onClick={() => input.current?.showPicker?.()}
      >
        {children}
      </Button>
      <Input
        aria-hidden
        className={cn("pointer-events-none absolute inset-0 h-full w-full opacity-0")}
        max={max}
        min={min}
        ref={input}
        tabIndex={-1}
        type="date"
        value={value}
        onChange={(e) => e.target.value && onPick(e.target.value)}
      />
    </span>
  );
}
