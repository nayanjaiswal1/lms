import { SubmissionRow } from "@/components/workspace/project/submission-row";
import type { ProjectCheckpoint, ProjectTeam, ProjectTeamCheckpoint } from "@/lib/workspace/project-types";

interface CheckpointSubmissionsProps {
  checkpoint: ProjectCheckpoint;
  submissions: ProjectTeamCheckpoint[];
  teamsById: Record<string, ProjectTeam>;
  requiredApprovals: number;
}

export function CheckpointSubmissions({
  checkpoint,
  submissions,
  teamsById,
  requiredApprovals,
}: CheckpointSubmissionsProps) {
  if (submissions.length === 0) {
    return <p className="text-xs text-muted-foreground">No team has submitted against this checkpoint yet.</p>;
  }

  return (
    <div className="flex flex-col gap-3">
      {submissions.map((submission) => (
        <SubmissionRow
          checkpoint={checkpoint}
          key={submission.id}
          requiredApprovals={requiredApprovals}
          submission={submission}
          teamName={teamsById[submission.team_id]?.name ?? "Unknown team"}
        />
      ))}
    </div>
  );
}
