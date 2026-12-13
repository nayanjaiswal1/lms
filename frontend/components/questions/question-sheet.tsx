"use client";

import { useRouter } from "next/navigation";

import { Sheet, SheetContent, SheetDescription, SheetTitle } from "@nayanjaiswal1/kit/ui/sheet";

export function QuestionSheet({ closeHref, children }: { closeHref: string; children: React.ReactNode }) {
  const router = useRouter();
  return (
    <Sheet onOpenChange={(o) => !o && router.push(closeHref, { scroll: false })} open>
      <SheetContent className="w-full overflow-y-auto sm:max-w-2xl" side="right">
        <SheetTitle className="sr-only">Question</SheetTitle>
        <SheetDescription className="sr-only">Practice, answer, attempts and notes for this question.</SheetDescription>
        {children}
      </SheetContent>
    </Sheet>
  );
}
