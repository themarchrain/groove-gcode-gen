// 与后端 programLines 一致：按 CRLF / LF 拆分，逐行去首尾空白，忽略空行
export function programBlockLines(text: string): string[] {
  return text
    .replace(/\r\n/g, '\n')
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line !== '')
}

export function countProgramLines(text: string): number {
  return programBlockLines(text).length
}
