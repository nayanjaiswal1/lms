import {
  BookOpen, Brain, Briefcase, Calculator, Cloud, Code, Cpu, Database, Flame, GitBranch, Globe, GraduationCap,
  Layers, Link, ListChecks, Lock, Map as MapIcon, Network, Puzzle, Rocket, Server, Settings, Shield, Sigma,
  Sparkles, Star, Target, Terminal, Trophy, Workflow, type LucideIcon,
} from "lucide-react";

const PATH_ICONS: Record<string, LucideIcon> = {
  "book-open": BookOpen, brain: Brain, briefcase: Briefcase, calculator: Calculator, cloud: Cloud, code: Code,
  cpu: Cpu, database: Database, flame: Flame, "git-branch": GitBranch, globe: Globe, "graduation-cap": GraduationCap,
  layers: Layers, link: Link, "list-checks": ListChecks, lock: Lock, map: MapIcon, network: Network,
  puzzle: Puzzle, rocket: Rocket, server: Server, settings: Settings, shield: Shield, sigma: Sigma,
  sparkles: Sparkles, star: Star, target: Target, terminal: Terminal, trophy: Trophy, workflow: Workflow,
};

interface IconProps {
  className?: string;
}

export function PathIcon({ name, generated, className }: IconProps & { name: string | null | undefined; generated: boolean }) {
  const Icon = (name && PATH_ICONS[name]) || (generated ? MapIcon : ListChecks);
  return <Icon aria-hidden className={className} />;
}

export function GroupIcon({ name, className }: IconProps & { name: string | null | undefined }) {
  const Icon = name ? PATH_ICONS[name] : undefined;
  return Icon ? <Icon aria-hidden className={className} /> : null;
}
