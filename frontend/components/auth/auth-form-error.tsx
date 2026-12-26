"use client";

import { AlertCircle } from "lucide-react";
import { IconMessage } from "@nayanjaiswal1/kit/ui/icon-message";
import { useI18n } from "@/lib/i18n/context";

interface AuthFormErrorProps {
  message?: string;
}

export function AuthFormError({ message }: AuthFormErrorProps) {
  const { text } = useI18n();
  if (!message) return null;

  return (
    <IconMessage icon={AlertCircle} role="alert" tone="destructive">
      {text(message)}
    </IconMessage>
  );
}
