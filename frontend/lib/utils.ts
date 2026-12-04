// cn and safeNextPath live in the shared kit so every product gets the same fixes.
export { cn, safeNextPath } from "@nayanjaiswal1/kit/lib/utils";

/**
 * Human-readable file size, e.g. 542000 -> "529.3 KB".
 */
export function formatBytes(bytes: number): string {
  if (bytes <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB"];
  const exponent = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
  const value = bytes / 1024 ** exponent;
  return `${exponent === 0 ? value.toFixed(0) : value.toFixed(1)} ${units[exponent]}`;
}
