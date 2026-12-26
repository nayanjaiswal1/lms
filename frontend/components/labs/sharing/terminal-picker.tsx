import { Segmented } from "@nayanjaiswal1/kit/ui/segmented"

interface TerminalPickerProps {
  terminals: string[]
  selected: string
  onSelect: (terminal: string) => void
}

export function TerminalPicker({ terminals, selected, onSelect }: TerminalPickerProps) {
  if (terminals.length < 2) return null
  return (
    <div className="scrollbar-none max-w-full overflow-x-auto">
      <Segmented
        showLabels
        ariaLabel="Terminal"
        options={terminals.map((value, i) => ({ value, label: `Terminal ${i + 1}` }))}
        value={selected}
        onChange={onSelect}
      />
    </div>
  )
}
