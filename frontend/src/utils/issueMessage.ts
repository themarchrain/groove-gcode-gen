import type { ValidationIssue } from '../types/cam'

// 后端部分文案（如 ERR_PARSE_DECIMAL）不带字段名，多条并列时无法区分：文案未提到该字段符号时前置参数名
export function formatIssueMessage(issue: ValidationIssue, labels: ReadonlyMap<string, string>): string {
  const label = labels.get(issue.field)
  if (!label) {
    return issue.message
  }
  const symbol = label.trim().split(/\s+/).pop() ?? label
  const tokens = issue.message.split(/[^A-Za-z0-9_]+/)
  return tokens.includes(symbol) ? issue.message : `${label}：${issue.message}`
}
