import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { getShowcase } from "@/lib/cohort/server";

interface Props {
  params: Promise<{ orgSlug: string }>;
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { orgSlug } = await params;
  const data = await getShowcase(orgSlug).catch(() => null);
  return { title: data ? `Student projects at ${data.org_name}` : "Page not found" };
}

export default async function ShowcasePage({ params }: Props) {
  const { orgSlug } = await params;
  const data = await getShowcase(orgSlug).catch(() => null);
  if (!data) notFound();
  return (
    <main className="page-container py-10">
      <h1 className="page-title mb-6">Student projects at {data.org_name}</h1>
      {data.items.length === 0 ? (
        <p className="text-muted-foreground">No projects to show yet.</p>
      ) : (
        <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {data.items.map((p) => (
            <li className="card-base flex flex-col gap-2 p-5" key={p.id}>
              <h2 className="font-medium">{p.title}</h2>
              <p className="text-sm text-muted-foreground">{p.author} · {p.group}</p>
              {p.summary && <p className="line-clamp-6 whitespace-pre-wrap break-words text-sm">{p.summary}</p>}
              {p.link_url && (
                <a className="mt-auto text-sm text-primary underline underline-offset-2" href={p.link_url} rel="noopener noreferrer nofollow" target="_blank">
                  Open project
                </a>
              )}
            </li>
          ))}
        </ul>
      )}
    </main>
  );
}
