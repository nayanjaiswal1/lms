import {
  Bike,
  BookOpen,
  Brain,
  Briefcase,
  Coffee,
  Dumbbell,
  Droplet,
  Flower2,
  Footprints,
  GraduationCap,
  Heart,
  Leaf,
  Moon,
  Music,
  Palette,
  PenTool,
  PhoneOff,
  PiggyBank,
  Smile,
  Sun,
  Target,
  UtensilsCrossed,
  Users,
  Code2,
  type LucideIcon,
} from "lucide-react";

export const HABIT_ICONS: Partial<Record<string, LucideIcon>> = {
  dumbbell: Dumbbell,
  moon: Moon,
  "book-open": BookOpen,
  brain: Brain,
  droplet: Droplet,
  utensils: UtensilsCrossed,
  flower: Flower2,
  footprints: Footprints,
  "phone-off": PhoneOff,
  heart: Heart,
  music: Music,
  palette: Palette,
  code: Code2,
  "piggy-bank": PiggyBank,
  leaf: Leaf,
  sun: Sun,
  coffee: Coffee,
  "pen-tool": PenTool,
  target: Target,
  users: Users,
  briefcase: Briefcase,
  "graduation-cap": GraduationCap,
  bike: Bike,
  smile: Smile,
};

export const HABIT_ICON_OPTIONS = Object.entries(HABIT_ICONS).map(([value, Icon]) => ({ value, Icon: Icon as LucideIcon }));

export const MAX_CUSTOM_ICON_LENGTH = 16;

type ResolvedHabitIcon = { kind: "lucide"; Icon: LucideIcon } | { kind: "emoji"; value: string };

export function customHabitIcon(icon: string): ResolvedHabitIcon | null {
  if (!icon) return null;
  const Icon = HABIT_ICONS[icon];
  return Icon ? { kind: "lucide", Icon } : { kind: "emoji", value: icon };
}
