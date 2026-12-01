// Fallback for the ~60 routes without their own loading.tsx, so a click swaps to the brand loader instead of freezing on the old page.
import { BrandLoader } from "@/components/shared/brand-loader";

export default function Loading() {
  // Shorter than the window: this one sits under the top bar, where the root loader's full height would scroll.
  return <BrandLoader className="min-h-[70dvh]" size="lg" />;
}
