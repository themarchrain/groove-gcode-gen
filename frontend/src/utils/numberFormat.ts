export function normalizeNumberValue(value: number): number {
  if (!Number.isFinite(value)) {
    return value
  }
  const normalized = Object.is(value, -0) ? 0 : value
  const cleaned = Number(normalized.toPrecision(12))
  return Object.is(cleaned, -0) ? 0 : cleaned
}

function expandExponential(raw: string): string {
  const match = /^(-?)(\d+)(?:\.(\d+))?[eE]([+-]?\d+)$/.exec(raw)
  if (!match) {
    return raw
  }
  const sign = match[1] ?? ''
  const intPart = match[2] ?? '0'
  const fracPart = match[3] ?? ''
  const exponent = Number(match[4])
  const digits = intPart + fracPart
  const pointIndex = intPart.length + exponent
  if (pointIndex <= 0) {
    return `${sign}0.${'0'.repeat(-pointIndex)}${digits}`
  }
  if (pointIndex >= digits.length) {
    return `${sign}${digits}${'0'.repeat(pointIndex - digits.length)}`
  }
  return `${sign}${digits.slice(0, pointIndex)}.${digits.slice(pointIndex)}`
}

export function formatNumberDisplay(value: number | null | undefined): string {
  if (value === null || value === undefined || !Number.isFinite(value)) {
    return ''
  }
  const normalized = normalizeNumberValue(value)
  const raw = String(normalized)
  if (!/[eE]/.test(raw)) {
    return raw
  }
  return expandExponential(raw)
}

export function parseNumberDisplay(input: string): number | null {
  const normalized = input.replace(/,/g, '').trim()
  if (!normalized || normalized === '-' || normalized === '.') {
    return null
  }
  const parsed = Number(normalized)
  return Number.isFinite(parsed) ? normalizeNumberValue(parsed) : null
}
