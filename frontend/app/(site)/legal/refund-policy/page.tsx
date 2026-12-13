import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Refund & Cancellation Policy",
  description: "MindForge's refund and cancellation terms for paid courses, session credit packs and plan subscriptions.",
};

const LAST_UPDATED = "December 13, 2026";
const REFUND_WINDOW_DAYS = 7;

export default function RefundPolicyPage() {
  return (
    <div className="page-container-sm py-6">
      <h1 className="page-title">Refund &amp; Cancellation Policy</h1>
      <p className="page-description">Last updated: {LAST_UPDATED}</p>

      <div className="prose-content mt-8">
        <p>
          This policy is published in accordance with India&apos;s Consumer Protection
          (E-Commerce) Rules, 2020, and applies to every paid course, session credit pack and plan
          subscription purchased on MindForge.
        </p>

        <h2>1. How Refunds Work</h2>
        <p>
          MindForge does not auto-approve refunds. To request one, raise a support ticket from
          the &quot;Billing&quot; category with your purchase details. Our support team reviews each
          request individually — this protects both students acting in good faith and the
          instructors whose course fees fund their work.
        </p>

        <h2>2. Refund Window</h2>
        <p>
          Ask for a refund within {REFUND_WINDOW_DAYS} days of the purchase date shown on your receipt.
          The same window applies to courses, credit packs and the first payment of a plan subscription.
          A duplicate charge, or a charge for something you could not access because of a fault on our
          end, can be refunded after the window too.
        </p>

        <h2>3. When a Refund Is Typically Granted</h2>
        <ul>
          <li>You were charged more than once for the same course purchase.</li>
          <li>The course was materially different from its published description.</li>
          <li>A technical failure on our end prevented you from accessing the course content.</li>
        </ul>

        <h2>4. When a Refund Is Typically Not Granted</h2>
        <ul>
          <li>You have completed a substantial portion of the course content.</li>
          <li>The request is made more than {REFUND_WINDOW_DAYS} days after purchase.</li>
          <li>You simply changed your mind after meaningfully accessing paid material.</li>
        </ul>

        <h2>5. Processing Time</h2>
        <p>
          Approved refunds are issued back to your original payment method through our payment
          processor (Razorpay, or Stripe where enabled) and typically settle within 5–10 business days,
          depending on your bank or card issuer.
        </p>

        <h2>6. Session Credit Packs</h2>
        <p>
          A credit pack adds a fixed number of mentor-session credits to your account once
          payment is confirmed; the number granted is fixed at checkout. Booking a session uses
          one credit. Cancelling a booked session returns its credit only if you cancel earlier
          than the cancellation cut-off your organization has set (12 hours by default);
          later cancellations do not return the credit. Credits already used for a session that
          took place are not refundable. Unused credits from a pack can be refunded if you ask within{" "}
          {REFUND_WINDOW_DAYS} days of buying it; raise a support ticket in the &quot;Billing&quot; category.
        </p>

        <h2>7. Plan Subscriptions</h2>
        <p>
          The Plus and Pro plans, and the Growth and Enterprise plans for organizations, are not on
          sale yet, and nothing is charged for them. When a plan goes on sale, it is billed for the
          period shown next to its price (for example, per month) and renews each period until you
          cancel. Cancelling stops the next renewal, and you keep the plan until the end of the period
          you have already paid for. You can ask for a refund of a subscription&apos;s first payment
          within {REFUND_WINDOW_DAYS} days of purchase. Later renewal payments are refunded only for a
          duplicate charge or a fault on our end.
        </p>

        <h2>8. Cancelling Before Payment Confirms</h2>
        <p>
          If you close the checkout page before completing payment, no charge occurs and no
          course access is granted — nothing further is needed on your part.
        </p>
      </div>
    </div>
  );
}
