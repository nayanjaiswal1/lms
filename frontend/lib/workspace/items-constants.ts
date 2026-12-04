import {
  Bug,
  Bookmark,
  CircleDot,
  Flag,
  ListTree,
} from "lucide-react";
import type {
  BugSeverity,
  DocStatus,
  ItemPriority,
  ItemStatus,
  ItemType,
} from "@/lib/workspace/types";

type Variant = "default" | "secondary" | "destructive" | "outline";

export const ITEM_TYPE_LABEL: Record<ItemType, string> = {
  epic: "Epic",
  feature: "Feature",
  task: "Task",
  bug: "Bug",
  subtask: "Subtask",
};

export const ITEM_TYPE_ICON: Record<ItemType, typeof Bug> = {
  epic: Bookmark,
  feature: Flag,
  task: CircleDot,
  bug: Bug,
  subtask: ListTree,
};

export const ITEM_STATUS_LABEL: Record<ItemStatus, string> = {
  todo: "To do",
  in_progress: "In progress",
  in_review: "In review",
  testing: "Testing",
  done: "Done",
  blocked: "Blocked",
  reopened: "Reopened",
  wont_do: "Won't do",
};

export const ITEM_STATUS_VARIANT: Record<ItemStatus, Variant> = {
  todo: "outline",
  in_progress: "secondary",
  in_review: "secondary",
  testing: "secondary",
  done: "default",
  blocked: "destructive",
  reopened: "destructive",
  wont_do: "outline",
};

export const BOARD_STATUSES: ItemStatus[] = ["todo", "in_progress", "in_review", "testing", "done", "blocked", "reopened"];

export const ITEM_PRIORITY_VARIANT: Record<ItemPriority, Variant> = {
  low: "outline",
  medium: "secondary",
  high: "default",
  urgent: "destructive",
};

export const BUG_SEVERITY_VARIANT: Record<BugSeverity, Variant> = {
  S1: "destructive",
  S2: "destructive",
  S3: "secondary",
  S4: "outline",
};

export const DOC_STATUS_LABEL: Record<DocStatus, string> = {
  draft: "Draft",
  in_review: "In review",
  changes_requested: "Changes requested",
  approved: "Approved",
};

export const PARENT_TYPE_OPTIONS: Record<ItemType, ItemType[]> = {
  epic: [],
  feature: ["epic"],
  task: ["feature"],
  bug: ["epic", "feature"],
  subtask: ["task", "bug"],
};

export const PARENT_REQUIRED: Record<ItemType, boolean> = {
  epic: false,
  feature: true,
  task: true,
  bug: false,
  subtask: true,
};

export const TRANSITION_NEEDS_REASON = new Set<ItemStatus>(["blocked", "wont_do", "reopened"]);
