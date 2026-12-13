"use client";

import { RadioGroup, RadioGroupItem } from "@nayanjaiswal1/kit/ui/radio-group";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { cn } from "@/lib/utils";
import { InlineText, PromptRenderer } from "@/components/shared/prompt-renderer";

interface MCQQuestionContent {
  prompt: string;
  multiple: boolean;
  options: { id: string; text: string }[];
}

interface MCQQuestionProps {
  content: MCQQuestionContent;
  selected: string[];
  onToggle: (optionId: string, multiple: boolean) => void;
}

export function MCQQuestion({ content, selected, onToggle }: MCQQuestionProps) {
  return (
    <div className="flex flex-col gap-6">
      <PromptRenderer text={content.prompt} />

      {content.multiple ? (
        <div className="flex flex-col gap-3">
          <p className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
            Select all that apply
          </p>
          {content.options.map((opt) => (
            <Label
              className={cn(
                "flex cursor-pointer items-start gap-3 rounded-lg border p-4 font-normal shadow-card transition-all duration-fast",
                selected.includes(opt.id)
                  ? "border-primary bg-primary/5 shadow-raised"
                  : "border-border bg-card hover:border-primary/40",
              )}
              htmlFor={`opt-${opt.id}`}
              key={opt.id}
            >
              <Checkbox
                checked={selected.includes(opt.id)}
                className="mt-0.5 shrink-0"
                id={`opt-${opt.id}`}
                onCheckedChange={() => onToggle(opt.id, true)}
              />
              <span className="text-sm leading-relaxed"><InlineText text={opt.text} /></span>
            </Label>
          ))}
        </div>
      ) : (
        <RadioGroup
          className="gap-3"
          value={selected[0] ?? ""}
          onValueChange={(v) => onToggle(v, false)}
        >
          {content.options.map((opt) => (
            <Label
              className={cn(
                "flex cursor-pointer items-start gap-3 rounded-lg border p-4 font-normal shadow-card transition-all duration-fast",
                selected[0] === opt.id
                  ? "border-primary bg-primary/5 shadow-raised"
                  : "border-border bg-card hover:border-primary/40",
              )}
              htmlFor={`opt-${opt.id}`}
              key={opt.id}
            >
              <RadioGroupItem className="mt-0.5 shrink-0" id={`opt-${opt.id}`} value={opt.id} />
              <span className="text-sm leading-relaxed"><InlineText text={opt.text} /></span>
            </Label>
          ))}
        </RadioGroup>
      )}
    </div>
  );
}
