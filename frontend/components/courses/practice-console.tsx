import { Loader2, SquareCheck, SquareTerminal } from "lucide-react";
import { PracticePanel } from "@/components/courses/practice-panel";
import { PracticeResult } from "@/components/courses/practice-result";
import { PracticeTabs, type PracticeTab } from "@/components/courses/practice-tabs";
import { PracticeTestcases } from "@/components/courses/practice-testcases";
import type { PracticeRun } from "@/lib/courses/use-practice-run";
import type { StudentCodingContent } from "@/lib/assessments/types";

const TABS: readonly PracticeTab<PracticeRun["tab"]>[] = [
  { value: "testcase", label: "Testcase", icon: SquareCheck, iconClassName: "text-success" },
  { value: "result", label: "Test Result", icon: SquareTerminal, iconClassName: "text-success" },
];

interface PracticeConsoleProps {
  run: PracticeRun;
  sampleCases: StudentCodingContent["sample_cases"];
  onTabChange: (tab: PracticeRun["tab"]) => void;
}

function resultBody(run: PracticeRun, sampleCases: PracticeConsoleProps["sampleCases"]) {
  if (run.running) {
    return (
      <output className="flex items-center gap-2 text-sm text-muted-foreground">
        <Loader2 aria-hidden className="h-4 w-4 animate-spin" />
        {run.kind === "submit" ? "Judging…" : "Running…"}
      </output>
    );
  }
  if (run.error) return <p className="text-sm text-destructive" role="alert">{run.error}</p>;
  if (!run.result) return <p className="py-6 text-center text-sm text-muted-foreground">You must run your code first</p>;
  // A submit result includes hidden cases, whose order doesn't line up with the
  // samples, so its cases are shown without sample input.
  return (
    <>
      {run.cached && <output className="mb-3 block text-sm text-muted-foreground">Same code as an earlier run, so this is that result.</output>}
      <PracticeResult result={run.result} sampleCases={run.kind === "run" ? sampleCases : []} verdict={run.verdict} />
    </>
  );
}

export function PracticeConsole({ run, sampleCases, onTabChange }: PracticeConsoleProps) {
  return (
    <PracticePanel header={<PracticeTabs tabs={TABS} value={run.tab} onChange={onTabChange} />}>
      <div className="min-h-0 flex-1 overflow-y-auto p-4">
        {run.tab === "testcase"
          ? <PracticeTestcases key={run.problemId} sampleCases={sampleCases} />
          : resultBody(run, sampleCases)}
      </div>
    </PracticePanel>
  );
}
