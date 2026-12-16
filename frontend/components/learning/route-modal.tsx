"use client";

import { useRouter } from "next/navigation";
import type { LucideIcon } from "lucide-react";

import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@nayanjaiswal1/kit/ui/dialog";
import { cn } from "@/lib/utils";

interface RouteModalProps {
  title: string;
  description: string;
  icon: LucideIcon;
  wide?: boolean;
  children: React.ReactNode;
}

export function RouteModal({ title, description, icon: Icon, wide, children }: RouteModalProps) {
  const router = useRouter();
  return (
    <Dialog defaultOpen onOpenChange={(open) => !open && router.back()}>
      <DialogContent className={cn("modal-responsive flex max-h-dvh flex-col gap-0 p-0 sm:max-h-[90dvh]", wide ? "sm:max-w-5xl" : "sm:max-w-2xl")}>
        <DialogHeader className="shrink-0 border-b border-border px-6 py-4 text-left">
          <DialogTitle className="flex items-center gap-2 pr-8">
            <Icon aria-hidden className="size-5 text-primary" />
            {title}
          </DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>
        <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-6 py-5">{children}</div>
      </DialogContent>
    </Dialog>
  );
}
