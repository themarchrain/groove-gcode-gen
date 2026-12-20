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
  field: 'l3' | 'l1' | 'l4' | 'l2'
  x: number
  y: number
  featureY: number
}

export interface FilletArc {
  field: 'r1' | 'r2'
  path: string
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
  filletArcs: FilletArc[]
  tool: { x: number; y: number; width: number; height: number }
  labels: DiagramLabel[]
}

interface LabelCandidate {
  label: DiagramLabel
  allowed: boolean
  raise?: (top: number) => LabelCandidate
}

// 标注的一个候选位置：left 为首选盒左缘，与已有标注重叠时在 [leftMin, leftMax] 内沿 slide 方向让开
interface LabelSlot {
  anchor: DiagramLabel['anchor']
  left: number
  leftMin: number
  leftMax: number
  y: number
  band: [number, number]
  notch: 'upper' | 'lower' | null
  slide: -1 | 0 | 1
}

interface NotchGeometry {
  innerTop: number
  innerBottom: number
  notchHeight: number
  xA: number
  xB: number
  xC: number
  xD: number
}

interface ScreenFillet {
  radius: number
  wall: { x: number; y: number }
  bottom: { x: number; y: number }
}

const FALLBACK = { d1: 50.5, d2: 27, l1: 3.2, l3: 6, l4: 68, l2: 70.8, w: 4 }

// 左右留白需容纳四位整数加三位小数的 D1 / W 标注盒：左侧看 D_DIM_X，右侧看 FACE_X 到 VIEWBOX_WIDTH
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
// 较短的尺寸靠内一排：L3 / L4 在零件上方，L1 / L2 在零件下方
const AXIAL_ROW = { l4: 22, l3: 42, l1: 198, l2: 218 }
const D_DIM_X = 90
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
const FILLET_TANGENT_MIN = 3
const FILLET_TANGENT_MAX = 14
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
  R: 0.8,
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

// 成对择优放置两个拐点字母：找到互不重叠且避开其他标注的一组时返回 true，否则退回各自的首选位置
function placePair(
  first: LabelCandidate[],
  second: LabelCandidate[],
  obstacles: DiagramLabel[],
): [DiagramLabel, DiagramLabel, boolean] {
  const fits = (candidate: LabelCandidate) =>
    candidate.allowed && obstacles.every((obstacle) => !labelsOverlap(obstacle, candidate.label))
  for (const left of first) {
    for (const right of second) {
      if (!fits(left) || !fits(right)) {
        continue
      }
      if (!labelsOverlap(left.label, right.label)) {
        return [left.label, right.label, true]
      }
      // 两个字母横向冲突时，把其中一个竖直抬到另一个上方
      for (const [upper, lower] of [
        [left, right],
        [right, left],
      ]) {
        const raised = upper.raise?.(lower.label.y1 - (upper.label.y2 - upper.label.y1) - LABEL_GAP)
        if (raised && fits(raised) && !labelsOverlap(raised.label, lower.label)) {
          return upper === left ? [raised.label, right.label, true] : [left.label, raised.label, true]
        }
      }
    }
  }
  return [first[0].label, second[0].label, false]
}

// 圆角在示意图上的屏幕几何：沿槽底与斜壁各取切线长 tangent，得到与两边相切的圆弧
function screenFillet(corner: { x: number; y: number }, mouth: { x: number; y: number }, side: 1 | -1, tangent: number): ScreenFillet {
  const deltaX = mouth.x - corner.x
  const deltaY = mouth.y - corner.y
  const length = Math.hypot(deltaX, deltaY)
  const ux = deltaX / length
  const uy = deltaY / length
  // side 为 1 表示右侧底角（槽底切点在理论顶点左侧）
  return {
    radius: (tangent * (1 + side * ux)) / Math.abs(uy),
    wall: { x: corner.x + tangent * ux, y: corner.y + tangent * uy },
    bottom: { x: corner.x - side * tangent, y: corner.y },
  }
}

// 槽内标注避开两侧斜壁所需的抬升 / 下沉量；斜壁竖直且被标注压到时放不下，返回 null
function notchLift(
  box: Pick<DiagramLabel, 'x1' | 'x2' | 'y1' | 'y2'>,
  notch: 'upper' | 'lower',
  groove: NotchGeometry,
): number | null {
  const { innerTop, innerBottom, notchHeight, xA, xB, xC, xD } = groove
  // 盒子靠槽底的一边离槽底线的距离，斜壁在这个距离上的横向位置
  const depth = notch === 'upper' ? innerTop - box.y2 : box.y1 - innerBottom
  const wallX = (cornerX: number, mouthX: number) => cornerX + (depth * (mouthX - cornerX)) / notchHeight
  let lift = 0
  if (box.x1 < wallX(xD, xB)) {
    if (xD === xB) {
      return null
    }
    lift = Math.max(lift, ((wallX(xD, xB) - box.x1) * notchHeight) / (xD - xB))
  }
  if (box.x2 > wallX(xC, xA)) {
    if (xC === xA) {
      return null
    }
    lift = Math.max(lift, ((box.x2 - wallX(xC, xA)) * notchHeight) / (xA - xC))
  }
  return lift
}

// 依次尝试各个候选位置：与已有标注重叠时在允许范围内让开，全部放不下返回 null
function placeInSlots(
  make: (anchor: DiagramLabel['anchor'], x: number, y: number) => DiagramLabel,
  slots: LabelSlot[],
  groove: NotchGeometry,
  obstacles: DiagramLabel[],
): DiagramLabel | null {
  for (const slot of slots) {
    const anchorX = (left: number, width: number) =>
      slot.anchor === 'start' ? left + LABEL_PAD_X : slot.anchor === 'end' ? left + width - LABEL_PAD_X : left + width / 2
    const settle = (left: number): DiagramLabel | null => {
      const probe = make(slot.anchor, 0, slot.y)
      const width = probe.x2 - probe.x1
      let { y } = slot
      if (slot.notch) {
        const lift = notchLift(make(slot.anchor, anchorX(left, width), y), slot.notch, groove)
        if (lift === null) {
          return null
        }
        y += (slot.notch === 'upper' ? -1 : 1) * (lift > 0 ? lift + LABEL_GAP : 0)
      }
      const label = make(slot.anchor, anchorX(left, width), y)
      return label.y1 >= slot.band[0] && label.y2 <= slot.band[1] ? label : null
    }
    let left = clamp(slot.left, slot.leftMin, slot.leftMax)
    const visited = new Set<number>()
    for (let attempt = 0; attempt <= obstacles.length * 2; attempt++) {
      const key = Math.round(left * 100)
      if (visited.has(key)) {
        break
      }
      visited.add(key)
      const label = settle(left)
      if (!label) {
        break
      }
      const hits = obstacles.filter((obstacle) => labelsOverlap(label, obstacle))
      if (hits.length === 0) {
        return label
      }
      const width = label.x2 - label.x1
      // 让到冲突标注的左侧（盒右缘贴着最靠左的 x1）或右侧（盒左缘贴着最靠右的 x2）
      const options: number[] = []
      if (slot.slide <= 0) {
        options.push(Math.min(...hits.map((hit) => hit.x1)) - LABEL_GAP - width)
      }
      if (slot.slide >= 0) {
        options.push(Math.max(...hits.map((hit) => hit.x2)) + LABEL_GAP)
      }
      const valid = options.filter(
        (value) => value >= slot.leftMin && value <= slot.leftMax && !visited.has(Math.round(value * 100)),
      )
      if (valid.length === 0) {
        break
      }
      valid.sort((a, b) => Math.abs(a - left) - Math.abs(b - left))
      left = valid[0]
    }
  }
  return null
}

// 槽内与芯部都放不下拐点字母时，把 b / d / c / a 按拐点自左向右的顺序并排放到槽口上方一行
function fanOutMouthCorners(xA: number, xB: number, xC: number, xD: number): DiagramLabel[] {
  const order = [
    { name: 'b', field: 'l2', x: xB - CORNER_OFFSET },
    { name: 'd', field: 'l4', x: xD - CORNER_OFFSET / 2 },
    { name: 'c', field: 'l3', x: xC + CORNER_OFFSET / 2 },
    { name: 'a', field: 'l1', x: xA + CORNER_OFFSET },
  ]
  const row = OUTER_TOP + MOUTH_ROWS[0]
  const widths = order.map((item) => {
    const box = cornerLabel(item.name, item.field, item.x, row, 'middle', false)
    return box.x2 - box.x1
  })
  const total = widths.reduce((sum, width) => sum + width, 0) + LABEL_GAP * (order.length - 1)
  let left = clamp((order[0].x + order[order.length - 1].x) / 2 - total / 2, LABEL_PAD_X, FACE_X - 5 - total)
  return order.map((item, index) => {
    const label = cornerLabel(item.name, item.field, left + widths[index] / 2, row, 'middle', false)
    left += widths[index] + LABEL_GAP
    return label
  })
}

// activeField 为正在聚焦或悬停的输入框：半径为 0 时 R 标注只在此时出现，给联动高亮一个落点
export function buildGrooveDiagram(params: GrooveParams, activeField: string | null = null): GrooveDiagramLayout {
  const d1 = Math.max(readNumber(params.d1, FALLBACK.d1), 1)
  const d2 = clamp(readNumber(params.d2, FALLBACK.d2), Math.min(0.5, d1 * 0.1), d1 * 0.94)
  const l1 = clamp(readNumber(params.l1, FALLBACK.l1), 0, 300)
  const l3 = clamp(readNumber(params.l3, FALLBACK.l3), l1 + 0.4, 340)
  const l4 = clamp(readNumber(params.l4, FALLBACK.l4), l3 + 0.4, 360)
  const l2 = clamp(readNumber(params.l2, FALLBACK.l2), l4 + 0.4, 380)
  const w = Math.max(readNumber(params.w, FALLBACK.w), 0.5)
  const r1 = Math.max(readNumber(params.r1, 0), 0)
  const r2 = Math.max(readNumber(params.r2, 0), 0)

  const innerR = OUTER_R * clamp(d2 / d1, 0.24, 0.88)
  const innerTop = CENTER_Y - innerR
  const innerBottom = CENTER_Y + innerR
  const notchHeight = innerTop - OUTER_TOP
  const scale = clamp(GROOVE_SPAN_MAX / Math.max(l2, 1), SCALE_MIN, SCALE_MAX)
  const xA = FACE_X - l1 * scale
  const xB = FACE_X - l2 * scale
  const xC = FACE_X - l3 * scale
  const xD = FACE_X - l4 * scale
  const tool = {
    x: FACE_X + TOOL_OFFSET_X,
    y: TOOL_TOP,
    width: clamp(w * scale, TOOL_WIDTH_MIN, TOOL_WIDTH_MAX),
    height: TOOL_HEIGHT,
  }

  // 圆角的屏幕切线长随半径与 Z 向比例变化，并限制在半个槽底与斜壁长度之内，两侧圆弧不会相遇或越过槽口
  const screenTangent = (radius: number, mouthX: number, cornerX: number) =>
    radius > 0
      ? Math.min(
          clamp(radius * scale, FILLET_TANGENT_MIN, FILLET_TANGENT_MAX),
          (xC - xD) / 2,
          Math.hypot(mouthX - cornerX, notchHeight) * 0.9,
        )
      : 0
  const tangentRight = screenTangent(r1, xA, xC)
  const tangentLeft = screenTangent(r2, xB, xD)
  const px = (value: number) => Math.round(value * 100) / 100
  const arcTo = (fillet: ScreenFillet, sweep: 0 | 1, to: 'wall' | 'bottom') => {
    const point = to === 'wall' ? fillet.wall : fillet.bottom
    return `A ${px(fillet.radius)} ${px(fillet.radius)} 0 0 ${sweep} ${px(point.x)} ${px(point.y)}`
  }
  // 沿斜壁下行进入圆角（斜壁切点 → 圆弧 → 槽底切点）与沿槽底离开圆角；未倒圆时直接连到理论顶点
  const intoFillet = (corner: { x: number; y: number }, fillet: ScreenFillet | null, sweep: 0 | 1): string[] =>
    fillet
      ? [`L ${px(fillet.wall.x)} ${px(fillet.wall.y)}`, arcTo(fillet, sweep, 'bottom')]
      : [`L ${corner.x} ${corner.y}`]
  const outOfFillet = (corner: { x: number; y: number }, fillet: ScreenFillet | null, sweep: 0 | 1): string[] =>
    fillet
      ? [`L ${px(fillet.bottom.x)} ${px(fillet.bottom.y)}`, arcTo(fillet, sweep, 'wall')]
      : [`L ${corner.x} ${corner.y}`]
  const filletAt = (corner: { x: number; y: number }, mouth: { x: number; y: number }, side: 1 | -1, tangent: number) =>
    tangent > 0 ? screenFillet(corner, mouth, side, tangent) : null
  const vertexRight = { x: xC, y: innerTop }
  const vertexLeft = { x: xD, y: innerTop }
  const lowerRight = { x: xC, y: innerBottom }
  const lowerLeft = { x: xD, y: innerBottom }
  const upperRightFillet = filletAt(vertexRight, { x: xA, y: OUTER_TOP }, 1, tangentRight)
  const upperLeftFillet = filletAt(vertexLeft, { x: xB, y: OUTER_TOP }, -1, tangentLeft)
  const lowerRightFillet = filletAt(lowerRight, { x: xA, y: OUTER_BOTTOM }, 1, tangentRight)
  const lowerLeftFillet = filletAt(lowerLeft, { x: xB, y: OUTER_BOTTOM }, -1, tangentLeft)

  const profilePath = [
    `M ${OUTER_LEFT_X} ${OUTER_TOP}`,
    `L ${xB} ${OUTER_TOP}`,
    ...intoFillet(vertexLeft, upperLeftFillet, 1),
    ...outOfFillet(vertexRight, upperRightFillet, 1),
    `L ${xA} ${OUTER_TOP}`,
    `L ${FACE_X} ${OUTER_TOP}`,
    `L ${FACE_X} ${OUTER_BOTTOM}`,
    `L ${xA} ${OUTER_BOTTOM}`,
    ...intoFillet(lowerRight, lowerRightFillet, 0),
    ...outOfFillet(lowerLeft, lowerLeftFillet, 0),
    `L ${xB} ${OUTER_BOTTOM}`,
    `L ${OUTER_LEFT_X} ${OUTER_BOTTOM}`,
  ].join(' ')

  // 供联动高亮单独描出的圆弧：上下剖面各一段
  const highlightArc = (fillet: ScreenFillet, sweep: 0 | 1) =>
    `M ${px(fillet.wall.x)} ${px(fillet.wall.y)} ${arcTo(fillet, sweep, 'bottom')}`
  const filletArcs: FilletArc[] = []
  if (upperRightFillet && lowerRightFillet) {
    filletArcs.push({ field: 'r1', path: `${highlightArc(upperRightFillet, 1)} ${highlightArc(lowerRightFillet, 0)}` })
  }
  if (upperLeftFillet && lowerLeftFillet) {
    filletArcs.push({ field: 'r2', path: `${highlightArc(upperLeftFillet, 1)} ${highlightArc(lowerLeftFillet, 0)}` })
  }

  const axialDims: AxialDim[] = [
    { field: 'l3', x: xC, y: AXIAL_ROW.l3, featureY: innerTop },
    { field: 'l4', x: xD, y: AXIAL_ROW.l4, featureY: innerTop },
    { field: 'l1', x: xA, y: AXIAL_ROW.l1, featureY: OUTER_BOTTOM },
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
    key: 'd1',
    field: 'd1',
    kind: 'dim',
    text: symbolValue('D1', params.d1),
    fontSize: FONT.small,
    x: D_DIM_X - CORNER_OFFSET,
    y: CENTER_Y + 4,
    anchor: 'end',
  })

  const xDimD = (xC + xD) / 2
  const dMinorText = symbolValue('D2', params.d2)

  // 槽底小径标注放在芯部下沿，与拐点字母分带排布
  const dMinorLabel = createLabel({
    key: 'd2',
    field: 'd2',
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

  const [cornerA, cornerB, mouthFits] = placePair(
    mouthPair('a', 'l1', xA + CORNER_OFFSET, 'start'),
    mouthPair('b', 'l2', xB - CORNER_OFFSET, 'end'),
    fixedLabels,
  )

  const [cornerC, cornerD, bottomFits] = placePair(
    [
      coreCandidate('c', 'l3', xC + CORNER_OFFSET, innerTop + CORE_ROWS[0], 'start'),
      coreCandidate('c', 'l3', xC - CORNER_OFFSET, innerTop + CORE_ROWS[0], 'end'),
      notchCandidate('c', 'l3', xC - CORNER_OFFSET, 'end', xD, xB),
      notchCandidate('c', 'l3', xC + CORNER_OFFSET, 'start', xC, xA),
    ],
    [
      coreCandidate('d', 'l4', xD - CORNER_OFFSET, innerTop + CORE_ROWS[0], 'end'),
      coreCandidate('d', 'l4', xD - CORNER_OFFSET, innerTop + CORE_ROWS[1], 'end'),
      notchCandidate('d', 'l4', xD + CORNER_OFFSET, 'start', xC, xA),
      notchCandidate('d', 'l4', xD - CORNER_OFFSET, 'end', xD, xB),
    ],
    [...fixedLabels, cornerA, cornerB],
  )

  // 极窄槽加细芯时槽内与芯部都放不下 c / d，退而把四个拐点字母并排到槽口上方，保证互不重叠
  const [cornerA2, cornerB2, cornerC2, cornerD2] =
    mouthFits && bottomFits
      ? [cornerA, cornerB, cornerC, cornerD]
      : fanOutMouthCorners(xA, xB, xC, xD)

  const labels = [dMajorLabel, dMinorLabel, ...axialLabels, toolLabel, cornerA2, cornerB2, cornerC2, cornerD2, ...refLabels]

  // R 标注最后放置，只避让、不挪动其他标注：依次尝试上槽内、下槽内、芯部 D2 标注左侧、槽口上方
  const groove: NotchGeometry = { innerTop, innerBottom, notchHeight, xA, xB, xC, xD }
  const placeFilletLabel = (key: 'r1' | 'r2', symbol: string, raw: string, side: 1 | -1, tangent: number): DiagramLabel => {
    // 标注贴在圆弧靠槽内的一侧：右侧圆角在拐点左边，左侧圆角在拐点右边
    const cornerX = side > 0 ? xC : xD
    const besideX = cornerX - side * (CORNER_OFFSET + tangent)
    const sideAnchor: DiagramLabel['anchor'] = side > 0 ? 'end' : 'start'
    const inwardSlide: -1 | 1 = side > 0 ? -1 : 1
    const text = symbolValue(symbol, raw)
    const boxWidth = textWidth(text, FONT.dim) + LABEL_PAD_X * 2
    const make = (anchor: DiagramLabel['anchor'], x: number, y: number) =>
      createLabel({ key, field: key, kind: 'dim', text, fontSize: FONT.dim, x, y, anchor })
    const boxLeftOf = (anchor: DiagramLabel['anchor'], anchorX: number) =>
      anchor === 'end' ? anchorX + LABEL_PAD_X - boxWidth : anchor === 'start' ? anchorX - LABEL_PAD_X : anchorX - boxWidth / 2
    const leftMin = LABEL_PAD_X
    const leftMax = FACE_X - 5 - boxWidth
    const besideLeft = clamp(boxLeftOf(sideAnchor, besideX), leftMin, leftMax)
    const slots: LabelSlot[] = [
      {
        anchor: sideAnchor,
        left: besideLeft,
        leftMin,
        leftMax,
        y: innerTop - TEXT_LIFT,
        band: [OUTER_TOP + LABEL_GAP, innerTop - LABEL_GAP],
        notch: 'upper',
        slide: inwardSlide,
      },
      {
        anchor: sideAnchor,
        left: besideLeft,
        leftMin,
        leftMax,
        y: innerBottom + LABEL_GAP + 2 + CAP_RATIO * FONT.dim + LABEL_PAD_Y,
        band: [innerBottom + LABEL_GAP, OUTER_BOTTOM - LABEL_GAP],
        notch: 'lower',
        slide: inwardSlide,
      },
      {
        anchor: 'end',
        left: dMinorLabel.x1 - LABEL_GAP - boxWidth,
        leftMin,
        leftMax,
        y: dMinorLabel.y,
        band: [innerTop + LABEL_GAP, innerBottom - LABEL_GAP],
        notch: null,
        slide: -1,
      },
      {
        anchor: sideAnchor,
        left: boxLeftOf(sideAnchor, cornerX - side * CORNER_OFFSET),
        leftMin,
        leftMax,
        y: OUTER_TOP + MOUTH_ROWS[0],
        band: [0, OUTER_TOP - LABEL_GAP],
        notch: null,
        slide: 0,
      },
    ]
    return placeInSlots(make, slots, groove, labels) ?? make(sideAnchor, besideX, innerTop - TEXT_LIFT)
  }
  if (r1 > 0 || activeField === 'r1') {
    labels.push(placeFilletLabel('r1', 'R1', params.r1, 1, tangentRight))
  }
  if (r2 > 0 || activeField === 'r2') {
    labels.push(placeFilletLabel('r2', 'R2', params.r2, -1, tangentLeft))
  }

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
    filletArcs,
    corners: [
      { field: 'l1', x: xA, y: OUTER_TOP },
      { field: 'l2', x: xB, y: OUTER_TOP },
      { field: 'l3', x: xC, y: innerTop },
      { field: 'l4', x: xD, y: innerTop },
    ],
    tool,
    labels,
  }
}
