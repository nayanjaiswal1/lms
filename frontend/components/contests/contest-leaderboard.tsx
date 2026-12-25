import { cn } from "@/lib/utils";
import { problemLetter, type BoardRow, type ContestBoard, type ContestScoring } from "@/lib/contests/types";

interface ContestLeaderboardProps {
  board: ContestBoard;
  scoring: ContestScoring;
  meId: string | null;
}

function Row({ row, scoring, me }: { row: BoardRow; scoring: ContestScoring; me: boolean }) {
  return (
    <tr className={cn("border-t border-border", me && "bg-muted")}>
      <td className="px-3 py-2 font-semibold tabular-nums">{row.rank}</td>
      <td className="max-w-48 truncate px-3 py-2">{row.name}{me && <span className="ml-1 text-xs text-muted-foreground">(you)</span>}</td>
      <td className="px-3 py-2 text-right tabular-nums">{scoring === "icpc" ? row.solved : row.score}</td>
      <td className="px-3 py-2 text-right tabular-nums">{scoring === "icpc" ? row.penalty_minutes : row.solved}</td>
      {row.cells.map((c) => (
        <td className="px-3 py-2 text-center text-xs tabular-nums" key={c.problem_id}>
          {c.solved ? (
            <span className="font-semibold text-success">+{c.attempts > 1 ? c.attempts - 1 : ""}<span className="block font-normal text-muted-foreground">{c.minute}m</span></span>
          ) : c.attempts > 0 ? (
            <span className="text-destructive">−{c.attempts}</span>
          ) : (
            <span className="text-muted-foreground">·</span>
          )}
        </td>
      ))}
    </tr>
  );
}

export function ContestLeaderboard({ board, scoring, meId }: ContestLeaderboardProps) {
  if (board.rows.length === 0) {
    return <p className="text-sm text-muted-foreground">No one has submitted yet.</p>;
  }
  const meOffBoard = board.me && !board.rows.some((r) => r.user_id === board.me?.user_id);
  return (
    <div className="space-y-3">
      {board.frozen && <p className="text-sm text-muted-foreground">The scoreboard is frozen. Final standings appear when the contest ends.</p>}
      <div className="table-responsive card-base p-0">
        <table className="w-full text-sm">
          <caption className="sr-only">Contest standings</caption>
          <thead className="text-xs text-muted-foreground">
            <tr>
              <th className="px-3 py-2 text-left" scope="col">#</th>
              <th className="px-3 py-2 text-left" scope="col">Name</th>
              <th className="px-3 py-2 text-right" scope="col">{scoring === "icpc" ? "Solved" : "Score"}</th>
              <th className="px-3 py-2 text-right" scope="col">{scoring === "icpc" ? "Penalty" : "Solved"}</th>
              {board.problems.map((p) => (
                <th className="px-3 py-2 text-center" key={p.id} scope="col" title={p.title}>{problemLetter(p.position)}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {board.rows.map((r) => <Row key={r.user_id} me={r.user_id === meId} row={r} scoring={scoring} />)}
            {meOffBoard && board.me && <Row me row={board.me} scoring={scoring} />}
          </tbody>
        </table>
      </div>
      {board.total > board.rows.length && <p className="text-xs text-muted-foreground">Showing the top {board.rows.length} of {board.total}.</p>}
    </div>
  );
}
