"use client";

import { parseAsString, useQueryState } from "nuqs";
import { PracticeConsole } from "@/components/courses/practice-console";
import { PracticeEditor } from "@/components/courses/practice-editor";
import { PracticeEditorTools } from "@/components/courses/practice-editor-tools";
import { PracticeEditorWindow } from "@/components/courses/practice-editor-window";
import { PracticePanels } from "@/components/courses/practice-panels";
import { PracticeNav } from "@/components/courses/practice-nav";
import { PracticeNavTools, type PracticeLessonLinks } from "@/components/courses/practice-nav-tools";
import { PracticeRunButtons } from "@/components/courses/practice-run-buttons";
import { PracticeSettingsDialog } from "@/components/courses/practice-settings-dialog";
import { PracticeSidePanel } from "@/components/courses/practice-side-panel";
import { PracticeTimer } from "@/components/courses/practice-timer";
import { useMediaQuery } from "@nayanjaiswal1/kit/hooks/use-media-query";
import { usePracticeBookmarks } from "@/lib/courses/use-practice-bookmarks";
import { usePracticeCodeActions } from "@/lib/courses/use-practice-code-actions";
import { usePracticeDrafts } from "@/lib/courses/use-practice-drafts";
import { usePracticeHistory } from "@/lib/courses/use-practice-history";
import { usePracticeLayout, type PracticeSideTab } from "@/lib/courses/use-practice-layout";
import { usePracticeRun } from "@/lib/courses/use-practice-run";
import { usePracticeSettings } from "@/lib/courses/use-practice-settings";
import { usePracticeShortcuts } from "@/lib/courses/use-practice-shortcuts";
import { usePracticeTimer } from "@/lib/courses/use-practice-timer";
import type { PracticeSettings } from "@/lib/courses/practice-settings";
import type { PracticeProblem } from "@/lib/courses/practice-types";

export interface PracticeWorkspaceProps {
  lesson: PracticeLessonLinks | null;
  contestId?: string;
  problems: PracticeProblem[];
  userId: string;
  savedSettings: PracticeSettings;
  streak: number | null;
  account: React.ReactNode;
  menu: React.ReactNode;
}

export function PracticeWorkspace({ lesson, contestId, problems, userId, savedSettings, streak, account, menu }: PracticeWorkspaceProps) {
  const [problemId, setProblemId] = useQueryState("problem", parseAsString);
  const view = usePracticeLayout();
  const { layout, patch, toggleDescription, resetPanels } = view;
  const bookmarks = usePracticeBookmarks(problems);
  const { settings, update } = usePracticeSettings(savedSettings);
  const arrangement = settings.practice_layout;
  const timer = usePracticeTimer();
  const isDesktop = useMediaQuery("(min-width: 1024px)");
  const drafts = usePracticeDrafts(userId);
  const { history, load } = usePracticeHistory(contestId);
  const practice = usePracticeRun((id) => void load(id), contestId);

  const index = Math.max(problems.findIndex((p) => p.id === problemId), 0);
  const problem = problems[index];
  const language = drafts.languageFor(problem);
  const code = drafts.codeFor(problem);
  const run = practice.runFor(problem.id);
  const solvedIds = new Set(problems.filter((p) => p.solved || practice.solved.has(p.id)).map((p) => p.id));

  const selectProblem = (id: string) => {
    void setProblemId(id);
    if (layout.sideTab === "submissions") void load(id);
  };
  const selectSideTab = (sideTab: PracticeSideTab) => {
    patch({ sideTab });
    if (sideTab === "submissions") void load(problem.id);
  };
  const execute = (kind: "run" | "submit") => void practice.execute(problem, kind, language, code);
  const codeActions = usePracticeCodeActions(drafts, problem, settings.practice_tab_size, contestId);

  usePracticeShortcuts(settings.practice_shortcuts === "on", {
    run: () => execute("run"),
    submit: () => execute("submit"),
    previous: () => index > 0 && selectProblem(problems[index - 1].id),
    next: () => index < problems.length - 1 && selectProblem(problems[index + 1].id),
    list: () => patch({ listOpen: true }),
    description: toggleDescription,
    reset: () => drafts.resetCode(problem),
    format: codeActions.format,
    timer: timer.toggle,
    settings: () => patch({ settingsOpen: true }),
  });

  const buttons = (
    <PracticeRunButtons
      pending={practice.running ? (run.running ? run.kind : "other") : null}
      onRun={() => execute("run")}
      onSubmit={() => execute("submit")}
    />
  );
  const inToolbar = settings.practice_buttons === "toolbar";
  const side = (
    <PracticeSidePanel
      attempts={practice.submitted.get(problem.id) ?? 0}
      history={history}
      number={index + 1}
      problem={problem}
      solved={solvedIds.has(problem.id)}
      tab={layout.sideTab}
      onTabChange={selectSideTab}
      onUseCode={(s) => {
        drafts.setLanguage(problem, s.language);
        drafts.setCodeIn(problem, s.language, s.code);
      }}
    />
  );
  const editor = (
    <PracticeEditor
      code={code}
      footer={inToolbar ? null : buttons}
      language={language}
      languages={problem.content.languages}
      settings={settings}
      tools={
        <PracticeEditorTools
          bookmarked={bookmarks.bookmarkedIds.has(problem.id)}
          onFormat={codeActions.format}
          onReset={() => drafts.resetCode(problem)}
          onRetrieveLast={() => void codeActions.retrieveLast()}
          onToggleBookmark={() => bookmarks.toggle(problem.id)}
        />
      }
      windowControls={
        isDesktop ? (
          <PracticeEditorWindow
            collapsed={layout.editorCollapsed}
            collapsible={arrangement === "default"}
            maximized={view.maximized}
            onToggleCollapsed={view.toggleEditor}
            onToggleMaximized={view.toggleMaximized}
          />
        ) : null
      }
      onCode={(next) => drafts.setCode(problem, next)}
      onLanguage={(next) => drafts.setLanguage(problem, next)}
      onReady={codeActions.onReady}
    />
  );
  const output = (
    <PracticeConsole
      run={run}
      sampleCases={problem.content.sample_cases}
      onTabChange={(tab) => practice.setTab(problem.id, tab)}
    />
  );

  return (
    <div className="fixed inset-0 z-overlay flex flex-col bg-background safe-inset">
      <PracticeNav
        bookmarkedIds={bookmarks.bookmarkedIds}
        center={inToolbar ? buttons : null}
        index={index}
        listOpen={layout.listOpen}
        menu={menu}
        problems={problems}
        solvedIds={solvedIds}
        tools={
          <PracticeNavTools
            account={account}
            layoutMenu={{
              arrangement,
              descriptionHidden: layout.sideHidden,
              onArrangement: (next) => {
                update({ practice_layout: next });
                resetPanels(next);
              },
              onToggleDescription: toggleDescription,
              onResetPanels: () => resetPanels(arrangement),
            }}
            lesson={lesson}
            streak={streak}
            timer={
              <PracticeTimer
                clock={timer.clock}
                minutes={settings.practice_timer_minutes}
                mode={settings.practice_timer}
                onReset={timer.reset}
                onToggle={timer.toggle}
                onToggleOpen={timer.toggleOpen}
              />
            }
            onOpenSettings={() => patch({ settingsOpen: true })}
          />
        }
        onListOpenChange={(listOpen) => patch({ listOpen })}
        onSelect={selectProblem}
      />
      <PracticePanels arrangement={arrangement} editor={editor} isDesktop={isDesktop} output={output} side={side} view={view} />
      <PracticeSettingsDialog
        open={layout.settingsOpen}
        settings={settings}
        onChange={update}
        onOpenChange={(settingsOpen) => patch({ settingsOpen })}
        onResetLayout={() => resetPanels("default")}
      />
    </div>
  );
}
