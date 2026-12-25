import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import type { RegionalPricingCountry } from "@/lib/server/regional-pricing";

interface RegionalPricingTableProps {
  countries: RegionalPricingCountry[];
  enabled: boolean;
}

export function RegionalPricingTable({ countries, enabled }: RegionalPricingTableProps) {
  const discounted = countries.filter((c) => c.discount_pct > 0).sort((a, b) => b.discount_pct - a.discount_pct);

  return (
    <section className="card-base space-y-4 p-5">
      <div>
        <h2 className="section-title">Discounted countries</h2>
        <p className="text-sm text-muted-foreground">
          {enabled
            ? `${discounted.length} countries get a lower price. Every other country pays the full price.`
            : "Regional pricing is off: everyone pays the full price. This is what learners would see once it is on."}
        </p>
      </div>
      {discounted.length === 0 ? (
        <p className="empty-state text-muted-foreground">No country is below the minimum discount.</p>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="whitespace-nowrap">
                <th scope="col">Country</th>
                <th scope="col">Price factor</th>
                <th scope="col">Discount</th>
                <th scope="col">Learners pay</th>
              </tr>
            </thead>
            <tbody>
              {discounted.map((c) => (
                <tr className="whitespace-nowrap" key={c.code}>
                  <td>{c.code}</td>
                  <td>
                    {c.factor.toFixed(2)}
                    {c.factor !== c.default && <span className="ml-2 text-xs text-muted-foreground">override</span>}
                  </td>
                  <td>
                    {c.discount_pct}% off
                    {Math.round((1 - c.factor) * 100) > c.discount_pct && (
                      <span className="ml-2 text-xs text-muted-foreground">capped by maximum</span>
                    )}
                  </td>
                  <td>{100 - c.discount_pct}% of the price</td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}
    </section>
  );
}
