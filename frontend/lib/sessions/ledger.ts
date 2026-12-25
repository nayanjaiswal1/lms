import type { LedgerReason } from "@/lib/server/sessions";

export const LEDGER_REASON_LABEL: Record<LedgerReason, string> = {
  purchase: "Purchased",
  admin_grant: "Granted by admin",
  admin_revoke: "Revoked",
  booking: "Session booked",
  cancellation_refund: "Cancellation refund",
  purchase_reversal: "Purchase refunded",
  offline_payment: "Payment",
};
