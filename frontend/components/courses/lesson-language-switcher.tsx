import { LessonLanguageMenu } from "@/components/courses/lesson-language-menu";
import type { ModuleTranslation } from "@/lib/server/courses";

interface LessonLanguageSwitcherProps {
  basePath: string;
  translations: ModuleTranslation[];
  activeLocale: string | null;
}

function languageName(locale: string): string {
  try {
    return new Intl.DisplayNames([locale], { type: "language" }).of(locale) ?? locale;
  } catch {
    return locale;
  }
}

export function pickTranslation(translations: ModuleTranslation[], lang: string | undefined): ModuleTranslation | null {
  return translations.find((t) => t.locale === lang) ?? null;
}

export function LessonLanguageSwitcher({ basePath, translations, activeLocale }: LessonLanguageSwitcherProps) {
  if (translations.length === 0) return null;
  const options = [{ locale: null, label: "Original" }, ...translations.map((t) => ({ locale: t.locale, label: languageName(t.locale) }))].map((o) => ({
    ...o,
    href: o.locale ? `${basePath}?lang=${encodeURIComponent(o.locale)}` : basePath,
  }));
  return <LessonLanguageMenu activeLocale={activeLocale} options={options} />;
}
