"use client";

import { useRef } from "react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { cn } from "@/lib/utils";

interface DatePickButtonProps {
  /** `YYYY-MM-DD` the calendar opens on. */
  value: string;
  min?: string;
  max?: string;
  disabled?: boolean;
  /** Names the button for screen readers (it is usually icon-only). */
  label: string;
  className?: string;
  /** The date picked, as `YYYY-MM-DD`. */
  onPick: (date: string) => void;
  children: React.ReactNode;
}

/**
 * A button that opens the browser's calendar straight away and reports the picked date, with no field or
 * Save step in between. The date input is invisible and sits over the button, so the calendar opens right there.
 */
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
