import "@/components/diary/diary-theme.css";
import { DiaryViewSwitch } from "@/components/diary/diary-view-switch";
import { DIARY_VIEWS } from "@/lib/diary/views";

// Diary and Learning Journal are two views of one page: the switch sits in
// this layout so it persists (and animates) across /diary, /diary/<date> and
// /diary/journal. Each view's page still guards its own permission.
export default function DiaryLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <DiaryViewSwitch views={[...DIARY_VIEWS]} />
      {children}
    </>
  );
}
