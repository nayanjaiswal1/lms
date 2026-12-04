import Link from "next/link";
import type { ReactNode } from "react";
import { ArrowRight } from "lucide-react";

interface PathCtaLinkProps {
  href: string;
  children: ReactNode;
}

export function PathCtaLink({ href, children }: PathCtaLinkProps) {
  return (
    <Link
      className="inline-flex items-center gap-1.5 text-sm font-medium text-foreground underline-offset-4 hover:underline"
      href={href}
    >
      {children}
      <ArrowRight
        aria-hidden
        className="size-4 transition-transform duration-fast ease-smooth motion-reduce:transition-none group-hover/card:translate-x-1"
      />
    </Link>
  );
}
