import "server-only";

import { cache } from "react";
import { apiGetPublic } from "@/lib/server/api";

const CURRENCY_REVALIDATE_SECONDS = 3600;

interface PaymentsConfig {
  currency: string;
}

const FALLBACK_CURRENCY = "INR";

export const getPaymentsCurrency = cache(async (): Promise<string> => {
  try {
    const cfg = await apiGetPublic<PaymentsConfig>("/api/public/payments/config", {
      revalidate: CURRENCY_REVALIDATE_SECONDS,
    });
    return cfg.currency || FALLBACK_CURRENCY;
  } catch {
    return FALLBACK_CURRENCY;
  }
});
