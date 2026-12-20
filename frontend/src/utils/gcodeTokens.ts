export interface CodeToken {
  text: string
  className: string
}

// G00 / G01 先于其他 G 代码匹配，且不得吞掉更长的指令字；坐标涵盖 X / Y / Z
const TOKEN_PATTERN = /(G0[01](?!\d))|(G\d+)|([MT]\d+)|(S\d+(?:\.\d+)?)|(F-?\d+(?:\.\d+)?)|([XYZ]-?\d+(?:\.\d+)?)|(\s+)|(.)/g

export function tokenizeGCode(line: string): CodeToken[] {
  const tokens: CodeToken[] = []
  TOKEN_PATTERN.lastIndex = 0
  let match: RegExpExecArray | null
  while ((match = TOKEN_PATTERN.exec(line)) !== null) {
    if (match[1]) {
      tokens.push({ text: match[1], className: match[1] === 'G01' ? 'tok-g01' : 'tok-g00' })
    } else if (match[2]) {
      tokens.push({ text: match[2], className: 'tok-g' })
    } else if (match[3]) {
      tokens.push({ text: match[3], className: match[3].startsWith('M') ? 'tok-m' : 'tok-tool' })
    } else if (match[4]) {
      tokens.push({ text: match[4], className: 'tok-speed' })
    } else if (match[5]) {
      tokens.push({ text: match[5], className: 'tok-feed' })
    } else if (match[6]) {
      tokens.push({ text: match[6], className: 'tok-coord' })
    } else {
      tokens.push({ text: match[0], className: '' })
    }
  }
  return tokens
}
