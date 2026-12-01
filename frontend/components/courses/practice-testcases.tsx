"use client";

import { useState } from "react";
import { PracticeCasePills } from "@/components/courses/practice-case-pills";
import { PracticeField } from "@/components/courses/practice-field";
import type { StudentCodingContent } from "@/lib/assessments/types";

interface PracticeTestcasesProps {
  sampleCases: StudentCodingContent["sample_cases"];
}

export function PracticeTestcases({ sampleCases }: PracticeTestcasesProps) {
  const [selected, setSelected] = useState(0);
  const current = sampleCases[selected];
  return (
    <div className="flex flex-col gap-3">
      <PracticeCasePills count={sampleCases.length} selected={selected} onSelect={setSelected} />
      {current && <PracticeField label="Input" text={current.stdin} />}
      {current && <PracticeField label="Expected" text={current.expected} />}
    </div>
  );
}
