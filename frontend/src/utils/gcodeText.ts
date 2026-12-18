export function normalizeGCodeForClipboard(text: string): string {
  const normalized = text.replace(/\r\n/g, '\n').replace(/\r/g, '\n').replace(/\n+$/, '')
  if (normalized === '') {
    return ''
  }
  return `${normalized.replace(/\n/g, '\r\n')}\r\n`
}
