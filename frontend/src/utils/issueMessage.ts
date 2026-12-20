import type { ValidationIssue } from '../types/cam'

// 一条报错同时归属多个输入框时按错误码列出要标红的字段；后端只发一条，底部槽位不重复
const SHARED_ERROR_FIELDS: Record<string, readonly string[]> = {
  ERR_BOTTOM_ARCS_OVERLAP: ['r1', 'r2'],
}

export function issueFields(issue: ValidationIssue): readonly string[] {
  return SHARED_ERROR_FIELDS[issue.code] ?? (issue.field ? [issue.field] : [])
}

// 后端部分文案（如 ERR_PARSE_DECIMAL）不带字段名，多条并列时无法区分：文案未提到该字段符号时前置参数名
export function formatIssueMessage(issue: ValidationIssue, labels: ReadonlyMap<string, string>): string {
  const label = labels.get(issue.field)
  if (!label) {
    return issue.message
  }
  const symbol = label.trim().split(/\s+/).pop() ?? label
  // 中文参数名成不了 ASCII 分词的 token，改按子串判断文案是否已提到
  const named = /^[A-Za-z0-9_]+$/.test(symbol)
    ? issue.message.split(/[^A-Za-z0-9_]+/).includes(symbol)
    : issue.message.includes(symbol)
  return named ? issue.message : `${label}：${issue.message}`
}
