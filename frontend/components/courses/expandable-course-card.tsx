"use client";

import { useRef, useState, type FocusEvent, type ReactNode } from "react";
import { AnimatePresence, MotionConfig, motion } from "framer-motion";
import {
  COURSE_CARD_HOVER_DELAY_MS,
  COURSE_CARD_LEAVE_DELAY_MS,
} from "@/lib/constants";
import { LAST_OPENED_ROW, useRememberOpened } from "@/lib/paths/last-opened";
import { LAST_OPENED_SCOPE } from "@/lib/paths/last-opened-scope";
import { cn } from "@/lib/utils";

interface ExpandableCourseCardProps {
  /** The card's normal content. */
  children: ReactNode;
  /** What the enlarged card shows; rendered on the server and passed through. */
  popover: ReactNode;
  className?: string;
  courseId: string;
}

/**
 * Netflix-style card shell: a hover (after a short intent delay) or keyboard focus opens an enlarged copy of the
 * card over the grid. The popover is a child of the article, so moving onto it keeps the card hovered.
 */
export function ExpandableCourseCard({
  children,
  popover,
  className,
  courseId,
}: ExpandableCourseCardProps) {
  const { isLast, props: openedProps } = useRememberOpened(LAST_OPENED_SCOPE.COURSES, courseId);
  const [open, setOpen] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  // One pending timer at a time: entering and leaving each replace whatever the other scheduled.
  const schedule = (next: boolean, delay: number) => {
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setOpen(next), delay);
  };
  const close = () => {
    clearTimeout(timer.current);
    setOpen(false);
  };
  const onBlur = (e: FocusEvent<HTMLElement>) => {
    if (!e.currentTarget.contains(e.relatedTarget)) close();
  };

  return (
    <MotionConfig reducedMotion="user">
      <article
        {...openedProps}
        className={cn("hover:z-raised focus-within:z-raised", className, isLast && LAST_OPENED_ROW)}
        onBlur={onBlur}
        onFocus={() => setOpen(true)}
        onPointerEnter={() => schedule(true, COURSE_CARD_HOVER_DELAY_MS)}
        onPointerLeave={() => schedule(false, COURSE_CARD_LEAVE_DELAY_MS)}
      >
        {children}
        <AnimatePresence>
          {open && (
            <motion.div
              animate={{ opacity: 1, scale: 1 }}
              className="absolute -inset-x-1/4 -top-1/4 z-raised flex origin-top flex-col overflow-hidden rounded-lg border bg-card shadow-2xl"
              exit={{ opacity: 0, scale: 0.92 }}
              initial={{ opacity: 0, scale: 0.92 }}
              transition={{ duration: 0.2, ease: "easeOut" }}
            >
              {popover}
            </motion.div>
          )}
        </AnimatePresence>
      </article>
    </MotionConfig>
  );
}
