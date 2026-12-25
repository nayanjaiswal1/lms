"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";

export function PrintButton() {
  return <Button className="print:hidden" variant="outline" onClick={() => window.print()}>Print or save as PDF</Button>;
}
