"use client";

import { ArrowLeft } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useBackInApp } from "@/hooks/use-back-in-app";
import { useI18n } from "@/lib/i18n/context";

export function GoBackButton() {
  const { t } = useI18n();
  const goBack = useBackInApp();

  return (
    <Button variant="outline" onClick={goBack}>
      <ArrowLeft aria-hidden className="h-4 w-4" />
      {t("Go back")}
    </Button>
  );
}
