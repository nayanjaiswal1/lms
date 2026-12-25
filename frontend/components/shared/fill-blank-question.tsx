"use client";

import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { PromptRenderer } from "@/components/shared/prompt-renderer";

interface FillBlankQuestionProps {
  id: string;
  prompt: string;
  blankCount: number;
  values: string[];
  onChange: (values: string[]) => void;
}

export function FillBlankQuestion({ id, prompt, blankCount, values, onChange }: FillBlankQuestionProps) {
  const filled = Array.from({ length: blankCount }, (_, i) => values[i] ?? "");
  return (
    <div className="flex flex-col gap-6">
      <PromptRenderer text={prompt} />
      <div className="grid gap-4 sm:grid-cols-2">
        {filled.map((value, i) => (
          <div className="flex flex-col gap-2" key={i}>
            <Label htmlFor={`${id}-blank-${i}`}>{blankCount === 1 ? "Your answer" : `Blank ${i + 1}`}</Label>
            <Input
              autoCapitalize="off"
              autoComplete="off"
              className="font-mono"
              id={`${id}-blank-${i}`}
              maxLength={200}
              spellCheck={false}
              value={value}
              onChange={(e) => onChange(filled.map((v, j) => (j === i ? e.target.value : v)))}
            />
          </div>
        ))}
      </div>
    </div>
  );
}
