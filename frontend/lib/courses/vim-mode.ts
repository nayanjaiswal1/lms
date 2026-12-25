import { toast } from "sonner";
import type { CodeEditorInstance } from "@nayanjaiswal1/kit/ui/code-editor";

export function attachVim(editor: CodeEditorInstance, statusBar: HTMLElement): () => void {
  let detached = false;
  let dispose = () => {};
  import("monaco-vim").then(
    ({ initVimMode }) => {
      if (detached) return;
      const vim = initVimMode(editor, statusBar);
      dispose = () => vim.dispose();
    },
    () => toast.error("Vim keys couldn't load. The editor works as usual."),
  );
  return () => {
    detached = true;
    dispose();
  };
}
