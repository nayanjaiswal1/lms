import { File, FileCode, FileJson, FileTerminal, FileText, Folder, FolderOpen, type LucideIcon } from "lucide-react"

export function getFileIcon(path: string, type: "file" | "dir", isExpanded?: boolean): LucideIcon {
  if (type === "dir") return isExpanded ? FolderOpen : Folder

  const dot = path.lastIndexOf(".")
  const ext = dot === -1 ? "" : path.slice(dot + 1).toLowerCase()

  switch (ext) {
    case "json":
      return FileJson
    case "sh":
    case "bash":
      return FileTerminal
    case "yaml":
    case "yml":
      return FileCode
    case "md":
      return FileText
    default:
      return File
  }
}
