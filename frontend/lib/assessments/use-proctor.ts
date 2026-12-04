"use client";

import * as React from "react";
import type { ProctoringConfig } from "@/lib/assessments/types";
import { useDevToolsDetector } from "@/lib/assessments/use-devtools-detector";

type ProctorSeverity = "info" | "warning" | "critical";

interface ProctorEvent {
  type: string;
  severity: ProctorSeverity;
  metadata: Record<string, unknown>;
}

interface ProctorOptions {
  config: ProctoringConfig;
  enabled: boolean;
  durationSeconds: number;
  onEvent: (event: ProctorEvent) => void;
  onTimeUp: () => void;
  onAutoSubmit?: () => void;
}

interface ProctorState {
  secondsLeft: number;
  violations: number;
  tabSwitches: number;
  focusLosses: number;
  isFullscreen: boolean;
  isFullscreenViolation: boolean;
  devToolsOpen: boolean;
  requestFullscreen: () => void;
}

function isDevtoolsCombo(e: KeyboardEvent): boolean {
  if (e.key === "F12") return true;
  const k = e.key.toLowerCase();
  if (e.ctrlKey && e.shiftKey && (k === "i" || k === "j" || k === "c")) return true;
  if (e.ctrlKey && k === "u") return true;
  return false;
}

export function useProctor(options: ProctorOptions): ProctorState {
  const { config, enabled, durationSeconds, onEvent, onTimeUp, onAutoSubmit } = options;

  const [secondsLeft, setSecondsLeft] = React.useState(durationSeconds);
  const [counts, setCounts] = React.useState({ violations: 0, tabSwitches: 0, focusLosses: 0 });
  const [isFullscreen, setIsFullscreen] = React.useState(false);
  const [isFullscreenViolation, setIsFullscreenViolation] = React.useState(false);
  const pausedRef = React.useRef(false);
  const onAutoSubmitRef = React.useRef(onAutoSubmit ?? (() => undefined));

  const onEventRef = React.useRef(onEvent);
  const onTimeUpRef = React.useRef(onTimeUp);
  React.useEffect(() => {
    onAutoSubmitRef.current = onAutoSubmit ?? (() => undefined);
    onEventRef.current = onEvent;
    onTimeUpRef.current = onTimeUp;
  }, [onAutoSubmit, onEvent, onTimeUp]);

  const mountedRef = React.useRef(true);
  React.useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  const emit = React.useCallback((type: string, severity: ProctorSeverity, metadata: Record<string, unknown> = {}) => {
    if (!mountedRef.current) return;
    onEventRef.current({ type, severity, metadata });
    if (severity !== "info") {
      setCounts((c) => ({ ...c, violations: c.violations + 1 }));
    }
  }, []);

  const requestFullscreen = React.useCallback(() => {
    const el = document.documentElement;
    if (el.requestFullscreen) void el.requestFullscreen().catch(() => undefined);
  }, []);

  React.useEffect(() => {
    if (!enabled) return;

    const onVisibility = () => {
      if (document.hidden) {
        setCounts((c) => ({ ...c, tabSwitches: c.tabSwitches + 1, violations: c.violations + 1 }));
        emit("visibility_hidden", "warning", { hidden: true });
      } else {
        emit("visibility_visible", "info", {});
      }
    };
    const onBlur = () => {
      setCounts((c) => ({ ...c, focusLosses: c.focusLosses + 1, violations: c.violations + 1 }));
      emit("focus_loss", "warning", {});
    };
    const onFocus = () => emit("focus_gain", "info", {});
    const onFullscreen = () => {
      const fs = Boolean(document.fullscreenElement);
      setIsFullscreen(fs);
      if (!fs && config.require_fullscreen) {
        const action = config.fullscreen_exit_action || "pause";
        setIsFullscreenViolation(true);
        emit("fullscreen_exit", "critical", { action });
        if (action === "auto_submit") {
          onAutoSubmitRef.current();
        } else if (action === "pause") {
          pausedRef.current = true;
        }
      } else if (fs) {
        setIsFullscreenViolation(false);
        pausedRef.current = false;
        emit("fullscreen_enter", "info", {});
      }
    };
    const onCopy = (e: ClipboardEvent) => {
      if (!config.block_copy_paste) return;
      e.preventDefault();
      emit("copy", "warning", {});
    };
    const onCut = (e: ClipboardEvent) => {
      if (!config.block_copy_paste) return;
      e.preventDefault();
      emit("cut", "warning", {});
    };
    const onPaste = (e: ClipboardEvent) => {
      if (!config.block_copy_paste) return;
      e.preventDefault();
      emit("paste", "warning", {});
    };
    const onContextMenu = (e: MouseEvent) => {
      if (!config.block_right_click) return;
      e.preventDefault();
      emit("right_click", "info", {});
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (config.block_devtools && isDevtoolsCombo(e)) {
        e.preventDefault();
        emit("devtools_open", "warning", { key: e.key });
      }
    };
    const onOffline = () => emit("network_offline", "warning", {});

    document.addEventListener("visibilitychange", onVisibility);
    window.addEventListener("blur", onBlur);
    window.addEventListener("focus", onFocus);
    document.addEventListener("fullscreenchange", onFullscreen);
    document.addEventListener("copy", onCopy);
    document.addEventListener("cut", onCut);
    document.addEventListener("paste", onPaste);
    document.addEventListener("contextmenu", onContextMenu);
    document.addEventListener("keydown", onKeyDown);
    window.addEventListener("offline", onOffline);

    const heartbeatMs = Math.max(5, config.heartbeat_seconds || 15) * 1000;
    const heartbeat = window.setInterval(() => emit("heartbeat", "info", {}), heartbeatMs);
    const ticker = window.setInterval(() => {
      if (pausedRef.current) return;
      setSecondsLeft((s) => {
        if (s <= 1) {
          window.clearInterval(ticker);
          onTimeUpRef.current();
          return 0;
        }
        return s - 1;
      });
    }, 1000);

    return () => {
      document.removeEventListener("visibilitychange", onVisibility);
      window.removeEventListener("blur", onBlur);
      window.removeEventListener("focus", onFocus);
      document.removeEventListener("fullscreenchange", onFullscreen);
      document.removeEventListener("copy", onCopy);
      document.removeEventListener("cut", onCut);
      document.removeEventListener("paste", onPaste);
      document.removeEventListener("contextmenu", onContextMenu);
      document.removeEventListener("keydown", onKeyDown);
      window.removeEventListener("offline", onOffline);
      window.clearInterval(heartbeat);
      window.clearInterval(ticker);
      pausedRef.current = false;
      setIsFullscreenViolation(false);
    };
  }, [enabled, config, emit]);

  const devToolsOpen = useDevToolsDetector(enabled && config.block_devtools);
  React.useEffect(() => {
    if (!devToolsOpen || !enabled || !config.block_devtools) return;
    const timer = window.setTimeout(() => emit("devtools_open", "warning", { method: "size_detection" }), 0);
    return () => {
      window.clearTimeout(timer);
    };
  }, [devToolsOpen, enabled, config.block_devtools, emit]);

  return {
    secondsLeft,
    violations: counts.violations,
    tabSwitches: counts.tabSwitches,
    focusLosses: counts.focusLosses,
    isFullscreen,
    isFullscreenViolation,
    devToolsOpen,
    requestFullscreen,
  };
}
