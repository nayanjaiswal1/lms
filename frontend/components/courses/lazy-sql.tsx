"use client";

import dynamic from "next/dynamic";

import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

// The SQL widgets pull in sql.js; load it only on lessons that actually contain one.
const loading = () => <Skeleton className="h-40 w-full" />;

export const LessonSqlRunner = dynamic(() => import("@/components/courses/lesson-sql-runner").then((m) => m.LessonSqlRunner), { ssr: false, loading });
export const LessonSqlChallenge = dynamic(() => import("@/components/courses/lesson-sql-challenge").then((m) => m.LessonSqlChallenge), { ssr: false, loading });
export const LessonSqlCheckQuestion = dynamic(() => import("@/components/courses/lesson-sql-check-question").then((m) => m.LessonSqlCheckQuestion), { ssr: false, loading });
