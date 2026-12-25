import { ENGLISH } from "@/lib/i18n/translate";
import type { Translate } from "@/lib/i18n/translate";

export function formatOptionalDate(iso: string | null | undefined, { t, intlLocale }: Pick<Translate, "t" | "intlLocale"> = ENGLISH): string {
  if (!iso) return t("Never");
  return new Date(iso).toLocaleDateString(intlLocale, { year: "numeric", month: "short", day: "numeric" });
}
