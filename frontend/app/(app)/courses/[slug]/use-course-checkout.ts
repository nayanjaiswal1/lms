import { useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { openRazorpayCheckout } from "@/components/shared/razorpay-checkout";
import { taxQuoteAction } from "@/lib/billing/actions";
import type { TaxQuote } from "@/lib/billing/types";
import { startCheckoutAction } from "@/lib/mentoring/actions";
import ROUTES from "@/lib/routes";

export interface CheckoutOptions {
  priceCents: number;
  couponCode?: string;
  gift?: { recipient_email: string; message: string };
}

interface CheckoutState {
  pending: boolean;
  options: CheckoutOptions | null;
  quote: TaxQuote | null;
}

const IDLE: CheckoutState = { pending: false, options: null, quote: null };

export function useCourseCheckout(courseId: string, courseSlug: string) {
  const router = useRouter();
  const [state, setState] = useState<CheckoutState>(IDLE);

  async function pay(options: CheckoutOptions) {
    setState((s) => ({ ...s, pending: true }));
    const result = await startCheckoutAction(courseId, { couponCode: options.couponCode, gift: options.gift });
    setState(IDLE);
    if (result.error || !result.data) {
      toast.error(result.error ?? "Could not start checkout.");
      return;
    }
    const session = result.data;
    const done = options.gift ? ROUTES.INVOICES : ROUTES.courseCheckoutReturn(courseSlug);
    if (session.status === "completed") {
      toast.success(options.gift ? "Gift sent." : "Purchase complete. You're enrolled!");
      if (options.gift) router.push(done);
      else router.refresh();
      return;
    }
    if (session.redirect_url) {
      window.location.assign(session.redirect_url);
      return;
    }
    if (session.client_params) {
      openRazorpayCheckout(session.client_params, { onSuccess: () => router.push(done), onClose: () => {} });
      return;
    }
    toast.error("Checkout could not be started.");
  }

  async function start(options: CheckoutOptions) {
    setState({ ...IDLE, pending: true });
    const { data: quote } = await taxQuoteAction(options.priceCents);
    if (quote && (quote.needs_address || quote.tax_cents > 0)) {
      setState({ pending: false, options, quote });
      return;
    }
    await pay(options);
  }

  return { ...state, start, pay, cancel: () => setState(IDLE) };
}
