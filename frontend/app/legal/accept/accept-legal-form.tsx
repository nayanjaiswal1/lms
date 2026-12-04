"use client";

import { useActionState, startTransition } from "react";
import Link from "next/link";
import { ArrowUpRight, FileText, Loader2, Lock } from "lucide-react";

import { acceptLegalDocsAction, type AcceptLegalState } from "@/app/legal/accept/actions";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import ROUTES from "@/lib/routes";

const INITIAL_STATE: AcceptLegalState = {};

interface AcceptLegalFormProps {
  needsTerms: boolean;
  needsPrivacy: boolean;
  next?: string;
}

export function AcceptLegalForm({ needsTerms, needsPrivacy, next }: AcceptLegalFormProps) {
  const docs = [
    needsTerms && {
      type: "terms",
      label: "Terms of Service",
      summary: "The rules for using MindForge.",
      icon: FileText,
      href: ROUTES.LEGAL_TERMS,
    },
    needsPrivacy && {
      type: "privacy",
      label: "Privacy Policy",
      summary: "What we collect and how it is protected.",
      icon: Lock,
      href: ROUTES.LEGAL_PRIVACY,
    },
  ].filter((d) => d !== false);
  const docTypes = docs.map((d) => d.type);
  const boundAction = (_prev: AcceptLegalState) => acceptLegalDocsAction(docTypes, next, _prev);
  const [state, formAction, isPending] = useActionState(boundAction, INITIAL_STATE);

  return (
    <form
      className="form-stack"
      onSubmit={(e) => {
        e.preventDefault();
        startTransition(() => formAction());
      }}
    >
      <ul className="flex list-none flex-col gap-3">
        {docs.map(({ type, label, summary, icon: Icon, href }) => (
          <li key={type}>
            <Link
              className="card-interactive group flex items-center gap-3 p-4 text-foreground hover:no-underline"
              href={href}
              target="_blank"
            >
              <span className="flex-center size-9 shrink-0 rounded-md bg-primary/10 text-primary">
                <Icon aria-hidden className="size-5" />
              </span>
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="font-semibold">{label}</span>
                <span className="text-sm text-muted-foreground">{summary}</span>
              </span>
              <ArrowUpRight
                aria-hidden
                className="size-4 shrink-0 text-muted-foreground transition-transform duration-fast group-hover:-translate-y-0.5 group-hover:translate-x-0.5"
              />
            </Link>
          </li>
        ))}
      </ul>

      <div className="flex items-start gap-2.5 rounded-lg bg-muted p-4">
        <Checkbox required className="mt-0.5" disabled={isPending} id="accept-legal" />
        <label className="text-sm leading-relaxed text-foreground" htmlFor="accept-legal">
          I have read and agree to the {docs.length > 1 ? "documents above" : "document above"}.
        </label>
      </div>

      {state.error && <p className="text-sm text-destructive">{state.error}</p>}

      <Button className="w-full" disabled={isPending} size="lg" type="submit">
        {isPending ? (
          <>
            <Loader2 aria-hidden className="animate-spin" />
            Continuing…
          </>
        ) : (
          "Agree and continue"
        )}
      </Button>
    </form>
  );
}
