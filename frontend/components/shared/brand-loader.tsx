import { BrandMark } from "@/components/shared/brand-mark";
import { cn } from "@/lib/utils";
import { BRAND_LOADER_COPY } from "@/lib/constants";

type BrandLoaderSize = "sm" | "md" | "lg";

interface BrandLoaderProps {
  size?: BrandLoaderSize;
  /** Visible caption under the mark, e.g. "Loading your path…". */
  label?: string;
  className?: string;
}

const SIZE_CLASS: Record<BrandLoaderSize, { wrap: string; icon: string }> = {
  sm: { wrap: "inline-flex gap-2", icon: "h-4 w-4" },
  md: { wrap: "flex flex-col gap-3 py-8", icon: "h-10 w-10" },
  lg: { wrap: "flex flex-col gap-6 min-h-dvh", icon: "h-14 w-14" },
};

/**
 * Generic branded loading indicator. CSS-only; fades in after 300 ms
 * (.brand-loader in globals.css) so fast loads never flash it, and is static
 * under prefers-reduced-motion. Server-component safe.
 */
export function BrandLoader({ size = "md", label, className }: BrandLoaderProps) {
  const { wrap, icon } = SIZE_CLASS[size];
  return (
    <div
      aria-live="polite"
      className={cn("brand-loader items-center justify-center", wrap, className)}
      role="status"
    >
      {size === "lg" ? (
        <span className="relative grid size-28 place-items-center">
          <span aria-hidden className="brand-loader-ring" />
          <BrandMark iconClassName={icon} showName={false} />
        </span>
      ) : (
        <BrandMark iconClassName={cn("brand-loader-mark", icon)} showName={false} />
      )}
      {size === "md" && <span aria-hidden className="brand-loader-shimmer" />}
      <span className={label ? "text-sm text-muted-foreground" : "sr-only"}>
        {label ?? BRAND_LOADER_COPY.srLabel}
      </span>
    </div>
  );
}
