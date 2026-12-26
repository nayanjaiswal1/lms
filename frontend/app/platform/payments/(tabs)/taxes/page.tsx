import type { Metadata } from "next";
import { getTaxRates } from "@/lib/billing/server";
import { TaxRates } from "./tax-rates";

export const metadata: Metadata = { title: "Taxes · Platform" };

export default async function TaxesPage() {
  return (
    <div className="flex flex-col gap-6">
      <p className="text-sm text-muted-foreground">
        Tax is added on top of the price at checkout. While any rate is on, buyers must give a billing address. To change a rate, add a new one and turn the old one off. Past invoices never change.
      </p>
      <TaxRates page={await getTaxRates()} />
    </div>
  );
}
