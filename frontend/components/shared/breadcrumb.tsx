"use client";

import Link from "next/link";
import { useI18n } from "@/lib/i18n/context";

export interface BreadcrumbItem {
  label: string;
  href?: string;
  hint?: string;
}

interface BreadcrumbProps {
  items: BreadcrumbItem[];
}

export function Breadcrumb({ items }: BreadcrumbProps) {
  const { t, text } = useI18n();
  return (
    <nav aria-label={t("Breadcrumb")} className="mb-4 flex flex-wrap items-center gap-1 text-sm lg:hidden text-muted-foreground">
      {items.map((item, i) => (
        <span className="flex items-center gap-1" key={item.label}>
          {i > 0 && <span aria-hidden>/</span>}
          {item.href ? (
            <Link className="hover:text-foreground" href={item.href}>
              {text(item.label)}
            </Link>
          ) : (
            <span aria-current="page" className="text-foreground">{text(item.label)}</span>
          )}
          {item.hint && <span className="text-xs">({item.hint})</span>}
        </span>
      ))}
    </nav>
  );
}
