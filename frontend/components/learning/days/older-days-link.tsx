import Link from "next/link";

import { Button } from "@nayanjaiswal1/kit/ui/button";

export function OlderDaysLink({ href }: { href: string }) {
  return (
    <div className="flex justify-center">
      <Button asChild variant="outline">
        <Link href={href}>Older days</Link>
      </Button>
    </div>
  );
}
