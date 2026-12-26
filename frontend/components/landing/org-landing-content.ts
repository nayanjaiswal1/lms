import { Award, Bot, GitBranch, Library, MonitorPlay, ScrollText } from "lucide-react";

import type { FaqItem } from "@/components/landing/landing-faq";
import type { SceneTone } from "@/components/landing/landing-scene";
import type { LoopStep } from "@/components/landing/landing-loop";
import type { FeatureShowcaseItem } from "@/components/landing/landing-features";

export const ORG_STATS = [
  { value: "4", unit: "roles", label: "Per organization" },
  { value: "10", unit: "free seats", label: "Members free on Starter" },
  { value: "1", unit: "chat", label: "Per batch, with pins and resolve" },
  { value: "1", unit: "tenant", label: "Per organization, roles never cross" },
];

export const ORG_STEPS: readonly LoopStep[] = [
  { label: "Invite", description: "Add members to your organization." },
  { label: "Assign", description: "Give each member a role and group students into batches." },
  { label: "Run", description: "Courses, batch chat and mentor sessions in one place." },
  { label: "Prove", description: "Certificates members can verify by link." },
];

type SoldPlans = ReadonlySet<string>;

const growthSold = (sold: SoldPlans) => sold.has("org_growth");
const growthPlan = (sold: SoldPlans) => (growthSold(sold) ? "Growth plan" : "Growth plan · not on sale yet");

export type OrgSceneId = "roles" | "batches" | "assessments" | "mentors" | "public-tests";

interface OrgScene {
  id: OrgSceneId;
  tone: SceneTone;
  eyebrow: string;
  headline: string;
  body: string;
  bullets: readonly string[];
  plan?: string;
}

export const orgScenes = (sold: SoldPlans): readonly OrgScene[] => [
  {
    id: "roles",
    tone: "light",
    eyebrow: "Roles and permissions",
    headline: "Every member gets a role.",
    body: "Admin, instructor, mentor or student. Each role is a set of permissions you can adjust, and they never reach into another organization.",
    bullets: ["Admin, instructor, mentor or student", "Permissions per role you can adjust", "Roles never reach another organization"],
  },
  {
    id: "batches",
    tone: "light",
    eyebrow: "Batches",
    headline: "One chat per batch.",
    body: "Group students into batches with their mentors. Each batch has its own chat, and staff can pin or resolve messages.",
    bullets: ["Students grouped with their mentors", "Each batch has its own chat", "Staff can pin or resolve messages"],
  },
  {
    id: "assessments",
    tone: "ink",
    eyebrow: "Assessments",
    headline: "Proctored tests, graded for you.",
    body: "Set fullscreen, copy and paste, tab switch and camera rules per test. Multiple choice and coding answers are graded on submit, with analytics per batch.",
    bullets: ["Fullscreen, paste, tab-switch and camera rules per test", "Multiple choice and coding graded on submit", "Analytics per batch"],
    plan: growthPlan(sold),
  },
  {
    id: "mentors",
    tone: "light",
    eyebrow: "Mentor sessions",
    headline: "Slots, bookings, credits.",
    body: "Mentors publish open slots. Students book one-to-one or whole-batch sessions. Turn on credits and a one-to-one booking costs one, returned if they cancel before your cutoff.",
    bullets: ["Mentors publish open slots", "One-to-one or whole-batch sessions", "Credit returned if cancelled before your cutoff"],
  },
  {
    id: "public-tests",
    tone: "ink",
    eyebrow: "Public tests",
    headline: "Test anyone. No sign-up.",
    body: "Turn on a public link and anyone can take the test. Choose whether name and email are required. Anonymous and registered attempts show up side by side.",
    bullets: ["Anyone can take it from a public link", "You choose if name and email are required", "Anonymous and registered attempts side by side"],
    plan: growthPlan(sold),
  },
];

export const ROLE_COLUMNS = ["Student", "Instructor", "Mentor", "Admin"] as const;

export type OrgRole = (typeof ROLE_COLUMNS)[number];

export const ROLE_MATRIX: readonly { label: string; roles: readonly OrgRole[] }[] = [
  { label: "Create and edit courses", roles: ["Instructor", "Admin"] },
  { label: "See assessment results", roles: ["Instructor", "Mentor", "Admin"] },
  { label: "Manage mentor batches", roles: ["Mentor", "Admin"] },
  { label: "Verify mentors", roles: ["Instructor", "Admin"] },
  { label: "Change organization settings", roles: ["Admin"] },
  { label: "View the audit log", roles: ["Admin"] },
];

export const orgTiles = (sold: SoldPlans): FeatureShowcaseItem[] => [
  { icon: Library, label: "Course library", description: "Instructors publish courses under your organization. Members enroll from one shared library." },
  { icon: GitBranch, label: "GitLab integration", description: "Members connect their GitLab account, and your organization can connect its own GitLab instance.", plan: growthPlan(sold) },
  { icon: Bot, label: "AI connector", description: "Members connect their own Claude or ChatGPT. Admins can switch the connector on or off for the organization." },
  { icon: Award, label: "Certificates", description: "Finish a course and get a certificate that anyone can verify by link." },
  { icon: MonitorPlay, label: "Interview board", description: "A shared code editor for live mock interviews." },
  { icon: ScrollText, label: "Audit log", description: "Admins can see who changed members, invites, settings and roles, with the time and IP address." },
];

export const orgFaqs = (sold: SoldPlans): FaqItem[] => {
  const notYet = growthSold(sold) ? "" : ", which is not on sale yet";
  return [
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
    answer: "Starter is free for up to 10 members. It has all four roles, the shared course library, batch chat, mentor session booking and an audit log for admins. Proctored and public tests and GitLab integration come with Growth.",
  },
  {
    question: "Can we screen candidates without sign-ups?",
    answer: `Public tests come with the Growth plan${notYet}. On Growth, you turn on the public link for a test and anyone can attempt it. You decide whether name and email are required, and attempts are rate limited by IP.`,
  },
  {
    question: "How are tests proctored?",
    answer: `Proctored tests come with the Growth plan${notYet}. Per test you can require fullscreen, block copy and paste, cap tab switches, and ask for a camera check. A test can submit itself when a limit is hit, and each attempt keeps a log.`,
  },
  {
    question: "How do mentor sessions and credits work?",
    answer: "Mentors publish slots and students book them. If you require credits, a one-to-one booking uses one. Cancel before the cutoff, 12 hours by default, and it comes back.",
  },
  {
    question: "When can we buy Growth or Enterprise?",
    answer: growthSold(sold) ? "Growth is on sale now. An organization admin can buy it under Organization settings, Usage. For Enterprise, contact us." : "Not yet. Both are shown on the plan cards so you can see what is planned. Nothing is charged until they go on sale.",
  },
  ];
};
