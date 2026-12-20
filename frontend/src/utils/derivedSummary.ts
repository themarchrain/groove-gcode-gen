import type { GrooveParams } from '../types/cam'
import { formatNumberDisplay, normalizeNumberValue } from './numberFormat.ts'

export type DerivedSummaryKey =
  | 'mouthWidth'
  | 'bottomWidth'
  | 'sideDepth'
  | 'targetDiameter'
  | 'sideAllowance'
  | 'layerCount'

export interface DerivedSummaryItem {
  key: DerivedSummaryKey
  label: string
  formula: string
  value: string
  unit: 'mm' | '层'
}

const PLACEHOLDER = '—'

// 与后端 planner 末层判定使用的最小分辨率一致，剩余切深不超过该值时直接切到目标底径
const MIN_STEP_EPS = 0.001

function parse(value: string): number | null {
  const raw = value.trim()
  if (!raw) {
    return null
  }
  const parsed = Number(raw)
  return Number.isFinite(parsed) ? parsed : null
}

function positiveDifference(minuend: number | null, subtrahend: number | null): number | null {
  if (minuend === null || subtrahend === null) {
    return null
  }
  const difference = normalizeNumberValue(minuend - subtrahend)
  return difference > 0 ? difference : null
}

function positive(value: number | null): number | null {
  return value !== null && value > 0 ? value : null
}

function nonNegative(value: number | null): number | null {
  return value !== null && value >= 0 ? value : null
}

function targetDiameterValue(params: GrooveParams): number | null {
  const d2 = parse(params.d2)
  const allowance = parse(params.allowance)
  if (d2 === null || allowance === null || d2 <= 0 || allowance < 0) {
    return null
  }
  return normalizeNumberValue(d2 + allowance)
}

function layerCountValue(params: GrooveParams): number | null {
  const d1 = parse(params.d1)
  const layerDepth = parse(params.layerDepth)
  const targetDiameter = targetDiameterValue(params)
  if (d1 === null || layerDepth === null || targetDiameter === null || layerDepth < MIN_STEP_EPS) {
    return null
  }
  const totalDepth = normalizeNumberValue(d1 - targetDiameter)
  if (totalDepth <= 0) {
    return null
  }
  const ratio = normalizeNumberValue((totalDepth - MIN_STEP_EPS) / layerDepth)
  return Math.max(1, Math.ceil(ratio))
}

function millimetres(value: number | null): string {
  return value === null ? PLACEHOLDER : `${formatNumberDisplay(value)} mm`
}

function layerText(value: number | null): string {
  return value === null ? PLACEHOLDER : `${formatNumberDisplay(value)} 层`
}

export function buildDerivedSummary(params: GrooveParams): DerivedSummaryItem[] {
  const d1 = parse(params.d1)
  const d2 = parse(params.d2)
  const allowance = parse(params.allowance)
  const sideDepth = positiveDifference(d1, positive(d2))
  const sideAllowance = allowance !== null && allowance >= 0 ? allowance / 2 : null
  const targetDiameter = targetDiameterValue(params)

  return [
    {
      key: 'mouthWidth',
      label: '槽口宽',
      formula: 'L2-L1',
      value: millimetres(positiveDifference(parse(params.l2), nonNegative(parse(params.l1)))),
      unit: 'mm',
    },
    {
      key: 'bottomWidth',
      label: '槽底宽',
      formula: 'L4-L3',
      value: millimetres(positiveDifference(parse(params.l4), nonNegative(parse(params.l3)))),
      unit: 'mm',
    },
    {
      key: 'sideDepth',
      label: '单边槽深',
      formula: '',
      value: millimetres(sideDepth === null ? null : sideDepth / 2),
      unit: 'mm',
    },
    {
      key: 'targetDiameter',
      label: '目标底径',
      formula: 'D2+A',
      value: millimetres(targetDiameter),
      unit: 'mm',
    },
    {
      key: 'sideAllowance',
      label: '单边余量',
      formula: 'A/2',
      value: millimetres(sideAllowance),
      unit: 'mm',
    },
    {
      key: 'layerCount',
      label: '预估层数',
      formula: '',
      value: layerText(layerCountValue(params)),
      unit: '层',
    },
  ]
}
