"use client";

import type { ReactNode } from "react";
import { LAST_OPENED_ROW, useRememberOpened } from "@/lib/paths/last-opened";
import { cn } from "@/lib/utils";

interface LastOpenedItemProps {
  as: "li" | "article" | "div";
  scope: string;
  id: string;
  className?: string;
  children: ReactNode;
}

/** A list card's root element that remembers the card you opened and highlights + scrolls to it when you come back. */
export function LastOpenedItem({ as: Tag, scope, id, className, children }: LastOpenedItemProps) {
  const { isLast, props } = useRememberOpened(scope, id);
  return (
    <Tag className={cn(className, isLast && LAST_OPENED_ROW)} {...props}>
      {children}
    </Tag>
  );
}
