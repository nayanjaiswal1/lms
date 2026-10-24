import Link from "next/link";
import { Users } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import type { Batch } from "@/lib/server/batches";
import { BatchAvatar } from "@/components/batches/batch-avatar";
import ROUTES from "@/lib/routes";

export function MentorBatchList({ batches }: { batches: Batch[] }) {
  if (batches.length === 0) {
    return (
      <div className="empty-state py-16">
        <Users aria-hidden className="h-12 w-12 text-muted-foreground" />
        <p className="mt-3 text-sm text-muted-foreground">You are not assigned to any batches yet.</p>
      </div>
    );
  }

  return (
    <ol aria-label="Batches" className="flex flex-col gap-3">
      {batches.map((batch) => (
        <li key={batch.id}>
          <Link className="card-interactive flex items-center gap-4 p-5" href={ROUTES.batch(batch.id)}>
            <BatchAvatar batchId={batch.id} imageUrl={batch.image_url} name={batch.name} />
            <div className="flex flex-1 flex-col gap-1">
              <div className="flex items-center gap-2">
                <span className="font-medium">{batch.name}</span>
                <Badge variant={batch.status === "active" ? "default" : "secondary"}>
                  {batch.status}
                </Badge>
              </div>
              {batch.description && (
                <p className="line-clamp-1 text-sm text-muted-foreground">{batch.description}</p>
              )}
              {batch.starts_at && (
                <p className="text-xs text-muted-foreground">
                  {new Date(batch.starts_at).toLocaleDateString()}
                  {batch.ends_at && ` – ${new Date(batch.ends_at).toLocaleDateString()}`}
                </p>
              )}
            </div>
          </Link>
        </li>
      ))}
    </ol>
  );
}
