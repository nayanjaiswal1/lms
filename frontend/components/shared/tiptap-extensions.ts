import StarterKit from "@tiptap/starter-kit";
import Underline from "@tiptap/extension-underline";
import { Table } from "@tiptap/extension-table";
import TableRow from "@tiptap/extension-table-row";
import TableCell from "@tiptap/extension-table-cell";
import TableHeader from "@tiptap/extension-table-header";
import TaskList from "@tiptap/extension-task-list";
import TaskItem from "@tiptap/extension-task-item";
import TiptapImage from "@tiptap/extension-image";
import TiptapLink from "@tiptap/extension-link";
import Placeholder from "@tiptap/extension-placeholder";
import CodeBlockLowlight from "@tiptap/extension-code-block-lowlight";
import { createLowlight, common } from "lowlight";

const lowlight = createLowlight(common);

// The document feature set (text, tables, tasks, images, links, code) shared by every TipTap editor.
export function buildDocumentExtensions(editable: boolean) {
  return [
    StarterKit.configure({ codeBlock: false }),
    Underline,
    Table.configure({ resizable: true }),
    TableRow,
    TableHeader,
    TableCell,
    TaskList,
    TaskItem.configure({ nested: true }),
    TiptapImage,
    TiptapLink.configure({ openOnClick: !editable, autolink: true }),
    Placeholder.configure({ placeholder: "Write something…" }),
    CodeBlockLowlight.configure({ lowlight }),
  ];
}
