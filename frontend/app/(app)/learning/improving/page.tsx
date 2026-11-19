import { ViewPage, type LearningSearchParams } from "@/app/(app)/learning/_components/view-page";
import ROUTES from "@/lib/routes";

export default function Page({ searchParams }: { searchParams: LearningSearchParams }) {
  return <ViewPage basePath={ROUTES.LEARNING_IMPROVING} searchParams={searchParams} view="improving" />;
}
