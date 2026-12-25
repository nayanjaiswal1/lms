"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { CaseSensitive, Regex, WholeWord } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/context";

const TOGGLES = [
  { key: "mc", label: "Match case", icon: CaseSensitive },
  { key: "ww", label: "Match whole word", icon: WholeWord },
  { key: "re", label: "Use regular expression", icon: Regex },
] as const;

export function FindToggles({ pathname }: { pathname: string }) {
  const { text } = useI18n();
  const router = useRouter();
  const params = useSearchParams();
  return (
    <span className="absolute end-1.5 top-1/2 flex -translate-y-1/2 items-center gap-0.5">
      {TOGGLES.map(({ key, label, icon: Icon }) => {
        const on = params.get(key) === "1";
        return (
          <Button
            aria-label={text(label)}
            aria-pressed={on}
            className={cn("h-6 min-h-0 w-6 min-w-0 rounded-sm p-0", on ? "bg-primary/15 text-foreground ring-1 ring-primary/40" : "text-muted-foreground")}
            key={key}
            onClick={() => {
              const next = new URLSearchParams(params.toString());
              if (on) next.delete(key);
              else next.set(key, "1");
              router.replace(`${pathname}?${next}`);
            }}
            onMouseDown={(e) => e.preventDefault()}
            title={text(label)}
            size="icon"
            type="button"
            variant="ghost"
          >
            <Icon aria-hidden className="size-4" />
          </Button>
        );
      })}
    </span>
  );
}
