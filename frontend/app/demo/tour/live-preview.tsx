"use client";

import { useEffect, useSyncExternalStore } from "react";

const RESULT_MESSAGE = "mf-demo-lab-result";

interface LivePreviewProps {
  html: string;
  css: string;
  script: string;
  harness: string;
  runKey: number;
  onResults: (results: boolean[]) => void;
}

function safe(source: string): string {
  return source.replace(/<\//g, "<\\/");
}

const neverChanges = () => () => {};
const documentNonce = () => document.querySelector<HTMLScriptElement>("script[nonce]")?.nonce ?? "";

function buildDoc({ html, css, script, harness }: LivePreviewProps, nonce: string): string {
  return `<!doctype html><meta charset="utf-8"><style>body{font-family:system-ui;padding:16px}${safe(css)}</style>
<body>${html}
<script nonce="${nonce}">
try {
${safe(script)}
parent.postMessage({ type: "${RESULT_MESSAGE}", results: ${harness} }, "*");
} catch (e) {
  document.body.insertAdjacentText("beforeend", "Error: " + e.message);
  parent.postMessage({ type: "${RESULT_MESSAGE}", results: [] }, "*");
}
</script></body>`;
}

export function LivePreview(props: LivePreviewProps) {
  const { onResults, runKey } = props;
  const nonce = useSyncExternalStore(neverChanges, documentNonce, () => "");

  useEffect(() => {
    function onMessage(e: MessageEvent) {
      if (e.data?.type !== RESULT_MESSAGE || !Array.isArray(e.data.results)) return;
      onResults(e.data.results as boolean[]);
    }
    window.addEventListener("message", onMessage);
    return () => window.removeEventListener("message", onMessage);
  }, [onResults]);

  if (!nonce) return <div className="min-h-64 w-full flex-1 rounded-md border border-border bg-background" />;

  return (
    <iframe
      className="min-h-64 w-full flex-1 rounded-md border border-border bg-background"
      key={runKey}
      sandbox="allow-scripts"
      srcDoc={buildDoc(props, nonce)}
      title="Live preview of your app"
    />
  );
}
