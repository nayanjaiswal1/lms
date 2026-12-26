"use client";

import { useState } from "react";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@nayanjaiswal1/kit/ui/select";
import { callStackAt } from "@/lib/algo-visualizer/core/call-stack";
import { narrateStep } from "@/lib/algo-visualizer/core/narrate";
import { DEFAULT_POINTER_NAMES } from "@/lib/algo-visualizer/core/pointer-detect";
import type { LanguageId } from "@/lib/algo-visualizer/core/types";
import { withDriver } from "@/lib/algo-visualizer/core/auto-driver";
import {
  LANGUAGE_LIST,
  runTrace,
} from "@/lib/algo-visualizer/languages/registry";
import { SAMPLES } from "@/lib/algo-visualizer/samples";
import { CodeView } from "./code-view";
import { LivePreviewPanel } from "./live-preview-panel";
import { PlaybackControls } from "./playback-controls";
import { ResultConsole } from "./result-console";
import { VisualizerPanels } from "./visualizer-panels";
import { useVisualizerState } from "./use-visualizer-state";

const CUSTOM_SAMPLE = "custom";
const NO_OPS = { compares: 0, writes: 0, swaps: 0 };
interface SourceState {
  language: LanguageId;
  code: string;
  sampleName: string;
}

function firstSample(language: LanguageId): SourceState {
  const sample = SAMPLES[language][0];
  return { language, code: sample.code, sampleName: sample.name };
}

export function AlgoVisualizerPageContent() {
  const [source, setSource] = useState<SourceState>(() =>
    firstSample("python"),
  );
  const [ranCode, setRanCode] = useState(() => source.code);
  const dirty = source.code !== ranCode;
  const visualizer = useVisualizerState(() =>
    runTrace(source.code, source.language),
  );
  const { state } = visualizer;

  const currentStep = state.steps[state.currentIndex] as
    (typeof state.steps)[number] | undefined;
  const prevStep = state.steps[state.currentIndex - 1] as
    (typeof state.steps)[number] | undefined;
  const visitedLines = new Set(
    state.steps.slice(0, state.currentIndex + 1).map((s) => s.line),
  );
  const printedCount = currentStep?.outputLen ?? 0;
  const narration = currentStep
    ? narrateStep(
        prevStep?.locals,
        currentStep,
        source.code.split("\n")[currentStep.line - 1] ?? "",
      )
    : { phase: "Idle", caption: "Run the code to begin." };
  const currentSample = SAMPLES[source.language].find(
    (s) => s.name === source.sampleName,
  );

  function load(next: SourceState) {
    setSource(next);
    setRanCode(next.code);
    visualizer.load(runTrace(next.code, next.language));
  }

  function runAndPlay() {
    load({
      ...source,
      code: withDriver(source.code, source.language),
      sampleName: CUSTOM_SAMPLE,
    });
    visualizer.togglePlay();
  }

  function handleSampleChange(sampleName: string) {
    if (sampleName === CUSTOM_SAMPLE) {
      setSource({ ...source, sampleName });
      return;
    }
    const sample = SAMPLES[source.language].find((s) => s.name === sampleName);
    if (sample)
      load({ language: source.language, code: sample.code, sampleName });
  }

  return (
    <div className="page-container flex max-w-none flex-col gap-3 lg:h-[calc(100dvh-var(--header-height)-4rem)]">
      <VisualizerPanels
        code={
          <CodeView
            code={source.code}
            foldComments={!dirty && state.steps.length > 0}
            currentLine={dirty ? null : (currentStep?.line ?? null)}
            language={source.language}
            visitedLines={dirty ? new Set<number>() : visitedLines}
            onChange={(code) =>
              setSource({ ...source, code, sampleName: CUSTOM_SAMPLE })
            }
            toolbar={
              <>
                <Select
                  value={source.language}
                  onValueChange={(v) => load(firstSample(v as LanguageId))}
                >
                  <SelectTrigger aria-label="Language" className="h-7 w-28 text-xs">
                    <SelectValue>{LANGUAGE_LIST.find((l) => l.id === source.language)?.label}</SelectValue>
                  </SelectTrigger>
                  <SelectContent>
                    {LANGUAGE_LIST.map((lang) => (
                      <SelectItem key={lang.id} value={lang.id}>
                        {lang.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Select
                  value={source.sampleName}
                  onValueChange={handleSampleChange}
                >
                  <SelectTrigger aria-label="Sample" className="h-7 w-40 text-xs">
                    <SelectValue>{source.sampleName === CUSTOM_SAMPLE ? "Custom code" : source.sampleName}</SelectValue>
                  </SelectTrigger>
                  <SelectContent>
                    {SAMPLES[source.language].map((sample) => (
                      <SelectItem key={sample.name} value={sample.name}>
                        {sample.name}
                      </SelectItem>
                    ))}
                    <SelectItem value={CUSTOM_SAMPLE}>Custom code</SelectItem>
                  </SelectContent>
                </Select>
              </>
            }
          />
        }
        preview={
          <LivePreviewPanel
            caption={narration.caption}
            footer={
              <PlaybackControls
                currentIndex={state.currentIndex}
                playing={state.playing}
                speedMs={state.speedMs}
                total={state.steps.length}
                onFirst={visualizer.first}
                onLast={visualizer.last}
                onNext={visualizer.next}
                onPrev={visualizer.prev}
                onReset={visualizer.first}
                onSeek={visualizer.seek}
                onSpeedChange={visualizer.setSpeed}
                runnable={dirty}
                onTogglePlay={dirty ? runAndPlay : visualizer.togglePlay}
              />
            }
            key={state.runId}
            locals={currentStep?.locals ?? {}}
            phase={narration.phase}
            pointerNames={DEFAULT_POINTER_NAMES}
            prevLocals={prevStep?.locals}
            stepIndex={state.currentIndex}
            steps={state.steps}
          />
        }
        console={
          <ResultConsole
            sample={currentSample}
            dirty={dirty}
            error={state.error}
            lines={state.outputLines}
            printed={printedCount}
            linesRun={visitedLines.size}
            locals={currentStep?.locals ?? {}}
            ops={currentStep?.ops ?? NO_OPS}
            stack={callStackAt(state.steps, state.currentIndex)}
            atEnd={state.currentIndex >= state.steps.length - 1}
            total={state.steps.length}
          />
        }
      />
    </div>
  );
}
