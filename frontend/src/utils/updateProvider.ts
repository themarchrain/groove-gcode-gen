export function formatUpdateProvider(provider: string): string {
  const normalized = provider.trim().toLowerCase()
  if (normalized === 'gitee') {
    return 'Gitee'
  }
  if (normalized === 'github') {
    return 'GitHub'
  }
  return provider.trim()
}
