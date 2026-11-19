import { BrandLoader } from "@/components/shared/brand-loader";

/** Default route-level loading UI. Streamed in by Next while a page resolves; shows after ~300 ms. */
export default function Loading() {
  return <BrandLoader size="lg" />;
}
