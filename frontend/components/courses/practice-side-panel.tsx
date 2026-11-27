import { FileText, History } from "lucide-react";
import { PracticeDescription } from "@/components/courses/practice-description";
import { PracticePanel } from "@/components/courses/practice-panel";
import { PracticeSubmissions } from "@/components/courses/practice-submissions";
import { PracticeTabs, type PracticeTab } from "@/components/courses/practice-tabs";
import type { PracticeHistory } from "@/lib/courses/use-practice-history";
import type { PracticeSideTab } from "@/lib/courses/use-practice-layout";
import type { PracticeProblem, PracticeSubmission } from "@/lib/courses/practice-types";

const TABS: readonly PracticeTab<PracticeSideTab>[] = [
  { value: "description", label: "Description", icon: FileText, iconClassName: "text-primary" },
  { value: "submissions", label: "Submissions", icon: History, iconClassName: "text-success" },
];

interface PracticeSidePanelProps {
  tab: PracticeSideTab;
  number: number;
  problem: PracticeProblem;
  solved: boolean;
  history: PracticeHistory;
  onTabChange: (tab: PracticeSideTab) => void;
  onUseCode: (submission: PracticeSubmission) => void;
}

export function PracticeSidePanel({ tab, number, problem, solved, history, onTabChange, onUseCode }: PracticeSidePanelProps) {
  return (
    <PracticePanel header={<PracticeTabs tabs={TABS} value={tab} onChange={onTabChange} />}>
      <div className="min-h-0 flex-1 overflow-y-auto p-4">
        {tab === "description"
          ? <PracticeDescription number={number} problem={problem} solved={solved} />
          : <PracticeSubmissions history={history} problemId={problem.id} onUseCode={onUseCode} />}
      </div>
    </PracticePanel>
  );
}
