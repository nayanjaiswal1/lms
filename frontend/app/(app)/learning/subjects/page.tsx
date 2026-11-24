import Link from "next/link";
import { BookOpen } from "lucide-react";
import { TimelineStrip } from "@/components/learning/timeline/timeline-strip";
import { ACCESS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";
import { getSubjects } from "@/lib/server/concepts";
import { requireAccess } from "@/lib/server/features";
import { requireAnyPermission } from "@/lib/server/permissions";

/** The interview/event timeline, then every subject with how much of it is due or weak. */
export default async function SubjectsPage() {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  await requireAccess(FEATURES.KNOWLEDGE_MEMORY);
  const subjects = await getSubjects();
  return (
    <>
      <TimelineStrip />
      {subjects.length === 0 ? (
        <div className="empty-state">
          <BookOpen aria-hidden className="empty-state-icon" />
          <p className="font-medium">No subjects yet.</p>
          <p className="text-sm text-muted-foreground">A subject appears once Claude teaches you a concept.</p>
        </div>
      ) : (
        <ul className="card-grid">
          {subjects.map((s) => (
            <li key={s.subject}>
              <Link className="card-base card-interactive block p-4" href={ROUTES.learningSubject(s.subject)}>
                <p className="truncate font-medium">{s.subject}</p>
                <p className="text-sm text-muted-foreground">
                  {s.concept_count} concepts
                  {s.due_count > 0 ? `, ${s.due_count} due` : ""}
                  {s.weak_count > 0 ? `, ${s.weak_count} weak` : ""}
                </p>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}
