"use client";

import dynamic from "next/dynamic";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import type { Contest } from "@/lib/contests/types";

const ContestForm = dynamic(() => import("@/components/contests/contest-form").then((m) => m.ContestForm), {
  ssr: false,
  loading: () => <Skeleton className="h-96 w-full" />,
});

interface ContestFormLoaderProps {
  contest: Contest | null;
}

export function ContestFormLoader({ contest }: ContestFormLoaderProps) {
  return <ContestForm contest={contest} />;
}
