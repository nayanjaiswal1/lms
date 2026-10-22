import { Award, Bot, GitBranch, Library, MonitorPlay, ScrollText } from "lucide-react";

import type { FaqItem } from "@/components/landing/landing-faq";
import type { FeatureShowcaseItem } from "@/components/landing/landing-features";

// Every claim below is checked against docs/orgs.md, docs/rbac.md, docs/session-booking.md,
// docs/wiki.md, docs/anonymous.md, backend/internal/assessment and the org_starter pricing seed.

export const ORG_STATS = [
  { value: "4", label: "Roles per organization" },
  { value: "10", label: "Members free on Starter" },
  { value: "0", label: "Accounts needed for a public test" },
  { value: "1:1", label: "Organization to tenant, roles never cross" },
];

export type OrgSceneId = "roles" | "batches" | "assessments" | "mentors" | "wiki" | "public-tests";

export const ORG_SCENES: readonly {
  id: OrgSceneId;
  tone: "plain" | "ink" | "clay" | "sun" | "sky";
  eyebrow: string;
  headline: string;
  body: string;
}[] = [
  {
    id: "roles",
    tone: "plain",
    eyebrow: "Roles and permissions",
    headline: "Every member gets a role.",
    body: "Admin, instructor, mentor or student. Each role is a set of permissions you can adjust, and they never reach into another organization.",
  },
  {
    id: "batches",
    tone: "sun",
    eyebrow: "Batches",
    headline: "One chat per batch.",
    body: "Group students into batches with their mentors. Each batch has its own chat, and staff can pin or resolve messages.",
  },
  {
    id: "assessments",
    tone: "ink",
    eyebrow: "Assessments",
    headline: "Proctored tests, graded for you.",
    body: "Set fullscreen, copy and paste, tab switch and camera rules per test. Multiple choice and coding answers are graded on submit, with analytics per batch.",
  },
  {
    id: "mentors",
    tone: "sky",
    eyebrow: "Mentor sessions",
    headline: "Slots, bookings, credits.",
    body: "Mentors publish open slots. Students book one-to-one or whole-batch sessions. Turn on credits and a one-to-one booking costs one, returned if they cancel before your cutoff.",
  },
  {
    id: "wiki",
    tone: "clay",
    eyebrow: "Shared wiki",
    headline: "One wiki for everyone.",
    body: "Spaces and nested pages with rich text, version history, comments and templates. Make a space for the whole organization or for one course.",
  },
  {
    id: "public-tests",
    tone: "plain",
    eyebrow: "Public tests",
    headline: "Test anyone. No sign-up.",
    body: "Turn on a public link and anyone can take the test. Choose whether name and email are required. Anonymous and registered attempts show up side by side.",
  },
];

export const ROLE_COLUMNS = ["Student", "Instructor", "Mentor", "Admin"] as const;

export type OrgRole = (typeof ROLE_COLUMNS)[number];

// From the system role permission lists in docs/rbac.md (seed data).
export const ROLE_MATRIX: readonly { label: string; roles: readonly OrgRole[] }[] = [
  { label: "Create and edit courses", roles: ["Instructor", "Admin"] },
  { label: "See assessment results", roles: ["Instructor", "Mentor", "Admin"] },
  { label: "Manage mentor batches", roles: ["Mentor", "Admin"] },
  { label: "Verify mentors", roles: ["Instructor", "Admin"] },
  { label: "Change organization settings", roles: ["Admin"] },
  { label: "View the audit log", roles: ["Admin"] },
];

export const ORG_TILES: FeatureShowcaseItem[] = [
  { icon: Library, label: "Course library", description: "Instructors publish courses under your organization. Members enroll from one shared library." },
  { icon: GitBranch, label: "GitLab integration", description: "Members connect their GitLab account, and your organization can connect its own GitLab instance." },
  { icon: Bot, label: "AI connector", description: "Members connect their own Claude or ChatGPT. Admins can switch the connector on or off for the organization." },
  { icon: Award, label: "Certificates", description: "Finish a course and get a certificate that anyone can verify by link." },
  { icon: MonitorPlay, label: "Interview board", description: "A shared code editor for live mock interviews." },
  { icon: ScrollText, label: "Audit log", description: "Admins can see who changed members, invites, settings and roles, with the time and IP address." },
];

export const ORG_FAQS: FaqItem[] = [
  {
    question: "Who is this for?",
    answer: "Colleges, bootcamps and company training teams. You create an organization, invite members and give each one a role.",
  },
  {
    question: "Is our data separate from other organizations?",
    answer: "Roles and permissions are scoped to your organization, and the database rejects a role assigned under another one. Asking for another organization's role returns the same not-found as a missing one.",
  },
  {
    question: "What counts as a seat?",
    answer: "Every member of your organization, whatever their role. People who take a public test without an account are not members.",
  },
  {
    question: "What does the Starter plan include?",
    answer: "Starter is free for up to 10 members. It has all four roles, the shared course library and wiki, and batch chat. The plan cards above show the rest.",
  },
  {
    question: "Can we screen candidates without sign-ups?",
    answer: "Yes. Turn on the public link for a test and anyone can attempt it. You decide whether name and email are required, and attempts are rate limited by IP.",
  },
  {
    question: "How are tests proctored?",
    answer: "Per test you can require fullscreen, block copy and paste, cap tab switches, and ask for a camera check. A test can submit itself when a limit is hit, and each attempt keeps a log.",
  },
  {
    question: "How do mentor sessions and credits work?",
    answer: "Mentors publish slots and students book them. If you require credits, a one-to-one booking uses one. Cancel before the cutoff, 12 hours by default, and it comes back.",
  },
  {
    question: "When can we buy Growth or Enterprise?",
    answer: "Not yet. Both are shown on the plan cards so you can see what is planned. Nothing is charged until they go on sale.",
  },
];
