"use client";

import Link from "next/link";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { usePlanInterval } from "@/lib/subscriptions/use-plan-interval";

export function PlanLink({ href, name }: { href: string; name: string }) {
  const [interval] = usePlanInterval();
  return (
    <Button asChild className="mt-auto w-full">
      <Link href={`${href}?interval=${interval}`}>Choose {name}</Link>
    </Button>
  );
}
