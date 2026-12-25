"use client";

import { useState, type ReactNode } from "react";
import { useMediaQuery } from "@nayanjaiswal1/kit/hooks/use-media-query";
import { ResizableHandle, ResizablePanel, ResizablePanelGroup } from "@nayanjaiswal1/kit/ui/resizable";

interface VisualizerPanelsProps {
  code: ReactNode;
  preview: ReactNode;
  console: ReactNode;
}

const CONSOLE_HEADER_PX = 40;

export function VisualizerPanels({ code, preview, console: output }: VisualizerPanelsProps) {
  const isDesktop = useMediaQuery("(min-width: 1024px)");
  const [codeHidden, setCodeHidden] = useState(false);
  if (!isDesktop) {
    return (
      <div className="flex flex-col gap-3">
        <div className="h-96">{code}</div>
        <div className="h-96">{preview}</div>
        <div className="h-64">{output}</div>
      </div>
    );
  }
  return (
    <div className="min-h-0 flex-1">
      <ResizablePanelGroup orientation="horizontal">
        <ResizablePanel collapsedSize={0} collapsible defaultSize="50%" id="visualizer-code" minSize="25%" onResize={(size) => setCodeHidden(size.inPixels <= 1)}>
          <div className="h-full" inert={codeHidden}>{code}</div>
        </ResizablePanel>
        <ResizableHandle aria-label="Resize or collapse the code panel" className="w-3 bg-transparent" orientation="horizontal" withHandle />
        <ResizablePanel defaultSize="50%" id="visualizer-work" minSize="30%">
          <ResizablePanelGroup orientation="vertical">
            <ResizablePanel defaultSize="66%" id="visualizer-preview" minSize="35%">
              {preview}
            </ResizablePanel>
            <ResizableHandle aria-label="Resize or collapse the console" className="h-3 bg-transparent" orientation="vertical" withHandle />
            <ResizablePanel collapsedSize={CONSOLE_HEADER_PX} collapsible defaultSize="34%" id="visualizer-console" minSize="20%">
              {output}
            </ResizablePanel>
          </ResizablePanelGroup>
        </ResizablePanel>
      </ResizablePanelGroup>
    </div>
  );
}
