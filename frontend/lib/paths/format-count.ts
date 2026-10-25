/** Under 100 the exact number; above it a compact form (1.2k). */
export function formatCount(n: number): string {
  if (n < 100) return String(n);
  return new Intl.NumberFormat("en", { notation: "compact", maximumFractionDigits: 1 }).format(n);
}
