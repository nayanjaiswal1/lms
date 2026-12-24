"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { endLabSessionAction } from "@/app/(app)/labs/[labId]/actions";
import { useLabProvisioning } from "@/lib/labs/provisioning-context";
import { isLabSessionAlreadyEnded } from "@/lib/labs";
import { showLabFailedToast } from "@/lib/labs/lab-failed-toast";
import { useStartLab } from "@/lib/labs/use-start-lab";
import ROUTES from "@/lib/routes";

const REDIRECT_COUNTDOWN_SECONDS = 3;
const PROVISION_SAFETY_TIMEOUT_MS = 200_000;

type ReadinessEvent = { type: "ready" | "failed"; message?: string };

export function LabProvisioningWatcher() {
  const { session, updateStatus, clear, currentPageLabId } = useLabProvisioning();
  const startLab = useStartLab();
  const router = useRouter();
  const isInlineHosted = currentPageLabId !== null && currentPageLabId === session?.lab_id;

  const sessionId = session?.session_id ?? null;

  useEffect(() => {
    if (!sessionId || !session || session.status !== "provisioning") return;

    const labId = session.lab_id;
    const toastId = `lab-provisioning-${sessionId}`;

    let countdownTimer: ReturnType<typeof setInterval> | null = null;
    let safetyTimer: ReturnType<typeof setTimeout> | null = null;

    const stopTimers = () => {
      if (countdownTimer) clearInterval(countdownTimer);
      if (safetyTimer) clearTimeout(safetyTimer);
    };

    const es = new EventSource(`/api/labs/sessions/${sessionId}/events`, {
      withCredentials: true,
    });

    const openSession = () => {
      stopTimers();
      toast.dismiss(toastId);
      router.push(ROUTES.labSession(sessionId));
    };

    const retryLab = { id: labId, title: session.lab_title, lab_type: session.lab_type };
    const reportFailed = (message?: string) => {
      stopTimers();
      toast.dismiss(toastId);
      if (!isInlineHosted) showLabFailedToast(sessionId, message, () => void startLab(retryLab));
      clear(sessionId);
    };

    const handleStop = () => {
      stopTimers();
      es.close();
      toast.dismiss(toastId);
      void endLabSessionAction(sessionId).then((result) => {
        if (result.error && !isLabSessionAlreadyEnded(result.code)) {
          toast.error(result.error);
          return;
        }
        clear(sessionId);
        toast.success("Lab session ended.");
      });
    };

    const startCountdown = () => {
      let remaining = REDIRECT_COUNTDOWN_SECONDS;

      const renderCountdown = () => {
        toast.success("Lab environment ready", {
          id: toastId,
          description: `Opening in ${remaining}s…`,
          duration: Infinity,
          action: { label: "Open now", onClick: openSession },
          cancel: {
            label: "Stay here",
            onClick: () => {
              stopTimers();
              toast.success("Lab environment ready", {
                id: toastId,
                description: "Click to open it whenever you're ready.",
                duration: Infinity,
                action: { label: "Open", onClick: openSession },
              });
            },
          },
        });
      };

      renderCountdown();
      countdownTimer = setInterval(() => {
        remaining -= 1;
        if (remaining <= 0) {
          openSession();
          return;
        }
        renderCountdown();
      }, 1000);
    };

    if (!isInlineHosted) {
      toast.loading("Provisioning your lab environment…", {
        id: toastId,
        description: "This usually takes 10–30 seconds. Feel free to keep browsing.",
        duration: Infinity,
        action: {
          label: "View",
          onClick: () => {
            stopTimers();
            toast.dismiss(toastId);
            router.push(ROUTES.labSession(sessionId));
          },
        },
        cancel: { label: "Stop", onClick: handleStop },
      });
    }

    es.onmessage = (e: MessageEvent) => {
      const data = JSON.parse(e.data as string) as ReadinessEvent;
      if (data.type === "ready") {
        es.close();
        stopTimers();
        updateStatus(sessionId, "running");
        if (isInlineHosted) {
          toast.dismiss(toastId);
        } else {
          startCountdown();
        }
      } else if (data.type === "failed") {
        es.close();
        reportFailed(data.message);
      }
    };

    safetyTimer = setTimeout(() => reportFailed(), PROVISION_SAFETY_TIMEOUT_MS);

    return () => {
      stopTimers();
      es.close();
    };
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [sessionId, router, updateStatus, clear, isInlineHosted, startLab]);

  return null;
}
