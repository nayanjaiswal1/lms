"use client";

import { useState } from "react";
import { ExperienceReportPrompt } from "@/components/assessments/experience-report-prompt";
import { FeedbackPrompt } from "@/components/feedback/feedback-prompt";

interface PostAttemptPromptsProps {
  attemptId: string;
  assessmentId: string;
  alreadyReportedExperience: boolean;
  alreadyRatedFeedback: boolean;
}

export function PostAttemptPrompts({
  attemptId,
  assessmentId,
  alreadyReportedExperience,
  alreadyRatedFeedback,
}: PostAttemptPromptsProps) {
  const [experienceDone, setExperienceDone] = useState(alreadyReportedExperience);

  if (!experienceDone) {
    return (
      <ExperienceReportPrompt
        alreadyResponded={alreadyReportedExperience}
        attemptId={attemptId}
        onDone={() => setExperienceDone(true)}
      />
    );
  }

  return <FeedbackPrompt alreadyResponded={alreadyRatedFeedback} subjectId={assessmentId} subjectType="assessment" />;
}
