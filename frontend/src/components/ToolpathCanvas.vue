<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import type { CalculateResult, GeometryPreview, GrooveParams, ToolStep } from '../types/cam'
import { isOriginApproachStep, type ViewportMode } from '../composables/usePlayback'
import { allowanceSideProfile } from '../utils/toolpathGeometry'

const props = withDefaults(
  defineProps<{
    result: CalculateResult | null
    params: GrooveParams
    activeStepIndex: number
    segmentProgress: number
    currentZ: number
    currentX: number
    viewportMode: ViewportMode
    invalid?: boolean
  }>(),
  {
    invalid: false,
  },
)

interface Point {
  x: number
  y: number
}

interface Rect {
  x0: number
  y0: number
  x1: number
  y1: number
}

interface WorldBounds {
  zMin: number
  zMax: number
  rMin: number
  rMax: number
}

interface PlotTransform {
  bounds: WorldBounds
  zCenter: number
  rCenter: number
  baseScale: number
  scale: number
  cx: number
  cy: number
  xOfZ: (z: number) => number
  yOfR: (r: number) => number
  screen: (z: number, r: number) => Point
}

const PADDING = 36
const EDGE_INSET = 12
const MIN_ZOOM = 0.35
const MAX_ZOOM = 48
const TOOL_BODY_HEIGHT_MM = 6

const stageRef = ref<HTMLElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)
const view = reactive({ width: 0, height: 0, dpr: 1 })
const camera = reactive({ zoom: 1, panX: 0, panY: 0 })
const isDragging = ref(false)

let resizeObserver: ResizeObserver | null = null
let observedStage: HTMLElement | null = null
let dragPointerId: number | null = null
let dragStartX = 0
let dragStartY = 0
let dragPanX = 0
let dragPanY = 0
let lastCameraResult: CalculateResult | null = null
let lastCameraMode: ViewportMode | null = null
let drawRaf = 0

const steps = computed<ToolStep[]>(() => {
  if (!props.result?.valid || !Array.isArray(props.result.steps)) {
    return []
  }
  return props.result.steps
})

const geometry = computed<GeometryPreview | null>(() => {
  if (!props.result?.valid) {
    return null
  }
  return props.result.geometry ?? null
})

const resultValid = computed(() => geometry.value !== null)

const activeStep = computed<ToolStep | null>(() => {
  const list = steps.value
  if (list.length === 0) {
    return null
  }
  return list[Math.min(Math.max(props.activeStepIndex, 0), list.length - 1)] ?? null
})

function readParamNumber(value: string | undefined, fallback: number): number {
  if (typeof value !== 'string' || value.trim() === '') {
    return fallback
  }
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : fallback
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), max)
}

const toolWidth = computed(() => {
  const g = geometry.value
  if (g && Number.isFinite(g.toolWidth) && g.toolWidth > 0) {
    return g.toolWidth
  }
  const fallback = readParamNumber(props.params.w, 4)
  return fallback > 0 ? fallback : 4
})

const layerCount = computed(() => (props.result?.valid ? props.result.layerCount ?? 0 : 0))

const hudLayerNumber = computed<number | null>(() => {
  const step = activeStep.value
  if (!step || !resultValid.value) {
    return null
  }
  if (step.layerIndex > 0) {
    return Math.min(step.layerIndex, layerCount.value)
  }
  if (step.phase === 'exit') {
    return layerCount.value
  }
  return 0
})

const hudLayerText = computed(() => {
  if (hudLayerNumber.value === null) {
    return '— / —'
  }
  return `${hudLayerNumber.value} / ${layerCount.value}`
})

const phaseLabel = computed(() => {
  const step = activeStep.value
  if (!step) {
    return ''
  }
  switch (step.phase) {
    case 'approach':
      return step.layerIndex === 0 ? '快速定位' : '层间定位'
    case 'plunge_mid':
      return '中点下切'
    case 'retract':
      return '抬刀'
    case 'step_left':
      return '向左扩切'
    case 'step_right':
      return '向右扩切'
    case 'exit':
      return '安全退刀'
    default:
      return step.phase
  }
})

const hudInstruction = computed(() => activeStep.value?.gcodeLine ?? '—')

const hudZText = computed(() =>
  activeStep.value ? `${props.currentZ.toFixed(3)} mm` : '—',
)

const hudXText = computed(() =>
  activeStep.value ? `${props.currentX.toFixed(3)} mm` : '—',
)

const hudToolRange = computed(() => {
  if (!activeStep.value) {
    return '—'
  }
  const endZ = props.currentZ + toolWidth.value
  return `[${props.currentZ.toFixed(3)}, ${endZ.toFixed(3)}]`
})

function resolveDimensions() {
  const g = geometry.value
  const D = Math.max(g ? g.dMajor : readParamNumber(props.params.d1, 50.5), 1)
  const l2 = Math.max(g ? Math.abs(g.zPointB) : readParamNumber(props.params.l2, 70.8), 1)
  const zStart = g ? g.zStart : readParamNumber(props.params.zStart, 3)
  return { D, l2, zStart }
}

function computeBounds(): WorldBounds {
  const { D, l2, zStart } = resolveDimensions()
  if (props.viewportMode === 'all') {
    let zMin = -l2 - 8
    let zMax = Math.max(zStart + 5, 10)
    let rMax = D / 2 + 8
    if (resultValid.value) {
      for (const step of steps.value) {
        const zLo = Math.min(step.fromZ, step.toZ)
        const zHi = Math.max(step.fromZ, step.toZ)
        if (zLo < zMin) {
          zMin = zLo
        }
        if (zHi > zMax) {
          zMax = zHi
        }
        const stepMaxR = Math.max(step.fromX, step.toX) / 2
        if (stepMaxR > rMax) {
          rMax = stepMaxR
        }
      }
      const g = geometry.value
      if (g) {
        zMin = Math.min(zMin, -Math.abs(g.zPointB) - 8)
        zMax = Math.max(zMax, g.zStart + 5)
        rMax = Math.max(rMax, g.dMajor / 2 + 8)
      }
    }
    return {
      zMin: zMin - 6,
      zMax: zMax + 6,
      rMin: -(D / 2) - 6,
      rMax: rMax + 6,
    }
  }
  return {
    zMin: -l2 - 8,
    zMax: Math.max(zStart + 5, 10),
    rMin: -(D / 2) - 4,
    rMax: D / 2 + 8,
  }
}

function createTransform(width: number, height: number): PlotTransform {
  const bounds = computeBounds()
  const viewW = Math.max(1, width - PADDING * 2)
  const viewH = Math.max(1, height - PADDING * 2)
  const zRange = Math.max(bounds.zMax - bounds.zMin, 0.0001)
  const rRange = Math.max(bounds.rMax - bounds.rMin, 0.0001)
  const baseScale = Math.min(viewW / zRange, viewH / rRange)
  const scale = baseScale * camera.zoom
  const zCenter = (bounds.zMin + bounds.zMax) / 2
  const rCenter = (bounds.rMin + bounds.rMax) / 2
  const cx = width / 2
  const cy = height / 2
  const xOfZ = (z: number) => cx + (z - zCenter) * scale + camera.panX
  const yOfR = (r: number) => cy - (r - rCenter) * scale + camera.panY
  return {
    bounds,
    zCenter,
    rCenter,
    baseScale,
    scale,
    cx,
    cy,
    xOfZ,
    yOfR,
    screen: (z: number, r: number) => ({ x: xOfZ(z), y: yOfR(r) }),
  }
}

function edgeClipRect(): Rect {
  return {
    x0: EDGE_INSET,
    y0: EDGE_INSET,
    x1: Math.max(EDGE_INSET + 1, view.width - EDGE_INSET),
    y1: Math.max(EDGE_INSET + 1, view.height - EDGE_INSET),
  }
}

function pointInRect(point: Point, rect: Rect): boolean {
  return point.x >= rect.x0 && point.x <= rect.x1 && point.y >= rect.y0 && point.y <= rect.y1
}

function clipLineToRect(p0: Point, p1: Point, rect: Rect): { t0: number; t1: number } | null {
  const dx = p1.x - p0.x
  const dy = p1.y - p0.y
  let t0 = 0
  let t1 = 1
  const checks: Array<[number, number]> = [
    [-dx, p0.x - rect.x0],
    [dx, rect.x1 - p0.x],
    [-dy, p0.y - rect.y0],
    [dy, rect.y1 - p0.y],
  ]
  for (const [p, q] of checks) {
    if (p === 0) {
      if (q < 0) {
        return null
      }
      continue
    }
    const ratio = q / p
    if (p < 0) {
      if (ratio > t1) {
        return null
      }
      if (ratio > t0) {
        t0 = ratio
      }
    } else {
      if (ratio < t0) {
        return null
      }
      if (ratio < t1) {
        t1 = ratio
      }
    }
  }
  return { t0, t1 }
}

function drawArrowHead(ctx: CanvasRenderingContext2D, x: number, y: number, dx: number, dy: number, color: string) {
  const length = Math.hypot(dx, dy)
  if (length < 1e-6) {
    return
  }
  const angle = Math.atan2(dy, dx)
  ctx.save()
  ctx.translate(x, y)
  ctx.rotate(angle)
  ctx.beginPath()
  ctx.moveTo(2, 0)
  ctx.lineTo(-8, 4)
  ctx.lineTo(-8, -4)
  ctx.closePath()
  ctx.fillStyle = color
  ctx.fill()
  ctx.restore()
}

interface SegmentStyle {
  color: string
  lineWidth: number
  dash: number[]
}

function drawSegmentWithArrows(
  ctx: CanvasRenderingContext2D,
  p0: Point,
  p1: Point,
  style: SegmentStyle,
) {
  const rect = edgeClipRect()
  const startOutside = !pointInRect(p0, rect)
  const endOutside = !pointInRect(p1, rect)
  ctx.save()
  ctx.strokeStyle = style.color
  ctx.lineWidth = style.lineWidth
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'
  ctx.setLineDash(style.dash)

  if (!startOutside && !endOutside) {
    ctx.beginPath()
    ctx.moveTo(p0.x, p0.y)
    ctx.lineTo(p1.x, p1.y)
    ctx.stroke()
    ctx.restore()
    return
  }

  const clip = clipLineToRect(p0, p1, rect)
  if (!clip) {
    const dx = p1.x - p0.x
    const dy = p1.y - p0.y
    if (Math.hypot(dx, dy) >= 0.5) {
      const midX = (p0.x + p1.x) / 2
      const midY = (p0.y + p1.y) / 2
      ctx.setLineDash([])
      if (Math.abs(dx) >= Math.abs(dy)) {
        const direction = dx >= 0 ? 1 : -1
        const edgeX = direction > 0 ? rect.x1 : rect.x0
        const anchorY = clamp(midY, rect.y0 + 76, rect.y1 - 24)
        ctx.beginPath()
        ctx.moveTo(edgeX - direction * 16, anchorY)
        ctx.lineTo(edgeX, anchorY)
        ctx.stroke()
        drawArrowHead(ctx, edgeX, anchorY, direction, 0, style.color)
      } else {
        const direction = dy >= 0 ? 1 : -1
        const edgeY = direction > 0 ? rect.y1 : rect.y0
        const anchorX = clamp(midX, rect.x0 + 40, rect.x1 - 40)
        ctx.beginPath()
        ctx.moveTo(anchorX, edgeY - direction * 16)
        ctx.lineTo(anchorX, edgeY)
        ctx.stroke()
        drawArrowHead(ctx, anchorX, edgeY, 0, direction, style.color)
      }
    }
    ctx.restore()
    return
  }
  const a = {
    x: p0.x + (p1.x - p0.x) * clip.t0,
    y: p0.y + (p1.y - p0.y) * clip.t0,
  }
  const b = {
    x: p0.x + (p1.x - p0.x) * clip.t1,
    y: p0.y + (p1.y - p0.y) * clip.t1,
  }
  ctx.beginPath()
  ctx.moveTo(a.x, a.y)
  ctx.lineTo(b.x, b.y)
  ctx.stroke()
  ctx.setLineDash([])
  if (startOutside) {
    drawArrowHead(ctx, a.x, a.y, a.x - b.x, a.y - b.y, style.color)
  }
  if (endOutside) {
    drawArrowHead(ctx, b.x, b.y, b.x - a.x, b.y - a.y, style.color)
  }
  ctx.restore()
}

function roundedRectPath(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  width: number,
  height: number,
  radius: number,
) {
  const r = Math.min(radius, Math.abs(width) / 2, Math.abs(height) / 2)
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + width - r, y)
  ctx.arcTo(x + width, y, x + width, y + r, r)
  ctx.lineTo(x + width, y + height - r)
  ctx.arcTo(x + width, y + height, x + width - r, y + height, r)
  ctx.lineTo(x + r, y + height)
  ctx.arcTo(x, y + height, x, y + height - r, r)
  ctx.lineTo(x, y + r)
  ctx.arcTo(x, y, x + r, y, r)
  ctx.closePath()
}

function chooseGridStep(scale: number): number {
  const candidates = [1, 2, 5, 10, 20, 50, 100, 200, 500]
  for (const candidate of candidates) {
    if (candidate * scale >= 14) {
      return candidate
    }
  }
  return 500
}

function drawLayer0(ctx: CanvasRenderingContext2D, tr: PlotTransform) {
  const width = view.width
  const height = view.height
  ctx.fillStyle = '#0B1120'
  ctx.fillRect(0, 0, width, height)

  const zLeft = tr.zCenter + (0 - tr.cx - camera.panX) / tr.scale
  const zRight = tr.zCenter + (width - tr.cx - camera.panX) / tr.scale
  const rTop = tr.rCenter - (0 - tr.cy - camera.panY) / tr.scale
  const rBottom = tr.rCenter - (height - tr.cy - camera.panY) / tr.scale
  const zMinVisible = Math.min(zLeft, zRight)
  const zMaxVisible = Math.max(zLeft, zRight)
  const rMinVisible = Math.min(rTop, rBottom)
  const rMaxVisible = Math.max(rTop, rBottom)

  const gridStep = chooseGridStep(tr.scale)
  const majorEvery = 5
  const minorPath = new Path2D()
  const majorPath = new Path2D()

  const firstZIndex = Math.floor(zMinVisible / gridStep)
  const lastZIndex = Math.ceil(zMaxVisible / gridStep)
  for (let i = firstZIndex; i <= lastZIndex; i++) {
    const target = i % majorEvery === 0 ? majorPath : minorPath
    const x = tr.xOfZ(i * gridStep)
    target.moveTo(x, 0)
    target.lineTo(x, height)
  }

  const firstRIndex = Math.floor(rMinVisible / gridStep)
  const lastRIndex = Math.ceil(rMaxVisible / gridStep)
  for (let j = firstRIndex; j <= lastRIndex; j++) {
    const target = j % majorEvery === 0 ? majorPath : minorPath
    const y = tr.yOfR(j * gridStep)
    target.moveTo(0, y)
    target.lineTo(width, y)
  }

  ctx.save()
  ctx.lineWidth = 1
  ctx.strokeStyle = 'rgba(30, 41, 59, 0.82)'
  ctx.stroke(minorPath)
  ctx.strokeStyle = 'rgba(51, 65, 85, 0.58)'
  ctx.stroke(majorPath)
  ctx.restore()

  const faceX = tr.xOfZ(0)
  if (faceX >= -2 && faceX <= width + 2) {
    ctx.save()
    ctx.strokeStyle = 'rgba(100, 116, 139, 0.58)'
    ctx.lineWidth = 1.2
    ctx.beginPath()
    ctx.moveTo(faceX, 0)
    ctx.lineTo(faceX, height)
    ctx.stroke()
    ctx.restore()
  }

  const centerY = tr.yOfR(0)
  if (centerY >= -2 && centerY <= height + 2) {
    ctx.save()
    ctx.strokeStyle = 'rgba(71, 85, 105, 0.9)'
    ctx.lineWidth = 1
    ctx.setLineDash([12, 4, 2, 4])
    ctx.beginPath()
    ctx.moveTo(0, centerY)
    ctx.lineTo(width, centerY)
    ctx.stroke()
    ctx.restore()
  }
}

function drawLabel(
  ctx: CanvasRenderingContext2D,
  text: string,
  x: number,
  y: number,
  align: CanvasTextAlign,
  color = '#E2E8F0',
) {
  ctx.save()
  ctx.font = '600 11px "Lato", "Microsoft YaHei UI", "Segoe UI", sans-serif'
  ctx.textAlign = align
  ctx.textBaseline = 'middle'
  ctx.lineJoin = 'round'
  ctx.lineWidth = 3
  ctx.strokeStyle = 'rgba(11, 17, 32, 0.92)'
  ctx.strokeText(text, x, y)
  ctx.fillStyle = color
  ctx.fillText(text, x, y)
  ctx.restore()
}

function drawVertex(ctx: CanvasRenderingContext2D, point: Point, radius = 3) {
  ctx.save()
  ctx.beginPath()
  ctx.arc(point.x, point.y, radius, 0, Math.PI * 2)
  ctx.fillStyle = '#E2E8F0'
  ctx.fill()
  ctx.strokeStyle = '#0B1120'
  ctx.lineWidth = 1.4
  ctx.stroke()
  ctx.restore()
}

// 倒圆角后理论顶点不在成品轮廓上，改为浅色虚线小十字，便于核对 L3 / L4 的位置
function drawTheoreticalVertex(ctx: CanvasRenderingContext2D, point: Point) {
  ctx.save()
  ctx.strokeStyle = '#94A3B8'
  ctx.lineWidth = 1.2
  ctx.setLineDash([2, 2])
  ctx.beginPath()
  ctx.moveTo(point.x - 5, point.y)
  ctx.lineTo(point.x + 5, point.y)
  ctx.moveTo(point.x, point.y - 5)
  ctx.lineTo(point.x, point.y + 5)
  ctx.stroke()
  ctx.restore()
}

type FilletPreview = GeometryPreview['rightFillet']

// 沿当前路径描出底角圆弧：from 为 'wall' 时从斜壁切点进圆弧，为 'bottom' 时从槽底切点进圆弧
function traceFilletArc(
  ctx: CanvasRenderingContext2D,
  tr: PlotTransform,
  fillet: FilletPreview,
  mirror: 1 | -1,
  from: 'wall' | 'bottom',
) {
  if (!(fillet && fillet.radius > 0)) {
    return
  }
  const center = tr.screen(fillet.centerZ, mirror * fillet.centerR)
  const wall = tr.screen(fillet.wallTanZ, mirror * fillet.wallTanR)
  const bottom = tr.screen(fillet.bottomTanZ, mirror * (fillet.centerR - fillet.radius))
  const radiusPx = fillet.radius * tr.scale
  const wallAngle = Math.atan2(wall.y - center.y, wall.x - center.x)
  const bottomAngle = Math.atan2(bottom.y - center.y, bottom.x - center.x)
  // 上半剖面向下凹、下半剖面向上凹，同一侧两个半剖面的绕向相反
  const anticlockwise = mirror < 0
  if (from === 'wall') {
    ctx.lineTo(wall.x, wall.y)
    ctx.arc(center.x, center.y, radiusPx, wallAngle, bottomAngle, anticlockwise)
  } else {
    ctx.lineTo(bottom.x, bottom.y)
    ctx.arc(center.x, center.y, radiusPx, bottomAngle, wallAngle, anticlockwise)
  }
}

// 从坐标原点沿 +z 侧到槽左侧外圆描出半个剖面：a →（右底角圆弧）→ 槽底 →（左底角圆弧）→ b
function traceGrooveProfile(ctx: CanvasRenderingContext2D, tr: PlotTransform, g: GeometryPreview, mirror: 1 | -1) {
  const outerR = g.dMajor / 2
  const innerR = g.dMinor / 2
  const zLeft = g.zPointB - 8
  const lineTo = (z: number, r: number) => {
    const p = tr.screen(z, mirror * r)
    ctx.lineTo(p.x, p.y)
  }
  const origin = tr.screen(0, 0)
  ctx.moveTo(origin.x, origin.y)
  lineTo(0, outerR)
  lineTo(g.zPointA, outerR)
  if (g.rightFillet && g.rightFillet.radius > 0) {
    traceFilletArc(ctx, tr, g.rightFillet, mirror, 'wall')
  } else {
    lineTo(g.zPointC, innerR)
  }
  if (g.leftFillet && g.leftFillet.radius > 0) {
    traceFilletArc(ctx, tr, g.leftFillet, mirror, 'bottom')
  } else {
    lineTo(g.zPointD, innerR)
  }
  lineTo(g.zPointB, outerR)
  lineTo(zLeft, outerR)
}

function drawLayer1(ctx: CanvasRenderingContext2D, tr: PlotTransform, g: GeometryPreview) {
  const outerR = g.dMajor / 2
  const innerR = g.dMinor / 2
  const zLeft = g.zPointB - 8
  const toScreen = (z: number, r: number) => tr.screen(z, r)

  // 下半剖面：填充刀槽区域并描边
  ctx.save()
  ctx.beginPath()
  traceGrooveProfile(ctx, tr, g, -1)
  const leftBottom = tr.screen(zLeft, 0)
  ctx.lineTo(leftBottom.x, leftBottom.y)
  ctx.closePath()
  ctx.fillStyle = 'rgba(71, 85, 105, 0.1)'
  ctx.fill()

  ctx.save()
  ctx.clip()
  const origin = tr.screen(0, 0)
  const farLeft = tr.screen(zLeft, -outerR)
  const minX = Math.min(origin.x, farLeft.x) - 6
  const maxX = Math.max(origin.x, farLeft.x) + 6
  const minY = Math.min(origin.y, farLeft.y) - 6
  const maxY = Math.max(origin.y, farLeft.y) + 6
  const spacing = 10
  const clipMinX = Math.max(0, minX)
  const clipMaxX = Math.min(view.width, maxX)
  const clipMinY = Math.max(0, minY)
  const clipMaxY = Math.min(view.height, maxY)
  if (clipMinX <= clipMaxX && clipMinY <= clipMaxY) {
    const baseSum = minX + minY
    const firstIndex = Math.ceil((clipMinX + clipMinY - baseSum) / spacing)
    const lastIndex = Math.floor((clipMaxX + clipMaxY - baseSum) / spacing)
    ctx.strokeStyle = 'rgba(100, 116, 139, 0.22)'
    ctx.lineWidth = 1
    ctx.beginPath()
    for (let k = firstIndex; k <= lastIndex; k++) {
      const lineSum = baseSum + k * spacing
      const startX = Math.max(clipMinX, lineSum - clipMaxY)
      const endX = Math.min(clipMaxX, lineSum - clipMinY)
      if (startX <= endX) {
        ctx.moveTo(startX, lineSum - startX)
        ctx.lineTo(endX, lineSum - endX)
      }
    }
    ctx.stroke()
  }
  ctx.restore()

  ctx.beginPath()
  traceGrooveProfile(ctx, tr, g, -1)
  ctx.strokeStyle = '#475569'
  ctx.lineWidth = 1.3
  ctx.lineJoin = 'round'
  ctx.stroke()
  ctx.restore()

  // 原始毛坯外圆轮廓（+R 侧虚线）
  ctx.save()
  ctx.strokeStyle = '#64748B'
  ctx.lineWidth = 1.2
  ctx.setLineDash([5, 4])
  ctx.beginPath()
  ctx.moveTo(tr.xOfZ(zLeft), tr.yOfR(outerR))
  ctx.lineTo(tr.xOfZ(0), tr.yOfR(outerR))
  ctx.stroke()
  ctx.restore()

  // 上半成品目标轮廓
  ctx.save()
  ctx.beginPath()
  traceGrooveProfile(ctx, tr, g, 1)
  ctx.strokeStyle = '#E2E8F0'
  ctx.lineWidth = 2
  ctx.lineJoin = 'round'
  ctx.lineCap = 'round'
  ctx.stroke()
  ctx.restore()

  const pO = toScreen(0, 0)
  const pF = toScreen(0, outerR)
  const pA = toScreen(g.zPointA, outerR)
  const pB = toScreen(g.zPointB, outerR)
  const pC = toScreen(g.zPointC, innerR)
  const pD = toScreen(g.zPointD, innerR)

  drawVertex(ctx, pO)
  drawVertex(ctx, pF)
  drawVertex(ctx, pA)
  drawVertex(ctx, pB)
  if (g.rightFillet && g.rightFillet.radius > 0) {
    drawTheoreticalVertex(ctx, pC)
  } else {
    drawVertex(ctx, pC)
  }
  if (g.leftFillet && g.leftFillet.radius > 0) {
    drawTheoreticalVertex(ctx, pD)
  } else {
    drawVertex(ctx, pD)
  }

  drawLabel(ctx, 'F', pF.x + 6, pF.y - 7, 'start')
  drawLabel(ctx, 'O', pO.x + 6, pO.y + 11, 'start')
  drawLabel(ctx, 'a', pA.x - 2, pA.y - 9, 'end')
  drawLabel(ctx, 'b', pB.x, pB.y - 9, 'center')
  drawLabel(ctx, 'c', pC.x + 7, pC.y - 7, 'start')
  drawLabel(ctx, 'd', pD.x - 7, pD.y - 7, 'end')
}

function drawLayer2(ctx: CanvasRenderingContext2D, tr: PlotTransform, g: GeometryPreview) {
  // 右侧余量边界自上而下，左侧自下而上，沿槽底余量线首尾相接；倒圆角且余量圆弧有效时自动折入等距圆弧
  const right = allowanceSideProfile(g, 'right')
  const left = allowanceSideProfile(g, 'left')
  const points: Point[] = [
    ...right.map((p) => tr.screen(p.z, p.r)),
    ...[...left].reverse().map((p) => tr.screen(p.z, p.r)),
  ]
  ctx.save()
  ctx.strokeStyle = '#F59E0B'
  ctx.lineWidth = 1.5
  ctx.setLineDash([5, 4])
  ctx.lineJoin = 'round'
  ctx.beginPath()
  ctx.moveTo(points[0].x, points[0].y)
  for (let i = 1; i < points.length; i++) {
    ctx.lineTo(points[i].x, points[i].y)
  }
  ctx.stroke()
  ctx.restore()
}

function drawLayer3(ctx: CanvasRenderingContext2D, tr: PlotTransform) {
  const list = steps.value
  const completedCount = Math.min(Math.max(props.activeStepIndex, 0), list.length)
  if (completedCount <= 0) {
    return
  }

  const g = geometry.value
  if (g) {
    const widthMm = g.toolWidth > 0 ? g.toolWidth : toolWidth.value
    const outerR = g.dMajor / 2
    const bands = new Path2D()
    for (let i = 0; i < completedCount; i++) {
      const step = list[i]
      if (!step || isOriginApproachStep(step) || step.moveType !== 'G01') {
        continue
      }
      const rFrom = step.fromX / 2
      const rTo = step.toX / 2
      const lowR = Math.min(rFrom, rTo)
      const highR = Math.min(Math.max(rFrom, rTo), outerR)
      if (highR <= lowR) {
        continue
      }
      const zStart = Math.min(step.fromZ, step.toZ)
      const x0 = tr.xOfZ(zStart)
      const x1 = tr.xOfZ(zStart + widthMm)
      const yTop = tr.yOfR(highR)
      const yBottom = tr.yOfR(lowR)
      bands.rect(Math.min(x0, x1), yTop, Math.abs(x1 - x0), yBottom - yTop)
    }
    ctx.save()
    ctx.fillStyle = 'rgba(34, 211, 238, 0.08)'
    ctx.fill(bands)
    ctx.restore()
  }

  const pathG00 = new Path2D()
  const pathG01 = new Path2D()
  const clipped: ToolStep[] = []
  const edge = edgeClipRect()

  for (let i = 0; i < completedCount; i++) {
    const step = list[i]
    if (!step || isOriginApproachStep(step)) {
      continue
    }
    const p0 = tr.screen(step.fromZ, step.fromX / 2)
    const p1 = tr.screen(step.toZ, step.toX / 2)
    if (pointInRect(p0, edge) && pointInRect(p1, edge)) {
      const targetPath = step.moveType === 'G01' ? pathG01 : pathG00
      targetPath.moveTo(p0.x, p0.y)
      targetPath.lineTo(p1.x, p1.y)
    } else {
      clipped.push(step)
    }
  }

  ctx.save()
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'
  ctx.strokeStyle = '#64748B'
  ctx.lineWidth = 1.2
  ctx.setLineDash([4, 4])
  ctx.stroke(pathG00)
  ctx.setLineDash([])
  ctx.strokeStyle = '#22D3EE'
  ctx.lineWidth = 2
  ctx.stroke(pathG01)
  ctx.restore()

  for (const step of clipped) {
    const p0 = tr.screen(step.fromZ, step.fromX / 2)
    const p1 = tr.screen(step.toZ, step.toX / 2)
    const isCut = step.moveType === 'G01'
    drawSegmentWithArrows(ctx, p0, p1, {
      color: isCut ? '#22D3EE' : '#64748B',
      lineWidth: isCut ? 2 : 1.2,
      dash: isCut ? [] : [4, 4],
    })
  }
}

function drawLayer4(ctx: CanvasRenderingContext2D, tr: PlotTransform) {
  const step = activeStep.value
  if (!step || isOriginApproachStep(step)) {
    return
  }
  const p0 = tr.screen(step.fromZ, step.fromX / 2)
  const p1 = tr.screen(props.currentZ, props.currentX / 2)
  drawSegmentWithArrows(ctx, p0, p1, {
    color: '#FB7185',
    lineWidth: 2.5,
    dash: [],
  })

  if (pointInRect(p1, edgeClipRect())) {
    ctx.save()
    ctx.beginPath()
    ctx.arc(p1.x, p1.y, 9, 0, Math.PI * 2)
    ctx.fillStyle = 'rgba(251, 113, 133, 0.18)'
    ctx.fill()
    ctx.beginPath()
    ctx.arc(p1.x, p1.y, 4.5, 0, Math.PI * 2)
    ctx.fillStyle = '#FB7185'
    ctx.fill()
    ctx.strokeStyle = '#FFE4E6'
    ctx.lineWidth = 1.4
    ctx.stroke()
    ctx.restore()
  }
}

function drawLayer5(ctx: CanvasRenderingContext2D, tr: PlotTransform, g: GeometryPreview) {
  const step = activeStep.value
  if (!step) {
    return
  }
  const widthMm = g.toolWidth > 0 ? g.toolWidth : toolWidth.value
  const curR = props.currentX / 2
  const xLeft = tr.xOfZ(props.currentZ)
  const xRight = tr.xOfZ(props.currentZ + widthMm)
  const yBottom = tr.yOfR(curR)
  const yTop = tr.yOfR(curR + TOOL_BODY_HEIGHT_MM)
  const rectW = xRight - xLeft
  const rectH = yBottom - yTop

  ctx.save()
  roundedRectPath(ctx, xLeft, yTop, rectW, rectH, 2)
  ctx.fillStyle = 'rgba(56, 189, 248, 0.28)'
  ctx.fill()
  ctx.strokeStyle = '#38BDF8'
  ctx.lineWidth = 1.2
  ctx.stroke()
  ctx.restore()

  if (rectW >= 18 && rectH >= 18) {
    ctx.save()
    ctx.font = '600 10px "Lato", "Microsoft YaHei UI", "Segoe UI", sans-serif'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillStyle = 'rgba(224, 242, 254, 0.9)'
    ctx.fillText('W', xLeft + rectW / 2, yTop + rectH / 2)
    ctx.restore()
  }

  ctx.save()
  ctx.shadowColor = 'rgba(52, 211, 153, 0.85)'
  ctx.shadowBlur = 8
  ctx.strokeStyle = '#34D399'
  ctx.lineWidth = 2.5
  ctx.lineCap = 'round'
  ctx.beginPath()
  ctx.moveTo(xLeft, yBottom)
  ctx.lineTo(xLeft, yTop)
  ctx.stroke()
  ctx.restore()

  const tip = { x: xLeft, y: yBottom }
  if (pointInRect(tip, edgeClipRect())) {
    ctx.save()
    ctx.strokeStyle = '#34D399'
    ctx.lineWidth = 1.5
    ctx.beginPath()
    ctx.moveTo(tip.x - 7, tip.y)
    ctx.lineTo(tip.x + 7, tip.y)
    ctx.moveTo(tip.x, tip.y - 7)
    ctx.lineTo(tip.x, tip.y + 7)
    ctx.stroke()
    ctx.beginPath()
    ctx.arc(tip.x, tip.y, 2.2, 0, Math.PI * 2)
    ctx.fillStyle = '#ECFDF5'
    ctx.fill()
    ctx.restore()
  }
}

function draw() {
  const stage = stageRef.value
  const canvas = canvasRef.value
  if (!stage || !canvas) {
    return
  }
  const rect = stage.getBoundingClientRect()
  const cssWidth = Math.max(1, Math.round(rect.width))
  const cssHeight = Math.max(1, Math.round(rect.height))
  const dpr = window.devicePixelRatio || 1
  const pixelWidth = Math.max(1, Math.floor(cssWidth * dpr))
  const pixelHeight = Math.max(1, Math.floor(cssHeight * dpr))
  if (canvas.width !== pixelWidth || canvas.height !== pixelHeight) {
    canvas.width = pixelWidth
    canvas.height = pixelHeight
  }
  view.width = cssWidth
  view.height = cssHeight
  view.dpr = dpr

  if (lastCameraResult !== props.result || lastCameraMode !== props.viewportMode) {
    lastCameraResult = props.result
    lastCameraMode = props.viewportMode
    camera.zoom = 1
    camera.panX = 0
    camera.panY = 0
  }

  const ctx = canvas.getContext('2d')
  if (!ctx) {
    return
  }
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  ctx.clearRect(0, 0, cssWidth, cssHeight)

  const tr = createTransform(cssWidth, cssHeight)
  drawLayer0(ctx, tr)

  const g = geometry.value
  if (resultValid.value && g) {
    drawLayer1(ctx, tr, g)
    drawLayer2(ctx, tr, g)
    drawLayer3(ctx, tr)
    drawLayer4(ctx, tr)
    drawLayer5(ctx, tr, g)
  }
}

function requestDraw() {
  if (drawRaf) {
    return
  }
  drawRaf = requestAnimationFrame(() => {
    drawRaf = 0
    draw()
  })
}

function resetView() {
  camera.zoom = 1
  camera.panX = 0
  camera.panY = 0
  draw()
}

function handleWheel(event: WheelEvent) {
  event.preventDefault()
  const stage = stageRef.value
  if (!stage) {
    return
  }
  const rect = stage.getBoundingClientRect()
  const width = Math.max(1, Math.round(rect.width))
  const height = Math.max(1, Math.round(rect.height))
  const tr = createTransform(width, height)
  const mouseX = event.clientX - rect.left
  const mouseY = event.clientY - rect.top
  const delta = event.deltaMode === 1 ? event.deltaY * 16 : event.deltaY
  const factor = Math.exp(-delta * 0.0015)
  const nextZoom = clamp(camera.zoom * factor, MIN_ZOOM, MAX_ZOOM)
  if (nextZoom === camera.zoom) {
    return
  }
  const worldZ = tr.zCenter + (mouseX - tr.cx - camera.panX) / tr.scale
  const worldR = tr.rCenter - (mouseY - tr.cy - camera.panY) / tr.scale
  const nextScale = tr.baseScale * nextZoom
  camera.zoom = nextZoom
  camera.panX = mouseX - tr.cx - (worldZ - tr.zCenter) * nextScale
  camera.panY = mouseY - tr.cy + (worldR - tr.rCenter) * nextScale
  draw()
}

function handlePointerDown(event: PointerEvent) {
  if (event.button !== 0) {
    return
  }
  const canvas = canvasRef.value
  if (!canvas) {
    return
  }
  dragPointerId = event.pointerId
  dragStartX = event.clientX
  dragStartY = event.clientY
  dragPanX = camera.panX
  dragPanY = camera.panY
  isDragging.value = true
  canvas.setPointerCapture(event.pointerId)
  event.preventDefault()
}

function handlePointerMove(event: PointerEvent) {
  if (dragPointerId === null || event.pointerId !== dragPointerId) {
    return
  }
  camera.panX = dragPanX + (event.clientX - dragStartX)
  camera.panY = dragPanY + (event.clientY - dragStartY)
  draw()
}

function handlePointerUp(event: PointerEvent) {
  if (dragPointerId === null || event.pointerId !== dragPointerId) {
    return
  }
  const canvas = canvasRef.value
  if (canvas?.hasPointerCapture(event.pointerId)) {
    canvas.releasePointerCapture(event.pointerId)
  }
  dragPointerId = null
  isDragging.value = false
}

const paramsSnapshot = computed(() => {
  const p = props.params
  return `${p.d1}|${p.d2}|${p.l2}|${p.zStart}|${p.w}`
})

watch(
  [
    () => props.result,
    () => props.activeStepIndex,
    () => props.segmentProgress,
    () => props.currentZ,
    () => props.currentX,
    () => props.viewportMode,
    () => props.invalid,
    paramsSnapshot,
  ],
  () => {
    draw()
  },
  { flush: 'post' },
)

onMounted(() => {
  observedStage = stageRef.value
  if (observedStage) {
    observedStage.addEventListener('wheel', handleWheel, { passive: false })
    if (typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver(() => {
        requestDraw()
      })
      resizeObserver.observe(observedStage)
    }
  }
  window.addEventListener('resize', requestDraw)
  draw()
})

onBeforeUnmount(() => {
  if (drawRaf) {
    cancelAnimationFrame(drawRaf)
    drawRaf = 0
  }
  resizeObserver?.disconnect()
  resizeObserver = null
  observedStage?.removeEventListener('wheel', handleWheel)
  observedStage = null
  window.removeEventListener('resize', requestDraw)
})

defineExpose({
  resetView,
})
</script>

<template>
  <section ref="stageRef" class="toolpath-stage" aria-label="二维刀路剖面仿真画布">
    <canvas
      ref="canvasRef"
      class="stage-canvas"
      :class="{ 'is-dragging': isDragging }"
      @pointerdown="handlePointerDown"
      @pointermove="handlePointerMove"
      @pointerup="handlePointerUp"
      @pointercancel="handlePointerUp"
      @dblclick="resetView"
    />

    <div class="canvas-hud" aria-label="仿真实时数据">
      <div class="hud-row hud-main">
        <span class="hud-layer tabular-nums">Layer {{ hudLayerText }}</span>
        <span v-if="phaseLabel" class="hud-phase">{{ phaseLabel }}</span>
        <code class="hud-instruction tabular-nums">{{ hudInstruction }}</code>
      </div>
      <div class="hud-row hud-stats tabular-nums">
        <span><em>左刃口 Z:</em> {{ hudZText }}</span>
        <span class="hud-sep">·</span>
        <span><em>刀体区间:</em> {{ hudToolRange }}</span>
        <span class="hud-sep">·</span>
        <span><em>当前直径 X:</em> {{ hudXText }}</span>
      </div>
    </div>

    <div class="canvas-legend" aria-label="图例">
      <span class="legend-item"><i class="legend-swatch g00" />G00 空移</span>
      <span class="legend-item"><i class="legend-swatch g01" />G01 切削</span>
      <span class="legend-item"><i class="legend-swatch allowance" />余量边界</span>
      <span class="legend-item"><i class="legend-swatch edge" />左刃口基准</span>
    </div>

    <div v-if="!resultValid" class="canvas-empty">
      <strong>{{ invalid ? '参数校验未通过' : '等待计算' }}</strong>
      <span>{{
        invalid
          ? '旧刀路与仿真轨迹已清空，请修正参数后重新计算。'
          : '填写参数并点击「计算并生成 G 代码」后，可在此播放刀路动画。'
      }}</span>
    </div>
  </section>
</template>

<style scoped>
.toolpath-stage {
  position: relative;
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
  background: #0b1120;
}

.stage-canvas {
  position: absolute;
  inset: 0;
  display: block;
  width: 100%;
  height: 100%;
  cursor: grab;
  touch-action: none;
}

.stage-canvas.is-dragging {
  cursor: grabbing;
}

.canvas-hud {
  position: absolute;
  top: 10px;
  left: 12px;
  z-index: 2;
  display: flex;
  flex-direction: column;
  gap: 3px;
  max-width: calc(100% - 220px);
  padding: 6px 9px;
  color: #cbd5e1;
  background: rgba(15, 23, 42, 0.82);
  border: 1px solid rgba(148, 163, 184, 0.22);
  border-radius: 8px;
  backdrop-filter: blur(8px);
  pointer-events: none;
  font-size: 10.5px;
  line-height: 1.45;
}

.hud-row {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  white-space: nowrap;
}

.hud-layer {
  flex: 0 0 auto;
  color: #67e8f9;
  font-family: var(--font-mono);
  font-weight: 600;
}

.hud-phase {
  flex: 0 0 auto;
  padding: 0 5px;
  color: #fde68a;
  background: rgba(245, 158, 11, 0.16);
  border: 1px solid rgba(245, 158, 11, 0.3);
  border-radius: 4px;
  font-size: 10px;
}

.hud-instruction {
  min-width: 0;
  overflow: hidden;
  color: #f8fafc;
  font-family: var(--font-mono);
  font-size: 10.5px;
  font-weight: 600;
  text-overflow: ellipsis;
}

.hud-stats {
  color: #cbd5e1;
  font-family: var(--font-mono);
  font-size: 10px;
}

.hud-stats em {
  color: #94a3b8;
  font-style: normal;
}

.hud-sep {
  color: #475569;
}

.canvas-legend {
  position: absolute;
  top: 10px;
  right: 12px;
  z-index: 2;
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 3px 9px;
  max-width: 185px;
  padding: 6px 9px;
  color: #cbd5e1;
  background: rgba(15, 23, 42, 0.82);
  border: 1px solid rgba(148, 163, 184, 0.22);
  border-radius: 8px;
  backdrop-filter: blur(8px);
  pointer-events: none;
  font-size: 10px;
  line-height: 1.5;
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  white-space: nowrap;
}

.legend-swatch {
  display: inline-block;
  width: 13px;
  height: 0;
  border-top: 1.5px solid currentColor;
}

.legend-swatch.g00 {
  color: #64748b;
  border-top-style: dashed;
}

.legend-swatch.g01 {
  color: #22d3ee;
}

.legend-swatch.allowance {
  color: #f59e0b;
  border-top-style: dashed;
}

.legend-swatch.edge {
  color: #34d399;
  border-top-width: 2px;
}

.canvas-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  z-index: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
  width: min(360px, calc(100% - 60px));
  padding: 14px 18px;
  color: #94a3b8;
  background: rgba(15, 23, 42, 0.78);
  border: 1px dashed rgba(148, 163, 184, 0.28);
  border-radius: 10px;
  transform: translate(-50%, -50%);
  pointer-events: none;
  font-size: 12px;
  line-height: 1.6;
  text-align: center;
}

.canvas-empty strong {
  color: #e2e8f0;
  font-size: 13px;
  font-weight: 600;
}
</style>
