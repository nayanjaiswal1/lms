import { PERMISSIONS } from "@/lib/auth/permission-codes";

/** The two views under /diary; each keeps its own permission. Saved on the account as ui_prefs.diary_view. */
export const DIARY_VIEWS = ["diary", "journal"] as const;
export type DiaryView = (typeof DIARY_VIEWS)[number];

export const DIARY_VIEW_PERMISSION: Record<DiaryView, string> = {
  diary: PERMISSIONS.CONTENT.DIARY,
  journal: PERMISSIONS.CONTENT.LEARNING_JOURNAL,
};
