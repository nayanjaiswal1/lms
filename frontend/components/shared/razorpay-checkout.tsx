"use client";

import Script from "next/script";

declare global {
  interface Window {
    Razorpay?: new (options: RazorpayOptions) => { open(): void };
  }
}

interface RazorpayOptions {
  key: string;
  amount?: string;
  currency?: string;
  name: string;
  order_id?: string;
  subscription_id?: string;
  prefill?: { email?: string };
  handler: () => void;
  modal?: { ondismiss?: () => void };
}

export function RazorpayScript() {
  return <Script src="https://checkout.razorpay.com/v1/checkout.js" strategy="afterInteractive" />;
}

export function openRazorpayCheckout(
  params: Record<string, string>,
  handlers: { onSuccess: () => void; onClose: () => void },
) {
  if (!window.Razorpay) {
    handlers.onClose();
    return;
  }
  const rzp = new window.Razorpay({
    key: params.key_id,
    name: params.name,
    ...(params.subscription_id
      ? { subscription_id: params.subscription_id }
      : { amount: params.amount, currency: params.currency, order_id: params.order_id }),
    prefill: params.prefill_email ? { email: params.prefill_email } : undefined,
    handler: handlers.onSuccess,
    modal: { ondismiss: handlers.onClose },
  });
  rzp.open();
}
