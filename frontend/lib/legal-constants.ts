export const PRIVACY_LAST_UPDATED = "December 26, 2026";

export const GRIEVANCE_ACK_HOURS = 24;
export const GRIEVANCE_RESOLVE_DAYS = 7;
export const BREACH_NOTICE_HOURS = 72;
export const SECURITY_REPLY_DAYS = 3;
export const SUBPROCESSOR_NOTICE_DAYS = 15;

export const SERVICE_NOTE =
  "MindForge is built by one person. The Free plan costs nothing. Paid courses and mentor-session credit packs are sold through Razorpay or Stripe under the Refund Policy, and paid plans are not on sale yet. The service comes with no guarantee of availability or accuracy; see the Terms.";

interface Subprocessor {
  name: string;
  purpose: string;
  data: string;
  location: string;
}

export const SUBPROCESSORS: readonly Subprocessor[] = [
  { name: "MindForge server (self-hosted)", purpose: "Web app, API, database, cache, file storage and logs", data: "All account and content data, files you upload, IP addresses, logs", location: "India" },
  { name: "Cloudflare", purpose: "DNS, the network tunnel to our server, bot protection (Turnstile) and forwarding of mail sent to our addresses", data: "Requests, IP addresses, emails you send us", location: "Global edge" },
  { name: "Anthropic / Google (Gemini)", purpose: "AI features (hints, feedback, diary and journal analysis, capture reading), only when enabled", data: "The text or image you submit to an AI feature", location: "United States" },
  { name: "Brevo", purpose: "Transactional email", data: "Email address, name, message body", location: "European Union" },
  { name: "Razorpay / Stripe", purpose: "Payments", data: "Name, email, amount; card and UPI details go directly to the processor", location: "India / United States" },
  { name: "Google, GitHub", purpose: "Social sign-in, when you choose it", data: "Email and basic profile", location: "United States" },
  { name: "GitLab", purpose: "Ticket linking and code review, when your organization connects it", data: "Connection tokens (encrypted), merge request and issue content", location: "Your GitLab instance" },
  { name: "Google Meet, Zoom", purpose: "Meeting links for booked sessions, only when they are turned on", data: "Session title and time; for Google Meet, the participants' email addresses", location: "United States" },
  { name: "Your AI assistant (Claude by Anthropic, ChatGPT by OpenAI)", purpose: "AI Connector, only if you connect it. The assistant acts for you under its own provider's terms; that provider is not our sub-processor", data: "The diary, journal, calendar, habit and course data the scopes you approve allow", location: "United States" },
];

export function grievanceContact(): { name: string; email: string } | null {
  const name = process.env.GRIEVANCE_OFFICER_NAME;
  const email = process.env.GRIEVANCE_OFFICER_EMAIL;
  return name && email ? { name, email } : null;
}

export const LEGAL_PAGES_LAST_UPDATED = "December 26, 2026";

export function securityContactEmail(): string | null {
  return process.env.SECURITY_CONTACT_EMAIL || null;
}

export function dpaContactEmail(): string | null {
  return process.env.DPA_CONTACT_EMAIL || null;
}

export function supportContactEmail(): string | null {
  return process.env.SUPPORT_CONTACT_EMAIL || null;
}
