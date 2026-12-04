import type { Segment } from "@/lib/courses/markdown";
import { LessonHtml } from "@/components/courses/lesson-html";
import { LessonFigure } from "@/components/courses/lesson-figure";

interface DesignGuidancePanelProps {
  segments: Segment[];
}

export function DesignGuidancePanel({ segments }: DesignGuidancePanelProps) {
  return (
    <div className="flex flex-col gap-4 text-sm">
      {segments.map((segment, index) => {
        switch (segment.type) {
          case "html":
            return <LessonHtml html={segment.html} key={index} />;
          case "code":
            return segment.variants.map((variant, variantIndex) => (
              <pre className="overflow-x-auto rounded-lg bg-muted p-4 text-xs" key={`${index}-${variantIndex}`}>
                <code>{variant.code}</code>
              </pre>
            ));
          case "image":
            return (
              <LessonFigure
                alt={segment.alt}
                caption={segment.caption}
                key={index}
                src={segment.src}
              />
            );
          case "lab-task":
          case "lab-launch":
            return null;
        }
      })}
    </div>
  );
}
