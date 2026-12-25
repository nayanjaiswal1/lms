export type PlanInterval = "month" | "year";

export interface PlanOffer {
  tier_id: string;
  tier_name: string;
  interval: PlanInterval;
  currency: string;
  amount_cents: number;
  trial_days: number;
}

interface PlanChange extends PlanOffer {
  now: boolean;
}

export interface Subscription extends PlanOffer {
  status: "trialing" | "active" | "past_due";
  period_end: string | null;
  trial_end: string | null;
  access_until: string | null;
  cancel_at_period_end: boolean;
  pending: PlanOffer | null;
  can_resume: boolean;
  can_manage: boolean;
  changes: PlanChange[];
}

export interface SubscriptionOverview {
  subscription: Subscription | null;
  offers: PlanOffer[];
}

export interface SubscriptionCheckout {
  provider: string;
  redirect_url?: string;
  client_params?: Record<string, string>;
}

export type SubscriptionAccount = "me" | "org";

export interface RoutingRule {
  countries: string[];
  currencies: string[];
  provider: string;
}

export interface SubscriptionSettings {
  enabled: boolean;
  grace_days: number;
}

export interface AdminPlan {
  tier_id: string;
  name: string;
  audience: "individual" | "org";
  trial_days: number;
}

export interface AdminPlanPrice {
  id: string;
  tier_id: string;
  tier_name: string;
  interval: PlanInterval;
  currency: string;
  amount_cents: number;
  provider: string;
  provider_price_ref: string;
  live_subscriptions: number;
}

export interface SubscriptionAdmin {
  settings: SubscriptionSettings;
  gateways: string[];
  plans: AdminPlan[];
  prices: AdminPlanPrice[];
  routing: { rules: RoutingRule[] };
}

interface SubscriptionMetrics {
  currency: string;
  mrr_cents: number;
  paying: number;
  past_due: number;
  active_trials: number;
  paying_at_start: number;
  churned: number;
  churn_percent: number | null;
  ltv_cents: number | null;
  arpu_cents: number | null;
}

interface PlanRevenue {
  tier_id: string;
  tier_name: string;
  interval: PlanInterval;
  currency: string;
  payments: number;
  revenue_cents: number;
}

export interface SubscriptionReport {
  days: number;
  metrics: SubscriptionMetrics[];
  revenue_by_plan: PlanRevenue[];
}
