export interface DiffSegment {
  text: string
  cls?: string
}

export function parseDiffLines(diff: string): DiffSegment[][] {
  if (!diff) return []
  return diff
    .replace(/\r\n/g, '\n')
    .trimEnd()
    .split('\n')
    .map((line) => {
      // git --stat file line: " path/to/file | 12 +++---"
      const statMatch = line.match(/^(.+\|\s*\d+\s+)(\+*)(-*)$/)
      if (statMatch) {
        const segs: DiffSegment[] = [{ text: statMatch[1] }]
        if (statMatch[2]) segs.push({ text: statMatch[2], cls: 'diff-add' })
        if (statMatch[3]) segs.push({ text: statMatch[3], cls: 'diff-del' })
        return segs
      }
      // git --stat summary line: " 1 file changed, 1 insertion(+), 2 deletions(-)"
      if (/\bfiles? changed\b/.test(line)) {
        const parts = line.split(
          /(\d+\s+insertions?\(\+\)|\d+\s+deletions?\(-\))/g
        )
        return parts.filter(Boolean).map((part) => {
          if (part.includes('(+)')) return { text: part, cls: 'diff-add' }
          if (part.includes('(-)')) return { text: part, cls: 'diff-del' }
          return { text: part }
        })
      }
      // unified diff fallback
      if (line.startsWith('@@')) return [{ text: line, cls: 'diff-hunk' }]
      if (line.startsWith('+') && !line.startsWith('+++')) {
        return [{ text: line, cls: 'diff-add' }]
      }
      if (line.startsWith('-') && !line.startsWith('---')) {
        return [{ text: line, cls: 'diff-del' }]
      }
      return [{ text: line }]
    })
}
