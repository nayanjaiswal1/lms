import "@/components/diary/diary-theme.css";
import { DiaryViewSwitch } from "@/components/diary/diary-view-switch";
import { getDiaryViews } from "@/lib/server/diary";

// Diary and Learning Journal are two views of one page: the switch sits in
// this layout so it persists (and animates) across /diary, /diary/<date> and
// /diary/journal. Each view's page still guards its own permission.
export default async function DiaryLayout({ children }: { children: React.ReactNode }) {
  const views = await getDiaryViews();
  return (
    <>
      {views.length > 1 && <DiaryViewSwitch views={views} />}
      {children}
    </>
  );
}
