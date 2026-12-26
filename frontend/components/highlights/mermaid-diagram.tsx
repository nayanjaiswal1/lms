"use client"

import { useEffect, useId, useState } from "react"
import { useTheme } from "next-themes"
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton"

interface MermaidDiagramProps {
  chart: string
}

const LIGHT_THEME_VARIABLES = {
  fontFamily: "var(--font-plus-jakarta), ui-sans-serif, sans-serif",
  fontSize: "14px",
  background: "transparent",
  primaryColor: "hsl(225, 60%, 95%)",
  primaryTextColor: "hsl(222, 47%, 11%)",
  primaryBorderColor: "hsl(225, 60%, 42%)",
  lineColor: "hsl(215, 19%, 35%)",
  secondaryColor: "hsl(210, 40%, 96%)",
  secondaryBorderColor: "hsl(214, 32%, 91%)",
  tertiaryColor: "hsl(210, 40%, 98%)",
  tertiaryBorderColor: "hsl(214, 32%, 91%)",
  mainBkg: "hsl(225, 60%, 95%)",
  nodeBorder: "hsl(225, 60%, 42%)",
  clusterBkg: "hsl(210, 40%, 96%)",
  clusterBorder: "hsl(214, 32%, 91%)",
  titleColor: "hsl(222, 47%, 11%)",
  edgeLabelBackground: "hsl(210, 40%, 98%)",
  textColor: "hsl(222, 47%, 11%)",
  nodeTextColor: "hsl(222, 47%, 11%)",
}

const DARK_THEME_VARIABLES = {
  ...LIGHT_THEME_VARIABLES,
  primaryColor: "hsl(225, 35%, 20%)",
  primaryTextColor: "hsl(220, 14%, 92%)",
  primaryBorderColor: "hsl(225, 65%, 74%)",
  lineColor: "hsl(218, 11%, 65%)",
  secondaryColor: "hsl(217, 33%, 14%)",
  secondaryBorderColor: "hsl(215, 28%, 17%)",
  tertiaryColor: "hsl(222, 47%, 8%)",
  tertiaryBorderColor: "hsl(215, 28%, 17%)",
  mainBkg: "hsl(225, 35%, 20%)",
  nodeBorder: "hsl(225, 65%, 74%)",
  clusterBkg: "hsl(217, 33%, 14%)",
  clusterBorder: "hsl(215, 28%, 17%)",
  titleColor: "hsl(220, 14%, 92%)",
  edgeLabelBackground: "hsl(222, 47%, 8%)",
  textColor: "hsl(220, 14%, 92%)",
  nodeTextColor: "hsl(220, 14%, 92%)",
}

const THEME_CSS = `
  .node rect, .node polygon, .node circle, .node path { rx: 10px; ry: 10px; }
  .node .label { font-weight: 500; }
  .edgePath .path { stroke-width: 1.5px; }
  .edgeLabel { border-radius: 6px; }
`

export function MermaidDiagram({ chart }: MermaidDiagramProps) {
  const id = useId().replace(/:/g, "")
  const { resolvedTheme } = useTheme()
  const [svg, setSvg] = useState<string | null>(null)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    let cancelled = false

    async function run() {
      try {
        const { default: mermaid } = await import("mermaid")
        if (cancelled) return
        setSvg(null)
        setFailed(false)
        mermaid.initialize({
          startOnLoad: false,
          theme: "base",
          themeVariables: resolvedTheme === "dark" ? DARK_THEME_VARIABLES : LIGHT_THEME_VARIABLES,
          themeCSS: THEME_CSS,
          securityLevel: "strict",
          flowchart: {
            curve: "basis",
            padding: 18,
            nodeSpacing: 45,
            rankSpacing: 55,
            useMaxWidth: true,
          },
        })
        const { svg: rendered } = await mermaid.render(`mermaid-${id}`, chart)
        if (!cancelled) setSvg(rendered)
      } catch (err) {
        console.error("MermaidDiagram: render failed", err)
        if (!cancelled) setFailed(true)
      }
    }

    void run()
    return () => {
      cancelled = true
    }
  }, [chart, id, resolvedTheme])

  if (failed) return null
  if (!svg) return <Skeleton className="h-32 w-full rounded-lg" />

  return (
    <div
      aria-label="AI-generated flowchart"
      className="ai-surface rounded-lg p-4 [&_svg]:h-auto [&_svg]:max-w-full"
      dangerouslySetInnerHTML={{ __html: svg }}
    />
  )
}
