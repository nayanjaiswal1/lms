import "@/components/diary/diary-theme.css";
import { DiaryViewSwitch } from "@/components/diary/diary-view-switch";
import { DIARY_VIEWS } from "@/lib/diary/views";

export default function DiaryLayout({ children }: { children: React.ReactNode }) {
  return (
    <>
      <DiaryViewSwitch views={[...DIARY_VIEWS]} />
      {children}
    </>
  );
}
