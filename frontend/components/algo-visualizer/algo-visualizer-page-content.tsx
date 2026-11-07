"use client";

import { Play } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { narrateStep } from "@/lib/algo-visualizer/core/narrate";
import { DEFAULT_POINTER_NAMES } from "@/lib/algo-visualizer/core/pointer-detect";
import type { LanguageId } from "@/lib/algo-visualizer/core/types";
import { withDriver } from "@/lib/algo-visualizer/core/auto-driver";
import {
  LANGUAGE_LIST,
  runTrace,
} from "@/lib/algo-visualizer/languages/registry";
import { SAMPLES, type Sample } from "@/lib/algo-visualizer/samples";
import { CodeView } from "./code-view";
import { LivePreviewPanel } from "./live-preview-panel";
import { PlaybackControls } from "./playback-controls";
import { ResultConsole } from "./result-console";
import { useVisualizerState } from "./use-visualizer-state";

const CUSTOM_SAMPLE = "custom";
// Same-shaped info bar for user code, so switching to custom never shifts the layout.
const CUSTOM_INFO: Sample = {
  name: CUSTOM_SAMPLE,
  tag: "Custom code",
  description: "Your own code — press Run & Visualize to step through it.",
  timeComplexity: "—",
  spaceComplexity: "—",
  code: "",
};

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
  const visibleOutput = state.outputLines.slice(0, currentStep?.outputLen ?? 0);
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
    <div className="page-container flex max-w-none flex-col gap-3 lg:h-[calc(100dvh-var(--header-height)-3rem)]">
      <div className="grid min-h-0 flex-1 grid-cols-1 gap-3 lg:grid-cols-2">
        <div className="h-96 min-h-0 lg:h-auto">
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
                  <SelectTrigger className="h-7 w-28 text-xs">
                    <SelectValue />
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
                  <SelectTrigger className="h-7 w-40 text-xs">
                    <SelectValue />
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
                {dirty && (
                  <Button
                    className="h-7 px-2 text-xs"
                    size="sm"
                    onClick={() =>
                      load({
                        ...source,
                        code: withDriver(source.code, source.language),
                        sampleName: CUSTOM_SAMPLE,
                      })
                    }
                  >
                    <Play aria-hidden className="h-3.5 w-3.5" /> Run & Visualize
                  </Button>
                )}
              </>
            }
          />
        </div>
        <div className="flex min-h-0 flex-col gap-3">
          <div className="h-96 min-h-0 lg:h-auto lg:flex-1">
            <LivePreviewPanel
              caption={narration.caption}
              footer={
                <PlaybackControls
                  currentIndex={state.currentIndex}
                  funcName={currentStep?.func ?? "<module>"}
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
                  onTogglePlay={visualizer.togglePlay}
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
          </div>

          <div className="h-56 shrink-0">
            <ResultConsole
              sample={currentSample ?? CUSTOM_INFO}
              dirty={dirty}
              error={state.error}
              lines={visibleOutput}
              linesRun={visitedLines.size}
              locals={currentStep?.locals ?? {}}
              step={state.steps.length === 0 ? 0 : state.currentIndex + 1}
              total={state.steps.length}
            />
          </div>
        </div>
      </div>
    </div>
  );
}
