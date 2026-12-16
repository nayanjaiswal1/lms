"use client";

import { useEffect, useRef, useState } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { Search } from "lucide-react";

import { Input } from "@nayanjaiswal1/kit/ui/input";

const DEBOUNCE_MS = 300;

/** Search that filters as you type (debounced) and keeps every other filter in the URL. */
export function SearchBox({ placeholder, label }: { placeholder: string; label: string }) {
  const router = useRouter();
  const pathname = usePathname();
  const params = useSearchParams();
  const urlQ = params.get("q") ?? "";
  const [q, setQ] = useState(urlQ);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  // Back/forward or a "Clear filters" link changes the URL: follow it (adjusted during render, no effect).
  const [seen, setSeen] = useState(urlQ);
  if (seen !== urlQ) {
    setSeen(urlQ);
    setQ(urlQ);
  }
  useEffect(() => () => clearTimeout(timer.current), []);

  const apply = (value: string) => {
    clearTimeout(timer.current);
    const next = new URLSearchParams(params.toString());
    if (value.trim()) next.set("q", value.trim());
    else next.delete("q");
    // A new search starts from the first page.
    next.delete("offset");
    next.delete("before");
    const s = next.toString();
    router.replace(s ? `${pathname}?${s}` : pathname, { scroll: false });
  };

  return (
    <search className="relative min-w-48 flex-1 lg:min-w-0">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          apply(q);
        }}
      >
        <Search aria-hidden className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          aria-label={label}
          className="border-border pl-9 shadow-none hover:border-muted-foreground/40 focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/25 lg:h-9"
          name="q"
          onChange={(e) => {
            const value = e.target.value;
            setQ(value);
            clearTimeout(timer.current);
            timer.current = setTimeout(() => apply(value), DEBOUNCE_MS);
          }}
          placeholder={placeholder}
          type="search"
          value={q}
        />
      </form>
    </search>
  );
}
