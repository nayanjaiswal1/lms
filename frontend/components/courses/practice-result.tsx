"use client";

import { useState } from "react";
import { PracticeCasePills } from "@/components/courses/practice-case-pills";
import { PracticeField } from "@/components/courses/practice-field";
import { cn } from "@/lib/utils";
import type { RunResult, StudentCodingContent } from "@/lib/assessments/types";
import { PRACTICE_VERDICT_LABEL, type PracticeVerdict } from "@/lib/courses/practice-types";

interface PracticeResultProps {
  result: RunResult;
  /** Set on a submit; a run has no verdict of its own. */
  verdict: PracticeVerdict | null;
  sampleCases: StudentCodingContent["sample_cases"];
}

/** A run's verdict, by the rule the server applies to a submit: the first failing case decides. */
function runVerdict(result: RunResult): PracticeVerdict {
  if (result.status === "passed") return "accepted";
  if (result.status === "error") return "compile_error";
  const status = result.cases.find((c) => !c.passed)?.status;
  return status && status !== "accepted" ? status : "wrong_answer";
}

/** Verdict headline, one pill per case, then the picked case's input and output. Opens on the first failure. */
export function PracticeResult({ result, verdict, sampleCases }: PracticeResultProps) {
  const [selected, setSelected] = useState(() => Math.max(result.cases.findIndex((c) => !c.passed), 0));
  const shown = verdict ?? runVerdict(result);
  const current = result.cases[selected];
  const sample = sampleCases[selected];
  return (
    <div className="flex flex-col gap-3">
      <output className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <span className={cn("text-xl font-semibold", shown === "accepted" ? "text-success" : "text-destructive")}>
          {PRACTICE_VERDICT_LABEL[shown]}
        </span>
        <span className="text-sm tabular-nums text-muted-foreground">
          {result.tests_passed}/{result.tests_total} testcases passed
          {result.runtime_ms > 0 && `, runtime ${result.runtime_ms} ms`}
        </span>
      </output>
      {result.compile_output && <PracticeField label="Compile output" text={result.compile_output} />}
      <PracticeCasePills count={result.cases.length} passed={result.cases.map((c) => c.passed)} selected={selected} onSelect={setSelected} />
      {current?.hidden && <p className="text-sm text-muted-foreground">Hidden testcase: its input and output stay hidden.</p>}
      {sample && <PracticeField label="Input" text={sample.stdin} />}
      {current && !current.hidden && current.stdout !== undefined && <PracticeField label="Output" text={current.stdout} />}
      {sample && <PracticeField label="Expected" text={sample.expected} />}
      {current?.stderr && <PracticeField label="Stderr" text={current.stderr} />}
    </div>
  );
}
