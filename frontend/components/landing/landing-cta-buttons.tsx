import Link from "next/link";
import { ArrowRight } from "lucide-react";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

interface Cta {
  label: string;
  href: string;
}

interface LandingCtaButtonsProps {
  primaryCta: Cta;
  secondaryCta?: Cta;
  className?: string;
  // On the solid brand panel an amber button would vanish, so the pair is inverted.
  onBrand?: boolean;
}

/**
 * Primary + optional secondary CTA pair shared by the hero and the closing CTA.
 * Phones: stacked, full-width, equal buttons. sm+: side by side, auto width.
 */
export function LandingCtaButtons({ primaryCta, secondaryCta, className, onBrand }: LandingCtaButtonsProps) {
  return (
    <div className={cn("stack-sm items-stretch sm:items-center", className)}>
      <Button asChild className="w-full sm:w-auto" size="lg" variant={onBrand ? "secondary" : "default"}>
        <Link href={primaryCta.href}>
          {primaryCta.label}
          <ArrowRight aria-hidden className="h-4 w-4" />
        </Link>
      </Button>
      {secondaryCta && (
        <Button
          asChild
          className={cn("w-full sm:w-auto", onBrand && "border-primary-foreground bg-transparent text-primary-foreground hover:bg-primary-foreground/10 hover:text-primary-foreground")}
          size="lg"
          variant="outline"
        >
          <Link href={secondaryCta.href}>{secondaryCta.label}</Link>
        </Button>
      )}
    </div>
  );
}
