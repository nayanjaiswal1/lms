export interface BillingProfile {
  name: string;
  address: string;
  region: string;
  country: string;
  tax_id: string;
}

export interface TaxQuote {
  subtotal_cents: number;
  tax_cents: number;
  total_cents: number;
  rate_bp: number;
  tax_name: string;
  needs_address: boolean;
}

export interface Invoice {
  id: string;
  kind: "invoice" | "credit_note";
  number: string;
  for_number: string | null;
  total_cents: number;
  tax_cents: number;
  currency: string;
  details: {
    seller: { name: string; address: string; tax_id: string };
    buyer: BillingProfile;
    item: string;
    tax_name: string | null;
    tax_rate_bp: number;
  };
  issued_at: string;
}

export interface Gift {
  id: string;
  course_title: string;
  code: string;
  recipient_email: string;
  status: "active" | "redeemed" | "void";
  expires_at: string | null;
  created_at: string;
}

export type EarningSource = "instructor" | "affiliate";

export interface Balance {
  source: EarningSource;
  currency: string;
  earned_cents: number;
  held_cents: number;
  available_cents: number;
  paid_cents: number;
}

export interface EarningsOverview {
  balances: Balance[];
  affiliate: {
    enabled: boolean;
    code: string;
    link: string;
    clicks: number;
    signups: number;
    conversions: number;
    commission_type: "percentage" | "fixed";
    commission_value: number;
    cookie_days: number;
  };
  has_payout_method: boolean;
  min_payout_cents: number;
  share_enabled: boolean;
}

export interface EarningEntry {
  id: string;
  source: EarningSource;
  kind: "sale" | "refund";
  course_title: string | null;
  base_cents: number;
  share_bp: number;
  amount_cents: number;
  currency: string;
  available_at: string;
  in_payout: boolean;
  created_at: string;
}

export interface Payout {
  id: string;
  user_id: string;
  user_name: string;
  source: EarningSource;
  amount_cents: number;
  currency: string;
  period_start: string;
  period_end: string;
  status: "processing" | "paid" | "failed";
  note: string | null;
  created_at: string;
  settled_at: string | null;
  pay_to?: string;
}

export interface RevenueSettings {
  seller: { name: string; address: string; tax_id: string };
  share_enabled: boolean;
  share_bp: number;
  hold_days: number;
  min_payout_cents: number;
  referrals_enabled: boolean;
  commission_type: "percentage" | "fixed";
  commission_value: number;
  cookie_days: number;
  referral_hold_days: number;
}

export interface RevenueShare {
  user_id: string;
  name: string;
  share_bp: number;
}

export interface TaxRate {
  id: string;
  country: string;
  region: string | null;
  name: string;
  rate_bp: number;
  active: boolean;
  valid_from: string;
}

export const SOURCE_LABELS: Record<EarningSource, string> = { instructor: "Course sales", affiliate: "Referrals" };
export const PAYOUT_LABELS: Record<Payout["status"], string> = { processing: "On its way", paid: "Paid", failed: "Failed" };

export function percent(bp: number): string {
  return `${bp / 100}%`;
}
