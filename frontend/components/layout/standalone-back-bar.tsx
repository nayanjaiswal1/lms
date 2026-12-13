import Link from "next/link";
import { ArrowLeft } from "lucide-react";

import { BrandMark } from "@/components/shared/brand-mark";
import ROUTES from "@/lib/routes";

interface StandaloneBackBarProps {
  title: string;
}

export function StandaloneBackBar({ title }: StandaloneBackBarProps) {
  return (
    <nav aria-label={title} className="mb-4 flex items-center gap-3">
      <Link
        aria-label="Back to dashboard"
        className="touch-target inline-flex items-center gap-2 rounded-md px-2 text-muted-foreground transition-colors duration-fast hover:bg-muted hover:text-foreground"
        href={ROUTES.DASHBOARD}
      >
        <ArrowLeft aria-hidden className="h-4 w-4" />
        <BrandMark nameClassName="sr-only sm:not-sr-only" />
      </Link>
      <span aria-hidden className="text-muted-foreground">/</span>
      <span className="text-sm font-medium text-foreground">{title}</span>
    </nav>
  );
}
