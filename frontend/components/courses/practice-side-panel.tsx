import { BookOpenCheck, FileText, History } from "lucide-react";
import { PracticeDescription } from "@/components/courses/practice-description";
import { PracticeEditorial } from "@/components/courses/practice-editorial";
import { PracticePanel } from "@/components/courses/practice-panel";
import { PracticeSubmissions } from "@/components/courses/practice-submissions";
import { PracticeTabs, type PracticeTab } from "@/components/courses/practice-tabs";
import type { PracticeHistory } from "@/lib/courses/use-practice-history";
import type { PracticeSideTab } from "@/lib/courses/use-practice-layout";
import type { PracticeProblem, PracticeSubmission } from "@/lib/courses/practice-types";

const TABS: readonly PracticeTab<PracticeSideTab>[] = [
  { value: "description", label: "Description", icon: FileText, iconClassName: "text-primary" },
  { value: "editorial", label: "Editorial", icon: BookOpenCheck, iconClassName: "text-primary" },
  { value: "submissions", label: "Submissions", icon: History, iconClassName: "text-success" },
];

interface PracticeSidePanelProps {
  tab: PracticeSideTab;
  number: number;
  problem: PracticeProblem;
  solved: boolean;
  attempts: number;
  history: PracticeHistory;
  onTabChange: (tab: PracticeSideTab) => void;
  onUseCode: (submission: PracticeSubmission) => void;
}

export function PracticeSidePanel({ tab, number, problem, solved, attempts, history, onTabChange, onUseCode }: PracticeSidePanelProps) {
  const current = tab === "editorial" && !problem.editorial ? "description" : tab;
  const tabs = problem.editorial ? TABS : TABS.filter((t) => t.value !== "editorial");
  return (
    <PracticePanel header={<PracticeTabs tabs={tabs} value={current} onChange={onTabChange} />}>
      <div className="min-h-0 flex-1 overflow-y-auto p-4">
        {current === "description" && <PracticeDescription key={problem.id} number={number} problem={problem} solved={solved} />}
        {current === "editorial" && problem.editorial && (
          <PracticeEditorial attempts={attempts} key={problem.id} problemId={problem.id} solved={solved} state={problem.editorial} />
        )}
        {current === "submissions" && <PracticeSubmissions history={history} problemId={problem.id} onUseCode={onUseCode} />}
      </div>
    </PracticePanel>
  );
}
