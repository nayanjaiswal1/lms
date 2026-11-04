/** The two views under /diary. Saved on the account as ui_prefs.diary_view. */
export const DIARY_VIEWS = ["diary", "journal"] as const;
export type DiaryView = (typeof DIARY_VIEWS)[number];
