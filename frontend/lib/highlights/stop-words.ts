const STOP_WORDS = new Set([
  "a", "an", "the",
  "and", "but", "or", "nor", "so", "yet", "for",
  "of", "to", "in", "on", "at", "by", "with", "from", "into", "onto", "over", "under",
  "is", "are", "was", "were", "be", "been", "being", "do", "does", "did", "has", "have", "had",
  "it", "its", "as", "if", "then", "than", "that", "this", "these", "those",
  "not", "no",
  "i", "you", "he", "she", "we", "they", "them", "his", "her", "our", "your", "their",
])

export function isMeaningfulSelection(text: string): boolean {
  const words = text.trim().toLowerCase().match(/[a-z0-9']+/g)
  if (!words || words.length === 0) return false
  return words.some((w) => !STOP_WORDS.has(w))
}
