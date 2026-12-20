import type { GrooveParams } from '../types/cam'
import { formatNumberDisplay } from './numberFormat.ts'

export interface DiagramLabel {
  key: string
  field: string
  kind: 'dim' | 'corner' | 'ref'
  text: string
  fontSize: number
  x: number
  y: number
  anchor: 'start' | 'middle' | 'end'
  x1: number
  y1: number
  x2: number
  y2: number
  onPart: boolean
}

export interface AxialDim {
  field: 'n1' | 'l1' | 'n2' | 'l2'
  x: number
  y: number
  featureY: number
}

export interface GrooveDiagramLayout {
  viewBox: string
  profilePath: string
  outerLeftX: number
  faceX: number
  faceTop: number
  faceBottom: number
  faceExtTop: number
  faceExtBottom: number
  centerY: number
  centerLine: { x1: number; x2: number }
  innerTop: number
  innerBottom: number
  dMajorDim: { x: number; tickHalf: number; top: number; bottom: number }
  dMinorDim: { x: number; tickHalf: number; lineTop: number; lineBottom: number }
  axialDims: AxialDim[]
  corners: { field: string; x: number; y: number }[]
  tool: { x: number; y: number; width: number; height: number }
  labels: DiagramLabel[]
}

interface LabelCandidate {
  label: DiagramLabel
  allowed: boolean
  raise?: (top: number) => LabelCandidate
}

const FALLBACK = { dMajor: 50.5, dMinor: 27, l1: 3.2, n1: 6, n2: 68, l2: 70.8, w: 4 }

// 左右留白需容纳四位整数加三位小数的 D / W 标注盒：左侧看 D_DIM_X，右侧看 FACE_X 到 VIEWBOX_WIDTH
const VIEWBOX_WIDTH = 474
const VIEWBOX_HEIGHT = 228
const FONT = { dim: 12, small: 11, corner: 13, ref: 12 }
const OUTER_LEFT_X = 114
const OUTER_TOP = 64
const OUTER_BOTTOM = 176
const OUTER_R = (OUTER_BOTTOM - OUTER_TOP) / 2
const CENTER_Y = (OUTER_TOP + OUTER_BOTTOM) / 2
const FACE_X = 394
const FACE_EXT_TOP = 8
const FACE_EXT_BOTTOM = 226
const GROOVE_SPAN_MAX = FACE_X - OUTER_LEFT_X - 44
const SCALE_MIN = 0.35
const SCALE_MAX = 4
const AXIAL_ROW = { n1: 22, l1: 42, n2: 198, l2: 218 }
const D_DIM_X = 80
const TICK_HALF = 6
const TOOL_OFFSET_X = 16
const TOOL_TOP = 22
const TOOL_HEIGHT = 34
const TOOL_WIDTH_MIN = 12
const TOOL_WIDTH_MAX = 30
const CORNER_OFFSET = 7
const REF_OFFSET_X = 18
const TEXT_LIFT = 6
const CORE_ROWS = [15, 32]
const MOUTH_ROWS = [-6, -20]
const LABEL_GAP = 2
const LABEL_PAD_X = 2
const LABEL_PAD_Y = 1.5
const CAP_RATIO = 0.78
const BASE_RATIO = 0.1
// 按应用字体实测的字宽比例并留出余量，保证估算盒不窄于真实文字
const CHAR_WIDTH_RATIO: Record<string, number> = {
  ' ': 0.31,
  '.': 0.3,
  '-': 0.46,
  D: 0.82,
  F: 0.62,
  L: 0.58,
  M: 1.07,
  N: 0.88,
  O: 0.85,
  W: 1.12,
  a: 0.69,
  b: 0.68,
  c: 0.57,
  d: 0.69,
}

export function formatDiagramValue(raw: string): string | null {
  const trimmed = raw.trim()
  if (!trimmed) {
    return null
  }
  const parsed = Number(trimmed)
  if (!Number.isFinite(parsed)) {
    return null
  }
  return formatNumberDisplay(Math.round(parsed * 1000) / 1000)
}

export function labelsOverlap(
  a: Pick<DiagramLabel, 'x1' | 'y1' | 'x2' | 'y2'>,
  b: Pick<DiagramLabel, 'x1' | 'y1' | 'x2' | 'y2'>,
): boolean {
  return a.x1 < b.x2 && b.x1 < a.x2 && a.y1 < b.y2 && b.y1 < a.y2
}

function readNumber(value: string, fallback: number): number {
  if (value.trim() === '') {
    return fallback
  }
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : fallback
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), max)
}

function textWidth(text: string, fontSize: number): number {
  let width = 0
  for (const char of text) {
    const ratio = CHAR_WIDTH_RATIO[char] ?? (/\d/.test(char) ? 0.65 : char === char.toLowerCase() ? 0.75 : 0.9)
    width += ratio * fontSize
  }
  return width
}

function createLabel(
  spec: Omit<DiagramLabel, 'x1' | 'y1' | 'x2' | 'y2' | 'onPart'> & { onPart?: boolean },
): DiagramLabel {
  const width = textWidth(spec.text, spec.fontSize)
  const left = spec.anchor === 'start' ? spec.x : spec.anchor === 'end' ? spec.x - width : spec.x - width / 2
  return {
    ...spec,
    onPart: spec.onPart ?? false,
    x1: left - LABEL_PAD_X,
    y1: spec.y - CAP_RATIO * spec.fontSize - LABEL_PAD_Y,
    x2: left + width + LABEL_PAD_X,
    y2: spec.y + BASE_RATIO * spec.fontSize + LABEL_PAD_Y,
  }
}

function cornerLabel(
  name: string,
  field: string,
  x: number,
  y: number,
  anchor: DiagramLabel['anchor'],
  onPart: boolean,
): DiagramLabel {
  return createLabel({
    key: `corner-${name}`,
    field,
    kind: 'corner',
    text: name,
    fontSize: FONT.corner,
    x,
    y,
    anchor,
    onPart,
  })
}

function symbolValue(symbol: string, raw: string): string {
  const value = formatDiagramValue(raw)
  return value === null ? symbol : `${symbol} ${value}`
}

// 以 centerX 为期望中心、右缘不越过端面线的居中标注横坐标
function faceAlignedX(centerX: number, width: number): number {
  return Math.min(centerX + width / 2, FACE_X - 5) - width / 2
}

function placePair(
  first: LabelCandidate[],
  second: LabelCandidate[],
  obstacles: DiagramLabel[],
): DiagramLabel[] {
  const fits = (candidate: LabelCandidate) =>
    candidate.allowed && obstacles.every((obstacle) => !labelsOverlap(obstacle, candidate.label))
  for (const left of first) {
    for (const right of second) {
      if (!fits(left) || !fits(right)) {
        continue
      }
      if (!labelsOverlap(left.label, right.label)) {
        return [left.label, right.label]
      }
      // 两个字母横向冲突时，把其中一个竖直抬到另一个上方
      for (const [upper, lower] of [
        [left, right],
        [right, left],
      ]) {
        const raised = upper.raise?.(lower.label.y1 - (upper.label.y2 - upper.label.y1) - LABEL_GAP)
        if (raised && fits(raised) && !labelsOverlap(raised.label, lower.label)) {
          return upper === left ? [raised.label, right.label] : [left.label, raised.label]
        }
      }
    }
  }
  return [first[0].label, second[0].label]
}

export function buildGrooveDiagram(params: GrooveParams): GrooveDiagramLayout {
  const dMajor = Math.max(readNumber(params.dMajor, FALLBACK.dMajor), 1)
  const dMinor = clamp(readNumber(params.dMinor, FALLBACK.dMinor), Math.min(0.5, dMajor * 0.1), dMajor * 0.94)
  const l1 = clamp(readNumber(params.l1, FALLBACK.l1), 0, 300)
  const n1 = clamp(readNumber(params.n1, FALLBACK.n1), l1 + 0.4, 340)
  const n2 = clamp(readNumber(params.n2, FALLBACK.n2), n1 + 0.4, 360)
  const l2 = clamp(readNumber(params.l2, FALLBACK.l2), n2 + 0.4, 380)
  const w = Math.max(readNumber(params.w, FALLBACK.w), 0.5)

  const innerR = OUTER_R * clamp(dMinor / dMajor, 0.24, 0.88)
  const innerTop = CENTER_Y - innerR
  const innerBottom = CENTER_Y + innerR
  const scale = clamp(GROOVE_SPAN_MAX / Math.max(l2, 1), SCALE_MIN, SCALE_MAX)
  const xA = FACE_X - l1 * scale
  const xB = FACE_X - l2 * scale
  const xC = FACE_X - n1 * scale
  const xD = FACE_X - n2 * scale
  const tool = {
    x: FACE_X + TOOL_OFFSET_X,
    y: TOOL_TOP,
    width: clamp(w * scale, TOOL_WIDTH_MIN, TOOL_WIDTH_MAX),
    height: TOOL_HEIGHT,
  }

  const profilePath = [
    `M ${OUTER_LEFT_X} ${OUTER_TOP}`,
    `L ${xB} ${OUTER_TOP}`,
    `L ${xD} ${innerTop}`,
    `L ${xC} ${innerTop}`,
    `L ${xA} ${OUTER_TOP}`,
    `L ${FACE_X} ${OUTER_TOP}`,
    `L ${FACE_X} ${OUTER_BOTTOM}`,
    `L ${xA} ${OUTER_BOTTOM}`,
    `L ${xC} ${innerBottom}`,
    `L ${xD} ${innerBottom}`,
    `L ${xB} ${OUTER_BOTTOM}`,
    `L ${OUTER_LEFT_X} ${OUTER_BOTTOM}`,
  ].join(' ')

  const axialDims: AxialDim[] = [
    { field: 'n1', x: xC, y: AXIAL_ROW.n1, featureY: innerTop },
    { field: 'l1', x: xA, y: AXIAL_ROW.l1, featureY: OUTER_TOP },
    { field: 'n2', x: xD, y: AXIAL_ROW.n2, featureY: innerBottom },
    { field: 'l2', x: xB, y: AXIAL_ROW.l2, featureY: OUTER_BOTTOM },
  ]

  // 跨距放不下标注时靠端面对齐，避免越过端面延伸线与刀具
  const axialLabels = axialDims.map((dim) => {
    const text = symbolValue(dim.field.toUpperCase(), params[dim.field])
    return createLabel({
      key: dim.field,
      field: dim.field,
      kind: 'dim',
      text,
      fontSize: FONT.dim,
      x: faceAlignedX((FACE_X + dim.x) / 2, textWidth(text, FONT.dim)),
      y: dim.y - TEXT_LIFT,
      anchor: 'middle',
    })
  })

  const dMajorLabel = createLabel({
    key: 'dMajor',
    field: 'dMajor',
    kind: 'dim',
    text: symbolValue('D', params.dMajor),
    fontSize: FONT.small,
    x: D_DIM_X - CORNER_OFFSET,
    y: CENTER_Y + 4,
    anchor: 'end',
  })

  const xDimD = (xC + xD) / 2
  const dMinorText = symbolValue('d', params.dMinor)

  // 槽底小径标注放在芯部下沿，与拐点字母分带排布
  const dMinorLabel = createLabel({
    key: 'dMinor',
    field: 'dMinor',
    kind: 'dim',
    text: dMinorText,
    fontSize: FONT.dim,
    x: faceAlignedX(xDimD, textWidth(dMinorText, FONT.dim)),
    y: innerBottom - TEXT_LIFT,
    anchor: 'middle',
    onPart: true,
  })

  const toolText = symbolValue('W', params.w)
  const toolLabel = createLabel({
    key: 'w',
    field: 'w',
    kind: 'dim',
    text: toolText,
    fontSize: FONT.small,
    x: Math.max(tool.x + tool.width / 2 - textWidth(toolText, FONT.small) / 2, FACE_X + 5),
    y: TOOL_TOP - 5,
    anchor: 'start',
  })

  const refLabels: DiagramLabel[] = [
    createLabel({ key: 'ref-F', field: '', kind: 'ref', text: 'F', fontSize: FONT.ref, x: FACE_X + REF_OFFSET_X, y: CENTER_Y - 8, anchor: 'start' }),
    createLabel({ key: 'ref-O', field: '', kind: 'ref', text: 'O', fontSize: FONT.ref, x: FACE_X + REF_OFFSET_X, y: CENTER_Y + 14, anchor: 'start' }),
  ]

  const fixedLabels = [dMajorLabel, dMinorLabel, ...axialLabels, toolLabel, ...refLabels]

  // 拐点字母按候选位置成对择优：均不与其他标注重叠时取靠前的一组
  const notchHeight = innerTop - OUTER_TOP
  const inCore = (label: DiagramLabel) => label.y1 >= innerTop + LABEL_GAP && label.y2 <= innerBottom - LABEL_GAP
  const inNotch = (label: DiagramLabel) => label.y1 >= OUTER_TOP - LABEL_GAP && label.y2 <= innerTop - LABEL_GAP
  const abovePart = (label: DiagramLabel) => label.y2 <= OUTER_TOP - LABEL_GAP
  const coreCandidate = (name: string, field: string, x: number, y: number, anchor: DiagramLabel['anchor']): LabelCandidate => {
    const label = cornerLabel(name, field, x, y, anchor, true)
    return { label, allowed: inCore(label) }
  }
  const notchCandidate = (
    name: string,
    field: string,
    x: number,
    anchor: DiagramLabel['anchor'],
    wallCornerX: number,
    wallMouthX: number,
  ): LabelCandidate => {
    const at = (top: number): LabelCandidate => {
      const label = cornerLabel(name, field, x, top + CAP_RATIO * FONT.corner + LABEL_PAD_Y, anchor, false)
      return { label, allowed: inNotch(label), raise: at }
    }
    // 槽口向上展宽，抬升到刚好避开所在一侧斜壁的高度
    const probe = cornerLabel(name, field, x, innerTop - TEXT_LIFT, anchor, false)
    const reach = anchor === 'end' ? probe.x1 - LABEL_GAP : probe.x2 + LABEL_GAP
    const rise = (notchHeight * (reach - wallCornerX)) / (wallMouthX - wallCornerX)
    return at(Math.min(probe.y1, innerTop - rise))
  }
  const mouthCandidate = (name: string, field: string, x: number, anchor: DiagramLabel['anchor'], y: number): LabelCandidate => {
    const label = cornerLabel(name, field, x, y, anchor, false)
    return { label, allowed: abovePart(label) }
  }

  const mouthPair = (name: string, field: string, x: number, anchor: DiagramLabel['anchor']): LabelCandidate[] =>
    MOUTH_ROWS.map((offset) => mouthCandidate(name, field, x, anchor, OUTER_TOP + offset))

  const [cornerA, cornerB] = placePair(
    mouthPair('a', 'l1', xA + CORNER_OFFSET, 'start'),
    mouthPair('b', 'l2', xB - CORNER_OFFSET, 'end'),
    fixedLabels,
  )

  const [cornerC, cornerD] = placePair(
    [
      coreCandidate('c', 'n1', xC + CORNER_OFFSET, innerTop + CORE_ROWS[0], 'start'),
      coreCandidate('c', 'n1', xC - CORNER_OFFSET, innerTop + CORE_ROWS[0], 'end'),
      notchCandidate('c', 'n1', xC - CORNER_OFFSET, 'end', xD, xB),
      notchCandidate('c', 'n1', xC + CORNER_OFFSET, 'start', xC, xA),
    ],
    [
      coreCandidate('d', 'n2', xD - CORNER_OFFSET, innerTop + CORE_ROWS[0], 'end'),
      coreCandidate('d', 'n2', xD - CORNER_OFFSET, innerTop + CORE_ROWS[1], 'end'),
      notchCandidate('d', 'n2', xD + CORNER_OFFSET, 'start', xC, xA),
      notchCandidate('d', 'n2', xD - CORNER_OFFSET, 'end', xD, xB),
    ],
    [...fixedLabels, cornerA, cornerB],
  )

  const labels = [dMajorLabel, dMinorLabel, ...axialLabels, toolLabel, cornerA, cornerB, cornerC, cornerD, ...refLabels]

  return {
    viewBox: `0 0 ${VIEWBOX_WIDTH} ${VIEWBOX_HEIGHT}`,
    profilePath,
    outerLeftX: OUTER_LEFT_X,
    faceX: FACE_X,
    faceTop: OUTER_TOP,
    faceBottom: OUTER_BOTTOM,
    faceExtTop: FACE_EXT_TOP,
    faceExtBottom: FACE_EXT_BOTTOM,
    centerY: CENTER_Y,
    centerLine: { x1: D_DIM_X + 6, x2: FACE_X + 44 },
    innerTop,
    innerBottom,
    dMajorDim: { x: D_DIM_X, tickHalf: TICK_HALF, top: OUTER_TOP, bottom: OUTER_BOTTOM },
    dMinorDim: {
      x: xDimD,
      tickHalf: TICK_HALF,
      lineTop: dMinorLabel.y1 - 1,
      lineBottom: dMinorLabel.y2 + 1,
    },
    axialDims,
    corners: [
      { field: 'l1', x: xA, y: OUTER_TOP },
      { field: 'l2', x: xB, y: OUTER_TOP },
      { field: 'n1', x: xC, y: innerTop },
      { field: 'n2', x: xD, y: innerTop },
    ],
    tool,
    labels,
  }
}
