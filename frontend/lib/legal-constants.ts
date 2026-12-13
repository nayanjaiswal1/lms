export const PRIVACY_LAST_UPDATED = "October 28, 2026";

export const PROJECT_DISCLAIMER =
  "MindForge is a personal learning project, built by one person for their own study. It is not a commercial service and comes with no guarantee of availability, accuracy or data retention. Anyone who signs up does so by their own choice and at their own risk.";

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
  { name: "Your AI assistant (Claude, ChatGPT)", purpose: "AI Connector, only if you connect it", data: "The diary, journal, calendar, habit and course data the scopes you approve allow", location: "United States" },
];

export function grievanceContact(): { name: string; email: string } | null {
  const name = process.env.GRIEVANCE_OFFICER_NAME;
  const email = process.env.GRIEVANCE_OFFICER_EMAIL;
  return name && email ? { name, email } : null;
}

export const LEGAL_PAGES_LAST_UPDATED = "October 7, 2026";

export function securityContactEmail(): string | null {
  return process.env.SECURITY_CONTACT_EMAIL || null;
}

export function dpaContactEmail(): string | null {
  return process.env.DPA_CONTACT_EMAIL || null;
}

export function supportContactEmail(): string | null {
  return process.env.SUPPORT_CONTACT_EMAIL || null;
}
