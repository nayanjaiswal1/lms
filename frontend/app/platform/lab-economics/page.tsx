import type { Metadata } from "next";
import { Activity, Clock, Gauge, Hourglass, IndianRupee, ShieldAlert, Sparkles, Timer, Users } from "lucide-react";

import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { StatCard } from "@nayanjaiswal1/kit/ui/stat-card";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { getLabEconomics } from "@/lib/server/lab-economics";

export const metadata: Metadata = { title: "Lab economics" };

const rupees = (paise: number) => formatMoney(paise, "INR", "en-IN");
const seconds = (n: number) => `${n.toFixed(n < 10 ? 1 : 0)}s`;
const count = (n: number) => n.toLocaleString("en-IN");

export default async function PlatformLabEconomicsPage() {
  const e = await getLabEconomics();
  const costDeclared = e.host_monthly_cost_paise > 0;
  const costUnit = costDeclared ? "host cost ÷ usage" : "host cost not set yet";

  return (
    <div className="page-container">
      <PageHeader
        description={`Hosted-lab unit economics over the last ${e.window_days} days, across every org.`}
        title="Lab economics"
      />
      <div className="mt-6 grid-stats">
        <StatCard icon={IndianRupee} label="Cost per lab-hour" unit={costUnit} value={costDeclared ? rupees(e.cost_per_lab_hour_paise) : "—"} />
        <StatCard icon={Users} label="Cost per active learner" unit={costUnit} value={costDeclared ? rupees(e.cost_per_active_learner_paise) : "—"} />
        <StatCard icon={Clock} label="Lab-hours used" unit={`${count(e.active_learners)} active ${e.active_learners === 1 ? "learner" : "learners"}`} value={e.lab_hours.toFixed(1)} />
        <StatCard icon={Sparkles} label="AI tokens per learner" unit={`${count(e.ai_tokens)} total`} value={count(e.ai_tokens_per_learner)} />
        <StatCard icon={Gauge} label="Peak concurrent sessions" unit={`free-pool cap ${e.free_pool_max || "off"}`} value={count(e.peak_concurrent_sessions)} />
        <StatCard icon={Activity} label="Running now" unit="hosted sessions" value={count(e.running_now)} />
        <StatCard icon={Timer} label="Lab start time (p95)" unit="request to running" value={seconds(e.start_latency_p95_seconds)} />
        <StatCard highlighted={e.queue_rejections > 0} icon={Hourglass} label="Queue wait (p95)" unit={`${count(e.queue_rejections)} starts turned away`} value={seconds(e.queue_wait_p95_seconds)} />
        <StatCard highlighted={e.abuse_kills > 0} icon={ShieldAlert} label="Abuse kills" unit={`last ${e.window_days} days`} value={count(e.abuse_kills)} />
      </div>
    </div>
  );
}
