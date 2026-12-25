"use client";

import * as React from "react";
import type { SavedAnswer, StudentQuestion } from "@/lib/assessments/types";

export type MCQAnswer = { selected: string[] };
export type CodingAnswer = { language: string; code: string };
export type TranscriptAnswer = { transcript: string };
export type FillBlankAnswer = { blanks: string[] };
export type CodeOrderAnswer = { order: string[] };
export type AnswerValue = MCQAnswer | CodingAnswer | TranscriptAnswer | FillBlankAnswer | CodeOrderAnswer;

export function isAnswered(a: AnswerValue | undefined): boolean {
  if (!a) return false;
  if ("selected" in a) return a.selected.length > 0;
  if ("blanks" in a) return a.blanks.some((b) => b.trim().length > 0);
  if ("order" in a) return a.order.length > 0;
  if ("transcript" in a) return a.transcript.trim().length > 0;
  return a.code.trim().length > 0;
}

interface AnswersState {
  answers: Record<string, AnswerValue>;
  markedForReview: Record<string, boolean>;
  index: number;
  submitting: boolean;
}

type Action =
  | { kind: "toggleOption"; qid: string; optionId: string; multiple: boolean }
  | { kind: "setCode"; qid: string; code: string; language: string }
  | { kind: "setLanguage"; qid: string; language: string; starter: string }
  | { kind: "setTranscript"; qid: string; transcript: string }
  | { kind: "setAnswer"; qid: string; value: FillBlankAnswer | CodeOrderAnswer }
  | { kind: "clearAnswer"; qid: string }
  | { kind: "toggleMark"; qid: string }
  | { kind: "goto"; index: number }
  | { kind: "submitting"; value: boolean };

function reducer(state: AnswersState, action: Action): AnswersState {
  switch (action.kind) {
    case "toggleOption": {
      const current = (state.answers[action.qid] as MCQAnswer | undefined)?.selected ?? [];
      let selected: string[];
      if (action.multiple) {
        selected = current.includes(action.optionId)
          ? current.filter((id) => id !== action.optionId)
          : [...current, action.optionId];
      } else {
        selected = [action.optionId];
      }
      return { ...state, answers: { ...state.answers, [action.qid]: { selected } } };
    }
    case "setCode": {
      const prev = state.answers[action.qid] as CodingAnswer | undefined;
      return {
        ...state,
        answers: {
          ...state.answers,
          [action.qid]: { language: prev?.language ?? action.language, code: action.code },
        },
      };
    }
    case "setLanguage": {
      const prev = state.answers[action.qid] as CodingAnswer | undefined;
      return {
        ...state,
        answers: {
          ...state.answers,
          [action.qid]: { language: action.language, code: prev?.code || action.starter },
        },
      };
    }
    case "setTranscript":
      return {
        ...state,
        answers: { ...state.answers, [action.qid]: { transcript: action.transcript } },
      };
    case "setAnswer":
      return { ...state, answers: { ...state.answers, [action.qid]: action.value } };
    case "clearAnswer": {
      const { [action.qid]: _removed, ...rest } = state.answers;
      return { ...state, answers: rest };
    }
    case "toggleMark":
      return {
        ...state,
        markedForReview: {
          ...state.markedForReview,
          [action.qid]: !state.markedForReview[action.qid],
        },
      };
    case "goto":
      return { ...state, index: action.index };
    case "submitting":
      return { ...state, submitting: action.value };
  }
}

function strings(values: unknown[]): string[] {
  return values.filter((v): v is string => typeof v === "string");
}

function restoreAnswer(saved: SavedAnswer): AnswerValue | undefined {
  const raw = saved.answer;
  if (raw && typeof raw === "object") {
    const value = raw as Record<string, unknown>;
    if (Array.isArray(value.selected)) return { selected: strings(value.selected) };
    if (Array.isArray(value.blanks)) return { blanks: value.blanks.map((b) => (typeof b === "string" ? b : "")) };
    if (Array.isArray(value.order)) return { order: strings(value.order) };
    if (typeof value.code === "string" && typeof value.language === "string") {
      return { code: value.code, language: value.language };
    }
  }
  if (saved.transcript !== null) return { transcript: saved.transcript };
  return undefined;
}

function restoreState(saved: SavedAnswer[]): Pick<AnswersState, "answers" | "markedForReview"> {
  const answers: Record<string, AnswerValue> = {};
  const markedForReview: Record<string, boolean> = {};
  for (const row of saved) {
    const value = restoreAnswer(row);
    if (value) answers[row.assessment_question_id] = value;
    if (row.marked) markedForReview[row.assessment_question_id] = true;
  }
  return { answers, markedForReview };
}

export function useAnswers(questions: StudentQuestion[], saved: SavedAnswer[]) {
  const [state, dispatch] = React.useReducer(reducer, saved, (rows) => ({
    ...restoreState(rows),
    index: 0,
    submitting: false,
  }));

  const answeredCount = React.useMemo(
    () => questions.filter((q) => isAnswered(state.answers[q.assessment_question_id])).length,
    [questions, state.answers],
  );

  const markedCount = React.useMemo(
    () => Object.values(state.markedForReview).filter(Boolean).length,
    [state.markedForReview],
  );

  return { state, dispatch, answeredCount, markedCount };
}
