"use client";

import { X } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";

interface LessonFloatingPanelProps {
  ariaLabel: string;
  icon: React.ReactNode;
  title: string;
  headerExtra?: React.ReactNode;
  onClose: () => void;
  children: React.ReactNode;
  footer?: React.ReactNode;
}

export function LessonFloatingPanel({
  ariaLabel,
  icon,
  title,
  headerExtra,
  onClose,
  children,
  footer,
}: LessonFloatingPanelProps) {
  return (
    /* eslint-disable jsx-a11y/prefer-tag-over-role -- inline floating panel positioned over the lesson; <dialog> would add UA chrome/margins and change dismissal semantics */
    <div
      aria-label={ariaLabel}
      className="fixed bottom-4 inset-x-4 sm:inset-x-auto sm:right-4 sm:left-auto sm:w-full sm:max-w-sm z-modal animate-in slide-in-from-bottom-4 fade-in duration-normal ease-smooth"
      role="dialog"
    >
      <div className="bg-background border border-ai/20 rounded-xl shadow-raised overflow-hidden flex flex-col max-h-[calc(100dvh-2rem)]">
        <div className="shrink-0 flex-between px-4 py-3 border-b border-border">
          <div className="flex items-center gap-2">
            {icon}
            <span className="text-sm font-medium">{title}</span>
            {headerExtra}
          </div>
          <Button
            aria-label={`Close ${title}`}
            className="size-7 touch-target"
            size="icon"
            variant="ghost"
            onClick={onClose}
          >
            <X aria-hidden className="size-3.5" />
          </Button>
        </div>

        {children}

        {footer && (
          <div className="shrink-0 flex-between px-4 py-3 border-t border-border">
            {footer}
          </div>
        )}
      </div>
    </div>
  );
}
