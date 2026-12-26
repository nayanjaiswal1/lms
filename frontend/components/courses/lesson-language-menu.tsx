"use client";

import { useRouter } from "next/navigation";
import { Languages } from "lucide-react";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";

interface LanguageOption {
  locale: string | null;
  label: string;
  href: string;
}

interface LessonLanguageMenuProps {
  options: LanguageOption[];
  activeLocale: string | null;
}

const ORIGINAL = "original";

export function LessonLanguageMenu({ options, activeLocale }: LessonLanguageMenuProps) {
  const router = useRouter();
  const active = options.find((o) => o.locale === activeLocale) ?? options[0];

  return (
    <Select
      onValueChange={(value) => {
        const next = options.find((o) => (o.locale ?? ORIGINAL) === value);
        if (next) router.replace(next.href, { scroll: false });
      }}
      value={active.locale ?? ORIGINAL}
    >
      <SelectTrigger aria-label="Lesson language" className="ms-auto h-8 w-auto gap-1.5 rounded-full">
        <Languages aria-hidden className="h-4 w-4" />
        <SelectValue />
      </SelectTrigger>
      <SelectContent align="end">
        {options.map((o) => (
          <SelectItem key={o.locale ?? ORIGINAL} value={o.locale ?? ORIGINAL}>
            {o.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
