import type { model } from '../../wailsjs/go/models'

export type AllowanceMode = 'horizontal' | 'normal'

export const NUMERIC_FIELD_KEYS = [
  'dMajor',
  'dMinor',
  'l1',
  'l2',
  'n1',
  'n2',
  'w',
  'layerDepth',
  'stepOver',
  'allowance',
  'feed',
  'zStart',
] as const

export type NumericField = (typeof NUMERIC_FIELD_KEYS)[number]
export type ParamField = NumericField | 'allowanceMode' | 'safeRetract'

export interface GrooveParams {
  dMajor: string
  dMinor: string
  l1: string
  l2: string
  n1: string
  n2: string
  w: string
  layerDepth: string
  stepOver: string
  allowance: string
  feed: string
  zStart: string
  allowanceMode: AllowanceMode
  safeRetract: boolean
}

export type ValidationIssue = model.ValidationIssue
export type GeometryPreview = model.GeometryPreview
export type LayerSummary = model.LayerSummary
export type ToolStep = model.ToolStep
export type CalculateResult = model.CalculateResult

const DEFAULT_PARAMS: Readonly<GrooveParams> = Object.freeze({
  dMajor: '50',
  dMinor: '30',
  l1: '4',
  l2: '48',
  n1: '8',
  n2: '42',
  w: '4',
  layerDepth: '1',
  stepOver: '3',
  allowance: '0.5',
  feed: '0.1',
  zStart: '3.0',
  allowanceMode: 'horizontal',
  safeRetract: true,
})

const TEST_CASE_PARAMS: Readonly<GrooveParams> = Object.freeze({
  dMajor: '50.5',
  dMinor: '27',
  l1: '3.2',
  l2: '70.8',
  n1: '6',
  n2: '68',
  w: '4',
  layerDepth: '1',
  stepOver: '3',
  allowance: '0.4',
  feed: '0.1',
  zStart: '3.0',
  allowanceMode: 'horizontal',
  safeRetract: true,
})

export function createDefaultParams(): GrooveParams {
  return { ...DEFAULT_PARAMS }
}

export function createTestCaseParams(): GrooveParams {
  return { ...TEST_CASE_PARAMS }
}

export function normalizeLoadedParams(
  raw: Partial<model.GrooveParams> | null | undefined,
): GrooveParams {
  const result = createDefaultParams()
  if (!raw) {
    return result
  }

  for (const key of NUMERIC_FIELD_KEYS) {
    const value = raw[key]
    if (typeof value === 'string') {
      result[key] = value
    }
  }
  if (raw.allowanceMode === 'normal' || raw.allowanceMode === 'horizontal') {
    result.allowanceMode = raw.allowanceMode
  }
  if (typeof raw.safeRetract === 'boolean') {
    result.safeRetract = raw.safeRetract
  }
  return result
}
