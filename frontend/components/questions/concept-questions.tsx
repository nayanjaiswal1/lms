import Link from "next/link";
import { QuestionLink, topicHref } from "@/components/questions/bits";
import { learningAccess, listQuestions } from "@/lib/server/questions";

const LIMIT = 8;

export async function ConceptQuestions({ concept }: { concept: string }) {
  if (!(await learningAccess()).questions) return null;
  const { questions, has_more } = await listQuestions({ topic: concept, limit: LIMIT });
  if (questions.length === 0) return null;
  return (
    <section className="card-base p-4">
      <h2 className="section-title">Questions</h2>
      <ul className="mt-1 flex flex-col divide-y">
        {questions.map((q) => <QuestionLink key={q.id} q={q} />)}
      </ul>
      {has_more && <Link className="mt-2 inline-block text-sm text-primary hover:underline" href={topicHref(concept)}>View all</Link>}
    </section>
  );
}
