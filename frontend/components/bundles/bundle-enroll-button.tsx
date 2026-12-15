"use client";

import { useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { enrollInBundleAction } from "@/lib/bundles/actions";

interface BundleEnrollButtonProps {
  bundleID: string;
  slug: string;
  paidCourseTitles: Record<string, string>;
}

export function BundleEnrollButton({ bundleID, slug, paidCourseTitles }: BundleEnrollButtonProps) {
  const [pending, startTransition] = useTransition();

  function handleClick() {
    startTransition(async () => {
      const result = await enrollInBundleAction(bundleID, slug);
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Could not enroll. Please try again.");
        return;
      }
      const { enrolled_course_ids: enrolled, requires_purchase_course_ids: paid, geo_restricted_course_ids: restricted } = result.data;
      if (enrolled.length > 0) {
        toast.success(`Enrolled in ${enrolled.length} course${enrolled.length === 1 ? "" : "s"}.`);
      }
      if (paid.length > 0) {
        const titles = paid.map((id) => paidCourseTitles[id] ?? "a course").join(", ");
        toast.info(`Purchase needed for: ${titles}. Open each course to buy it.`);
      }
      if (restricted.length > 0) {
        toast.info(`${restricted.length} course${restricted.length === 1 ? " is" : "s are"} not available in your country.`);
      }
      if (enrolled.length === 0 && paid.length === 0 && restricted.length === 0) {
        toast.info("You're already enrolled in every course here.");
      }
    });
  }

  return (
    <Button className="touch-target" disabled={pending} onClick={handleClick}>
      {pending ? "Enrolling…" : "Enroll in all"}
    </Button>
  );
}
