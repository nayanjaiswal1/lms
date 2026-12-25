import {
  Award,
  Binary,
  ClipboardCheck,
  Gauge,
  Highlighter,
  Inbox,
  Link2,
  ListChecks,
  MessageCircleQuestion,
  MonitorPlay,
  NotebookPen,
  TerminalSquare,
  TriangleAlert,
  UserRound,
  Users,
  Workflow } from "lucide-react";

import ROUTES from "@/lib/routes";
import type { FaqItem } from "@/components/landing/landing-faq";
import type { SceneTone } from "@/components/landing/landing-scene";
import type { FeatureShowcaseItem } from "@/components/landing/landing-features";
import type { LoopStep } from "@/components/landing/landing-loop";

export const NAV_LINKS = [
  { label: "Courses", href: "#courses" },
  { label: "Labs", href: "#labs" },
  { label: "Practice", href: "#practice" },
  { label: "Notebook", href: "#notebook" },
  { label: "Pricing", href: "#pricing" },
] as const;

export const ORG_NAV_LINKS = [
  { label: "Roles", href: "#roles" },
  { label: "Assessments", href: "#assessments" },
  { label: "Features", href: "#features" },
  { label: "Pricing", href: "#pricing" },
  { label: "FAQ", href: "#faq" },
] as const;

export const LOOP_STEPS: readonly LoopStep[] = [
  { label: "Learn", description: "Video, PDF and notes, with your progress saved." },
  { label: "Build", description: "Coding problems and labs that check your work." },
  { label: "Keep", description: "Flashcards and a mistake log that bring things back." },
  { label: "Prove", description: "Interview questions with feedback on what your answer missed." },
];

export type SceneId = "roadmaps" | "labs" | "flashcards" | "interviews" | "mentoring" | "connector";

export const SCENES: readonly {
  id: SceneId;
  tone: SceneTone;
  ai?: boolean;
  eyebrow: string;
  headline: string;
  body: string;
  bullets: readonly string[];
  link?: { label: string; href: string };
}[] = [
  {
    id: "roadmaps",
    tone: "light",
    eyebrow: "Roadmaps",
    headline: "Know what to learn next.",
    body: "Tell it your goal and your weeks. It drafts phases and modules linked to real courses and labs, and you can edit every step.",
    bullets: ["Built around your goal and your weeks", "Modules linked to real courses and labs", "Edit every step"],
    link: { label: "Browse paths and roadmaps", href: ROUTES.PATHS },
  },
  {
    id: "labs",
    tone: "ink",
    eyebrow: "Labs",
    headline: "A real terminal. Zero setup.",
    body: "Labs open a Linux machine or a full IDE in your browser. The repo, the task and the tests are already there. You pass when the checks pass.",
    bullets: ["Linux terminal, code editor or full IDE in your browser", "Repo, task and tests already there", "You pass when the checks pass"],
  },
  {
    id: "flashcards",
    tone: "light",
    eyebrow: "Flashcards",
    headline: "Forget less. Revise less.",
    body: "Each card is scheduled with SM-2. Cards you know come back later, cards you miss come back sooner.",
    bullets: ["Every card scheduled with SM-2", "Rate each card from Again to Easy", "Cards you miss come back sooner"],
  },
  {
    id: "interviews",
    tone: "light",
    ai: true,
    eyebrow: "Interview prep",
    headline: "Practise before it counts.",
    body: "Answer questions for the role you want and see what your answer missed. Then read what other learners were asked in real interviews.",
    bullets: ["Questions for the role you want", "See what your answer missed", "Real interview questions shared by learners"],
  },
  {
    id: "mentoring",
    tone: "light",
    eyebrow: "Mentors",
    headline: "Stuck? Book a person.",
    body: "Pick a slot from your mentor's calendar, one-to-one or in a cohort session. One-to-one sessions use credits. Cancel early and you get the credit back.",
    bullets: ["Pick a slot from your mentor's calendar", "One-to-one or cohort sessions", "Cancel early and the credit comes back"],
  },
  {
    id: "connector",
    tone: "ink",
    ai: true,
    eyebrow: "AI connector",
    headline: "Bring your own AI.",
    body: "Connect your Claude or ChatGPT. It can read your lessons, see what is due, save notes and add study blocks to your calendar. We pay nothing per token, so you pay nothing extra.",
    bullets: ["Reads your lessons and what is due", "Saves notes and adds study blocks to your calendar", "Disconnect any time from Settings"],
  },
];

type SoldPlans = ReadonlySet<string>;

const PLUS = "individual_plus";
const PRO = "individual_pro";
const NOT_YET = " · not on sale yet";

export const practiceTiles = (sold: SoldPlans): FeatureShowcaseItem[] => {
  const proPlan = `Pro plan${sold.has(PRO) ? "" : NOT_YET}`;
  return [
  { icon: TerminalSquare, label: "Coding problems", description: "Write code in the browser and run it against hidden test cases.", href: ROUTES.LABS_CATALOG },
  { icon: ClipboardCheck, label: "AI quizzes", description: "Each module gets a quiz generated from its own content." },
  { icon: ListChecks, label: "Paths", description: "Track popular problem lists and AI roadmaps, and see where they overlap.", href: ROUTES.PATHS },
  { icon: Workflow, label: "System design canvas", description: "Drag boxes and arrows to sketch an architecture, then save it.", plan: proPlan },
  { icon: MonitorPlay, label: "Live interview board", description: "A shared editor for mock interviews in real time.", plan: proPlan },
  { icon: Binary, label: "Algorithm visualizer", description: "Step through an algorithm one move at a time." },
  { icon: Gauge, label: "Load-test simulator", description: "Send real HTTP load at an endpoint, or simulate traffic on your design.", plan: proPlan },
  { icon: MessageCircleQuestion, label: "Interview experiences", description: "Real questions from real interviews, posted and voted on by learners." },
  { icon: Award, label: "Certificates", description: "Finish a course and get a certificate anyone can verify by link.", plan: `Plus and Pro plans${sold.has(PLUS) || sold.has(PRO) ? "" : NOT_YET}` },
  { icon: UserRound, label: "Learning profile", description: "A public page with your skills, progress and achievements." },
  { icon: Link2, label: "Public practice tests", description: "Try a test from a shared link, no account needed." },
  { icon: Users, label: "Cohort sessions", description: "Join a mentor's group session with your batch. No credits charged." },
  ];
};

export const NOTEBOOK_TILES: FeatureShowcaseItem[] = [
  { icon: NotebookPen, label: "Learning journal", description: "Log what you learned each day, filed by topic. It tells you when an entry repeats an older one.", href: ROUTES.JOURNAL },
  { icon: Inbox, label: "Captures", description: "Drop in a screenshot, PDF or link. Keep it as a note or turn it into a flashcard.", href: ROUTES.CAPTURES },
  { icon: Highlighter, label: "Highlights", description: "Select text in a lesson and get a plain explanation, saved for later.", href: ROUTES.HIGHLIGHTS },
  { icon: TriangleAlert, label: "Mistake log", description: "Write down what you got wrong. It comes back on a schedule until you get it right." },
];

export const faqs = (sold: SoldPlans): FaqItem[] => {
  const onSale = sold.has(PLUS) || sold.has(PRO);
  return [
  {
    question: "Is the Free plan really free?",
    answer: "Yes. It has no time limit and needs no card. You get free courses, coding problems, quizzes, flashcards, and up to 3 lab-hours a month, one lab session at a time.",
  },
  {
    question: "Do I need to install anything?",
    answer: "No. Labs run in your browser: a Linux terminal, a code editor, or a full IDE with its own terminals. A laptop with a modern browser is enough.",
  },
  {
    question: "How do paid courses work?",
    answer: "Each instructor sets their own price. You pay once, in rupees, and the course stays in your account. Free courses cost nothing.",
  },
  {
    question: "When can I buy Plus or Pro?",
    answer: onSale ? "Plans with a Choose button are on sale now. Sign in, open Billing and pick monthly or yearly. You can cancel any time and keep the plan until the end of the paid period." : "Not yet. The plans and planned prices are shown above so you know what is coming. Nothing is charged until they launch.",
  },
  {
    question: "How do the flashcards decide what I see?",
    answer: "They use SM-2 spaced repetition. You rate each card from Again to Easy, and that rating sets the day it comes back.",
  },
  {
    question: "How does mentor booking work?",
    answer: "Pick an open slot on a mentor's calendar. A one-to-one session uses one credit. Cancel before the cutoff and the credit comes back. Cohort sessions use no credits.",
  },
  {
    question: "Can I use my own Claude or ChatGPT?",
    answer: "Yes. Add the connector link in your AI app and approve access. It only sees your own account. You can disconnect any time from Settings.",
  },
  {
    question: "Are certificates verifiable?",
    answer: `Yes. Certificates come with the Plus and Pro plans${onSale ? "" : ", which are not on sale yet"}. Each certificate has its own public link, so an employer can check it without logging in.`,
  },
  ];
};
