"use client"

import React, { useState } from "react"
import dynamic from "next/dynamic"
import type { BeforeMount, OnMount } from "@monaco-editor/react"
import { useTheme } from "next-themes"
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton"
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea"
import { useEditorValueSync } from "@/hooks/use-editor-value-sync"
import { cn } from "@/lib/utils"

const MonacoEditor = dynamic(
  async () => {
    // Configure the loader instance re-exported by @monaco-editor/react —
    // importing @monaco-editor/loader separately can resolve to a second
    // module instance under pnpm, leaving the react package's own loader on
    // its default CDN paths (which then 404/503s offline).
    const { default: monacoReact, loader } = await import("@monaco-editor/react")
    loader.config({ paths: { vs: "/monaco-vs" } })
    return monacoReact
  },
  {
    ssr: false,
    loading: () => <Skeleton className="h-full w-full rounded-md" />,
  },
)

// Catppuccin Mocha on the --code-bg surface (#1E1E2E).
const defineMocha: BeforeMount = (monaco) => {
  monaco.editor.defineTheme("catppuccin-mocha", {
    base: "vs-dark",
    inherit: true,
    rules: [
      { token: "comment", foreground: "9399b2", fontStyle: "italic" },
      { token: "keyword", foreground: "cba6f7" },
      { token: "string", foreground: "a6e3a1" },
      { token: "number", foreground: "fab387" },
      { token: "type", foreground: "f9e2af" },
      { token: "delimiter", foreground: "9399b2" },
      { token: "identifier", foreground: "cdd6f4" },
    ],
    colors: {
      "editor.background": "#1e1e2e",
      "editor.foreground": "#cdd6f4",
      "editorLineNumber.foreground": "#7f849c",
      "editor.lineHighlightBackground": "#313244",
      "editor.selectionBackground": "#45475a",
    },
  })
}

export type CodeEditorInstance = Parameters<OnMount>[0]

interface CodeEditorProps {
  language?: string
  value?: string
  onChange?: (value: string | undefined) => void
  readOnly?: boolean
  height?: string | number
  fontSize?: number
  tabSize?: number
  wordWrap?: boolean
  minimap?: boolean
  className?: string
  onReady?: (editor: CodeEditorInstance) => void
  /** Always use the dark Catppuccin theme (lesson code blocks sit on a dark surface in both themes). */
  forceDark?: boolean
}

interface BoundaryState {
  failed: boolean
}

// Catches dynamic import failures and render errors from MonacoEditor.
// Falls back to a plain <Textarea> so the user can still write code.
class EditorErrorBoundary extends React.Component<
  React.PropsWithChildren<{ fallback: React.ReactNode }>,
  BoundaryState
> {
  constructor(props: React.PropsWithChildren<{ fallback: React.ReactNode }>) {
    super(props)
    this.state = { failed: false }
  }

  static getDerivedStateFromError(): BoundaryState {
    return { failed: true }
  }

  render() {
    if (this.state.failed) return this.props.fallback
    return this.props.children
  }
}

export function CodeEditor({
  language = "python",
  value = "",
  onChange,
  readOnly = false,
  height = "400px",
  fontSize = 14,
  tabSize = 4,
  wordWrap = true,
  minimap = false,
  className,
  onReady,
  forceDark = false,
}: CodeEditorProps) {
  // Monaco is client-only (ssr: false), so resolvedTheme is always settled
  // by the time the editor paints — no light/dark flash.
  const { resolvedTheme } = useTheme()
  const sync = useEditorValueSync(value, onChange)
  // Monaco is ~1 MB: fetch it only once the editor is about to scroll into view, not on page load.
  const [nearViewport, setNearViewport] = useState(false)
  const watchViewport = (node: HTMLDivElement | null) => {
    if (!node || nearViewport) return
    const observer = new IntersectionObserver(([entry]) => entry?.isIntersecting && setNearViewport(true), { rootMargin: "300px" })
    observer.observe(node)
    return () => observer.disconnect()
  }
  const fallback = (
    <Textarea
      className={cn(
        "h-full w-full resize-none font-mono text-sm",
        className,
      )}
      placeholder={`Write your ${language} code here…`}
      readOnly={readOnly}
      spellCheck={false}
      // eslint-disable-next-line no-restricted-syntax -- dynamic editor fallback height
      style={{ height }}
      value={value}
      onChange={(e) => onChange?.(e.target.value)}
    />
  )

  return (
    <EditorErrorBoundary fallback={fallback}>
      <div
        ref={watchViewport}
        className={className}
        // eslint-disable-next-line no-restricted-syntax -- dynamic editor container height
        style={{ height }}>
        {!nearViewport ? <Skeleton className="h-full w-full rounded-md" /> : <MonacoEditor
          height="100%"
          language={language}
          options={{
            readOnly,
            fontSize,
            fontFamily: "var(--font-mono), 'JetBrains Mono', monospace",
            minimap: { enabled: minimap },
            scrollBeyondLastLine: false,
            // Monaco captures the wheel event even once its own content is
            // fully scrolled, so the page never receives it — this lets
            // scroll hand off to the page at the editor's scroll boundary.
            scrollbar: { alwaysConsumeMouseWheel: false },
            lineNumbers: "on",
            // Monaco's defaults leave a wide empty gutter: room for 5-digit numbers and an icon column nothing here uses.
            lineNumbersMinChars: 3,
            glyphMargin: false,
            tabSize,
            wordWrap: wordWrap ? "on" : "off",
            padding: { top: 12, bottom: 12 },
            renderLineHighlight: "all",
            smoothScrolling: true,
            // Suggest/hover widgets render inside the editor's own DOM by
            // default, so any ancestor with overflow-hidden (e.g. the
            // rounded-lg panel this sits in) clips them to invisible. This
            // makes Monaco attach them to <body> with fixed positioning instead.
            fixedOverflowWidgets: true,
          }}
          theme={forceDark ? "catppuccin-mocha" : resolvedTheme === "light" ? "light" : "vs-dark"}
          beforeMount={defineMocha}
          defaultValue={value}
          onChange={sync.handleChange}
          onMount={(editor) => {
            sync.onMount(editor)
            onReady?.(editor)
          }}
        />}
      </div>
    </EditorErrorBoundary>
  )
}
