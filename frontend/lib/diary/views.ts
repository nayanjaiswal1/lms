export const DIARY_VIEWS = ["diary", "journal"] as const;
export type DiaryView = (typeof DIARY_VIEWS)[number];
