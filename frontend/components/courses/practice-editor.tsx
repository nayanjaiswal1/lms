import { useState } from "react";
import { Code2 } from "lucide-react";
import { CodeEditor, type CodeEditorInstance } from "@nayanjaiswal1/kit/ui/code-editor";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { PracticePanel } from "@/components/courses/practice-panel";
import { PRACTICE_LANGUAGE_LABEL } from "@/lib/courses/practice-types";
import { attachVim } from "@/lib/courses/vim-mode";
import type { PracticeSettings } from "@/lib/courses/practice-settings";

interface PracticeEditorProps {
  language: string;
  languages: string[];
  code: string;
  settings: PracticeSettings;
  footer: React.ReactNode;
  tools: React.ReactNode;
  windowControls: React.ReactNode;
  onReady: (editor: CodeEditorInstance) => void;
  onCode: (code: string) => void;
  onLanguage: (language: string) => void;
}

export function PracticeEditor({ language, languages, code, settings, footer, tools, windowControls, onReady, onCode, onLanguage }: PracticeEditorProps) {
  const [instance, setInstance] = useState<CodeEditorInstance | null>(null);
  return (
    <PracticePanel
      header={
        <>
          <h2 className="flex items-center gap-1.5 px-2 text-sm font-semibold">
            <Code2 aria-hidden className="h-4 w-4 text-success" />Code
          </h2>
          {windowControls}
        </>
      }
    >
      <div className="flex shrink-0 items-center justify-between gap-2 border-b border-border px-2 py-1">
        <Select value={language} onValueChange={onLanguage}>
          <SelectTrigger aria-label="Language" className="h-7 w-auto gap-1 border-0 bg-transparent px-2 text-sm">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {languages.map((l) => (
              <SelectItem key={l} value={l}>{PRACTICE_LANGUAGE_LABEL[l] ?? l}</SelectItem>
            ))}
          </SelectContent>
        </Select>
        {tools}
      </div>
      <div className="min-h-0 flex-1">
        <CodeEditor
          fontSize={settings.practice_font_size}
          height="100%"
          language={language}
          minimap={settings.practice_minimap === "on"}
          tabSize={settings.practice_tab_size}
          value={code}
          wordWrap={settings.practice_word_wrap === "on"}
          onChange={(next) => onCode(next ?? "")}
          onReady={(editor) => {
            setInstance(editor);
            onReady(editor);
          }}
        />
      </div>
      {settings.practice_vim === "on" && instance && (
        <div
          aria-label="Vim status"
          className="flex shrink-0 gap-2 border-t border-border px-2 py-1 font-mono text-xs"
          ref={(node) => (node ? attachVim(instance, node) : undefined)}
        />
      )}
      {footer && <div className="flex shrink-0 justify-end border-t border-border px-2 py-1.5">{footer}</div>}
    </PracticePanel>
  );
}
