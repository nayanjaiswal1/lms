import { StatusBadge } from "@/components/shared/status-badge";
import Link from "next/link";
import { notFound } from "next/navigation";
import { ACCESS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";
import { getConcepts } from "@/lib/server/concepts";
import { routeParam } from "@/lib/learning/notebook";
import { requireAccess } from "@/lib/server/features";
import { requireAnyPermission } from "@/lib/server/permissions";

export async function generateMetadata({ params }: { params: Promise<{ subject: string }> }) {
  return { title: routeParam((await params).subject) };
}

export default async function SubjectPage({ params }: { params: Promise<{ subject: string }> }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  await requireAccess(FEATURES.KNOWLEDGE_MEMORY);
  const subject = routeParam((await params).subject);
  const concepts = (await getConcepts()).filter((c) => c.subject === subject);
  if (concepts.length === 0) notFound();
  return (
    <>
      <div className="page-header">
        <div className="flex min-w-0 flex-col gap-1">
          <h2 className="page-title">{subject}</h2>
          <p className="page-description">{concepts.length} concepts</p>
        </div>
      </div>
      <ul className="flex flex-col gap-2">
        {concepts.map((c) => (
          <li key={c.concept}>
            <Link className="card-base card-interactive flex items-center justify-between gap-2 p-3" href={ROUTES.learningConcept(c.subject, c.concept)}>
              <span className="min-w-0 truncate font-medium">{c.label || c.concept}</span>
              <span className="flex shrink-0 items-center gap-2 text-sm text-muted-foreground">
                {c.due_count > 0 && <span>{c.due_count} due</span>}
                <StatusBadge status={c.status} />
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </>
  );
}
