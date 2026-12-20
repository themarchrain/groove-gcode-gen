import type { model } from '../../wailsjs/go/models'

export type AllowanceMode = 'horizontal' | 'normal'

export const NUMERIC_FIELD_KEYS = [
  'd1',
  'd2',
  'l1',
  'l2',
  'l3',
  'l4',
  'r1',
  'r2',
  'w',
  'layerDepth',
  'stepOver',
  'allowance',
  'feed',
  'zStart',
] as const

export type NumericField = (typeof NUMERIC_FIELD_KEYS)[number]
export type ParamField = NumericField | 'allowanceMode' | 'safeRetract' | 'programHeader' | 'programFooter'

export const DEFAULT_PROGRAM_HEADER = 'T0101\nG99\nG00 Y0.25\nM03 S180\nM08'
export const DEFAULT_PROGRAM_FOOTER = 'M05\nM09\nM30'

export interface GrooveParams {
  d1: string
  d2: string
  l1: string
  l2: string
  l3: string
  l4: string
  r1: string
  r2: string
  w: string
  layerDepth: string
  stepOver: string
  allowance: string
  feed: string
  zStart: string
  allowanceMode: AllowanceMode
  safeRetract: boolean
  programHeader: string
  programFooter: string
}

export type ValidationIssue = model.ValidationIssue
export type GeometryPreview = model.GeometryPreview
export type LayerSummary = model.LayerSummary
export type ToolStep = model.ToolStep
export type CalculateResult = model.CalculateResult

const DEFAULT_PARAMS: Readonly<GrooveParams> = Object.freeze({
  d1: '50',
  d2: '30',
  l1: '4',
  l2: '48',
  l3: '8',
  l4: '42',
  r1: '0',
  r2: '0',
  w: '4',
  layerDepth: '1',
  stepOver: '3',
  allowance: '0.5',
  feed: '0.1',
  zStart: '3.0',
  allowanceMode: 'horizontal',
  safeRetract: true,
  programHeader: DEFAULT_PROGRAM_HEADER,
  programFooter: DEFAULT_PROGRAM_FOOTER,
})

const TEST_CASE_PARAMS: Readonly<GrooveParams> = Object.freeze({
  d1: '50.5',
  d2: '27',
  l1: '3.2',
  l2: '70.8',
  l3: '6',
  l4: '68',
  r1: '0',
  r2: '0',
  w: '4',
  layerDepth: '1',
  stepOver: '3',
  allowance: '0.4',
  feed: '0.1',
  zStart: '3.0',
  allowanceMode: 'horizontal',
  safeRetract: true,
  programHeader: DEFAULT_PROGRAM_HEADER,
  programFooter: DEFAULT_PROGRAM_FOOTER,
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
  for (const key of ['programHeader', 'programFooter'] as const) {
    const value = raw[key]
    if (typeof value === 'string') {
      result[key] = value
    }
  }
  return result
}
