import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { CheckCircle2 } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";

import { getOnboardingState } from "@/lib/orgs/server";
import { getCurrentOrgId } from "@/lib/server/claims";
import { nullIfMissing } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import { Step1Identity } from "@/app/org/setup/step-1-identity";
import { Step2Auth } from "@/app/org/setup/step-2-auth";
import { Step3Plan } from "@/app/org/setup/step-3-plan";
import { Step4Team } from "@/app/org/setup/step-4-team";

export const metadata: Metadata = { title: "Organization Setup" };

const STEPS = ["Identity", "Authentication", "Plan & Limits", "Team"] as const;

const SETUP_DONE_STATUSES = new Set(["active", "suspended", "archived"]);

interface SetupProgressProps {
  currentStep: number;
}

function SetupProgress({ currentStep }: SetupProgressProps) {
  return (
    <nav aria-label="Setup progress" className="w-full">
      <ol className="flex-between gap-1 sm:gap-2">
        {STEPS.map((label, index) => {
          const step = index + 1;
          const isCompleted = step < currentStep;
          const isCurrent = step === currentStep;

          return (
            <li className="flex flex-1 flex-col items-center gap-1.5" key={label}>
              <div className="flex w-full items-center">
                {index > 0 && (
                  <div
                    className={`h-px flex-1 transition-colors duration-normal ${
                      isCompleted || isCurrent ? "bg-primary" : "bg-border"
                    }`}
                  />
                )}

                <div
                  aria-current={isCurrent ? "step" : undefined}
                  className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-xs font-semibold transition-colors duration-normal ${
                    isCompleted
                      ? "bg-primary text-primary-foreground"
                      : isCurrent
                        ? "border-2 border-primary bg-background text-primary"
                        : "border-2 border-border bg-background text-muted-foreground"
                  }`}
                >
                  {isCompleted ? (
                    <CheckCircle2 aria-hidden className="h-4 w-4" />
                  ) : (
                    step
                  )}
                </div>

                {index < STEPS.length - 1 && (
                  <div
                    className={`h-px flex-1 transition-colors duration-normal ${
                      isCompleted ? "bg-primary" : "bg-border"
                    }`}
                  />
                )}
              </div>

              <span
                className={`hidden text-center text-xs sm:block ${
                  isCurrent
                    ? "font-medium text-foreground"
                    : isCompleted
                      ? "text-primary"
                      : "text-muted-foreground"
                }`}
              >
                {label}
              </span>
            </li>
          );
        })}
      </ol>
    </nav>
  );
}

interface OrgSetupPageProps {
  searchParams: Promise<{ step?: string; org?: string }>;
}

export default async function OrgSetupPage({ searchParams }: OrgSetupPageProps) {
  const { step: stepParam, org: orgParam } = await searchParams;

  const orgId = orgParam || (await getCurrentOrgId());
  if (!orgId) notFound();
  const state = await getOnboardingState(orgId).catch(nullIfMissing);
  if (!state) notFound();

  if (state.org && SETUP_DONE_STATUSES.has(state.org.status)) {
    return (
      // eslint-disable-next-line no-restricted-syntax -- standalone onboarding flow outside the (app) shell, no .app-content ancestor to supply vertical padding
      <main className="page-container-sm py-12">
        <div className="card-base mx-auto flex max-w-2xl flex-col items-start gap-3 p-6">
          <CheckCircle2 aria-hidden className="h-6 w-6 text-success" />
          <h1 className="page-title">{state.org.name} is already set up</h1>
          <p className="text-muted-foreground">
            Setup only runs once. Change the name, sign-in options, seats and invites from the organization settings.
          </p>
          <div className="flex flex-wrap gap-2">
            <Button asChild>
              <Link href={ROUTES.ORG_SETTINGS}>Open organization settings</Link>
            </Button>
            <Button asChild variant="outline">
              <Link href={ROUTES.DASHBOARD}>Go to dashboard</Link>
            </Button>
          </div>
        </div>
      </main>
    );
  }

  const requestedStep = parseInt(stepParam ?? "1", 10);
  const currentStep = Math.min(Math.max(Number.isNaN(requestedStep) ? 1 : requestedStep, 1), 4);

  return (
    // eslint-disable-next-line no-restricted-syntax -- standalone onboarding flow outside the (app) shell, no .app-content ancestor to supply vertical padding
    <main className="page-container-sm py-12">
      <div className="mx-auto max-w-2xl">
        <div className="mb-8 flex flex-col gap-2">
          <h1 className="page-title">Set up your organization</h1>
          <p className="page-description">
            Complete these steps to get your workspace ready.
          </p>
        </div>

        <SetupProgress currentStep={currentStep} />

        <div className="card-base mt-8 p-6">
          {currentStep === 1 && (
            <Step1Identity org={state.org} orgId={orgId} />
          )}
          {currentStep === 2 && (
            <Step2Auth authConfig={state.auth_config} orgId={orgId} />
          )}
          {currentStep === 3 && (
            <Step3Plan org={state.org} orgId={orgId} />
          )}
          {currentStep === 4 && (
            <Step4Team orgId={orgId} />
          )}
        </div>
      </div>
    </main>
  );
}
