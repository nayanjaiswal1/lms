import type { Metadata } from "next";
import { OFFSET_PAGE_SIZE, offsetPage } from "@nayanjaiswal1/kit/lib/pagination";
import { loadMoreQuestionsAction } from "./actions";
import { FileQuestion } from "lucide-react";

import { getCategories, getQuestions, getQuestionUsage } from "@/lib/assessments/server";
import { QuestionBankPanel } from "@/app/(app)/question-bank/question-bank-panel";
import { QuestionList } from "@/app/(app)/question-bank/question-list";
import { isQuestionTypeFilter } from "@/lib/assessments/question-type-filter";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export const metadata: Metadata = {
  title: "Question bank",
  description: "Author and manage MCQ and coding questions.",
};

interface QuestionBankPageProps {
  searchParams: Promise<{ search?: string; type?: string }>;
}

export default async function QuestionBankPage({ searchParams }: QuestionBankPageProps) {
  const { search, type: rawType } = await searchParams;
  const query = search?.trim() ?? "";
  const type = isQuestionTypeFilter(rawType) ? rawType : "";
  const filter = new URLSearchParams();
  if (query) filter.set("search", query);
  if (type) filter.set("type", type);

  const [{ questions, total }, categories, usage] = await Promise.all([
    getQuestions(`?limit=${OFFSET_PAGE_SIZE}&${filter}`),
    getCategories(),
    getQuestionUsage(),
  ]);

  return (
    <div className="page-container">
      <PageHeader title="Question bank" description={<p className="page-description">{total} reusable questions across your organization.</p>}>
        <QuestionBankPanel categories={categories} />
      </PageHeader>

      {questions.length === 0 && !query && !type ? (
        <div className="empty-state mt-10">
          <FileQuestion aria-hidden className="h-10 w-10 text-muted-foreground" />
          <p className="mt-3 font-medium">No questions yet</p>
          <p className="text-sm text-muted-foreground">Create your first MCQ or coding question to build assessments.</p>
        </div>
      ) : (
        <div className="mt-8">
          <QuestionList categories={categories} loadMore={loadMoreQuestionsAction.bind(null, query, type)} page={offsetPage(questions)} total={total} usage={usage} />
        </div>
      )}
    </div>
  );
}
