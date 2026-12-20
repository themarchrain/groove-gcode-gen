<script setup lang="ts">
import { computed } from 'vue'
import { NIcon } from 'naive-ui'
import { CubeOutline } from '@vicons/ionicons5'
import type { GrooveParams } from '../types/cam'

const props = defineProps<{
  params: GrooveParams
  activeField: string | null
}>()

const FALLBACK = {
  dMajor: 50.5,
  dMinor: 27,
  l1: 3.2,
  n1: 6,
  n2: 68,
  l2: 70.8,
  w: 4,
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

const geom = computed(() => {
  const D = Math.max(readNumber(props.params.dMajor, FALLBACK.dMajor), 1)
  const dRaw = readNumber(props.params.dMinor, FALLBACK.dMinor)
  const d = clamp(dRaw, Math.min(0.5, D * 0.1), D * 0.94)
  const l1 = clamp(readNumber(props.params.l1, FALLBACK.l1), 0, 300)
  const n1 = clamp(readNumber(props.params.n1, FALLBACK.n1), l1 + 0.4, 340)
  const n2 = clamp(readNumber(props.params.n2, FALLBACK.n2), n1 + 0.4, 360)
  const l2 = clamp(readNumber(props.params.l2, FALLBACK.l2), n2 + 0.4, 380)
  const w = Math.max(readNumber(props.params.w, FALLBACK.w), 0.5)

  const xF = 300
  const outerTop = 38
  const outerBottom = 108
  const centerY = 73
  const outerR = 35
  const innerR = outerR * clamp(d / D, 0.24, 0.88)
  const innerTop = centerY - innerR
  const innerBottom = centerY + innerR
  const scale = clamp(175 / Math.max(l2, 1), 0.35, 2.4)

  const xA = xF - l1 * scale
  const xB = xF - l2 * scale
  const xC = xF - n1 * scale
  const xD = xF - n2 * scale
  const outerLeftX = 76
  const toolW = clamp(w * scale, 12, 30)
  const toolLeft = Math.min(xF + 8, 342 - toolW)

  const profilePath = [
    `M ${outerLeftX} ${outerTop}`,
    `L ${xB} ${outerTop}`,
    `L ${xD} ${innerTop}`,
    `L ${xC} ${innerTop}`,
    `L ${xA} ${outerTop}`,
    `L ${xF} ${outerTop}`,
    `L ${xF} ${outerBottom}`,
    `L ${xA} ${outerBottom}`,
    `L ${xC} ${innerBottom}`,
    `L ${xD} ${innerBottom}`,
    `L ${xB} ${outerBottom}`,
    `L ${outerLeftX} ${outerBottom}`,
  ].join(' ')

  return {
    xF,
    outerTop,
    outerBottom,
    centerY,
    outerR,
    innerTop,
    innerBottom,
    outerLeftX,
    xA,
    xB,
    xC,
    xD,
    xDimD: (xC + xD) / 2,
    toolLeft,
    toolW,
    profilePath,
  }
})

const axialDims = computed(() => {
  const g = geom.value
  return [
    { field: 'n1', label: 'N1', x: g.xC, y: 11, featureY: g.innerTop, corner: 'c' },
    { field: 'l1', label: 'L1', x: g.xA, y: 23, featureY: g.outerTop, corner: 'a' },
    { field: 'n2', label: 'N2', x: g.xD, y: 121, featureY: g.innerBottom, corner: 'd' },
    { field: 'l2', label: 'L2', x: g.xB, y: 135, featureY: g.outerBottom, corner: 'b' },
  ]
})

const corners = computed(() => {
  const g = geom.value
  return [
    { field: 'l1', name: 'a', x: g.xA, y: g.outerTop, labelX: g.xA + 4, labelY: g.outerTop - 4, anchor: 'start' },
    { field: 'l2', name: 'b', x: g.xB, y: g.outerTop, labelX: g.xB - 4, labelY: g.outerTop - 4, anchor: 'end' },
    { field: 'n1', name: 'c', x: g.xC, y: g.innerTop, labelX: g.xC + 4, labelY: g.innerTop + 12, anchor: 'start' },
    { field: 'n2', name: 'd', x: g.xD, y: g.innerTop, labelX: g.xD - 4, labelY: g.innerTop + 12, anchor: 'end' },
  ]
})

function isActive(field: string): boolean {
  return props.activeField === field
}
</script>

<template>
  <div class="diagram-panel">
    <div class="diagram-bar">
      <span class="diagram-title">
        <NIcon size="16"><CubeOutline /></NIcon>
        <span>几何示意图</span>
      </span>
      <span class="diagram-hint">聚焦或悬停参数高亮</span>
    </div>
    <svg
      class="groove-diagram"
      viewBox="0 0 360 146"
      preserveAspectRatio="xMidYMid meet"
      role="img"
      aria-label="外圆倒梯形细腰槽剖面与切槽刀宽度示意图"
    >
      <!-- 中心线与坐标基准端面 -->
      <line :x1="44" :y1="geom.centerY" x2="334" :y2="geom.centerY" class="center-line" />

      <!-- 零件剖面轮廓 -->
      <path :d="geom.profilePath" class="part-profile" />
      <line :x1="geom.xF" :y1="geom.outerTop" :x2="geom.xF" :y2="geom.outerBottom" class="face-line" />

      <!-- 大径 D 标注 -->
      <g :class="['dim-group', { active: isActive('dMajor') }]">
        <line :x1="28" :y1="geom.outerTop" :x2="28" :y2="geom.outerBottom" class="dim-line" />
        <line :x1="24" :y1="geom.outerTop" :x2="32" :y2="geom.outerTop" class="dim-tick" />
        <line :x1="24" :y1="geom.outerBottom" :x2="32" :y2="geom.outerBottom" class="dim-tick" />
        <line :x1="28" :y1="geom.outerTop" :x2="geom.outerLeftX" :y2="geom.outerTop" class="ext-line" />
        <line :x1="28" :y1="geom.outerBottom" :x2="geom.outerLeftX" :y2="geom.outerBottom" class="ext-line" />
        <text x="21" :y="geom.centerY + 3" text-anchor="end" class="dim-text">D</text>
      </g>

      <!-- 槽底小径 d 标注 -->
      <g :class="['dim-group', { active: isActive('dMinor') }]">
        <line :x1="geom.xDimD" :y1="geom.innerTop" :x2="geom.xDimD" :y2="geom.innerBottom" class="dim-line" />
        <line :x1="geom.xDimD - 4" :y1="geom.innerTop" :x2="geom.xDimD + 4" :y2="geom.innerTop" class="dim-tick" />
        <line :x1="geom.xDimD - 4" :y1="geom.innerBottom" :x2="geom.xDimD + 4" :y2="geom.innerBottom" class="dim-tick" />
        <text :x="geom.xDimD + 6" :y="geom.centerY + 3" class="dim-text">d</text>
      </g>

      <!-- 端面轴向延伸参考线 -->
      <line :x1="geom.xF" y1="8" :x2="geom.xF" :y2="geom.outerTop" class="ext-line" />
      <line :x1="geom.xF" :y1="geom.outerBottom" :x2="geom.xF" y2="138" class="ext-line" />

      <!-- 轴向尺寸标注：L1 / N1 / N2 / L2 -->
      <g
        v-for="dim in axialDims"
        :key="dim.field"
        :class="['dim-group', { active: isActive(dim.field) }]"
      >
        <line :x1="dim.x" :y1="dim.featureY" :x2="dim.x" :y2="dim.y" class="ext-line" />
        <line :x1="geom.xF" :y1="dim.y" :x2="dim.x" :y2="dim.y" class="dim-line" />
        <line :x1="geom.xF" :y1="dim.y - 2.5" :x2="geom.xF" :y2="dim.y + 2.5" class="dim-tick" />
        <line :x1="dim.x" :y1="dim.y - 2.5" :x2="dim.x" :y2="dim.y + 2.5" class="dim-tick" />
        <text :x="(geom.xF + dim.x) / 2" :y="dim.y - 3" text-anchor="middle" class="dim-text">
          {{ dim.label }}
        </text>
      </g>

      <!-- a / b / c / d 四个拐点 -->
      <g
        v-for="corner in corners"
        :key="corner.name"
        :class="['corner-group', { active: isActive(corner.field) }]"
      >
        <circle :cx="corner.x" :cy="corner.y" r="2.2" class="corner-dot" />
        <text
          :x="corner.labelX"
          :y="corner.labelY"
          :text-anchor="corner.anchor"
          class="corner-text"
        >
          {{ corner.name }}
        </text>
      </g>

      <!-- 坐标系原点 O 与右端面 F -->
      <circle :cx="geom.xF" :cy="geom.centerY" r="2.8" class="origin-dot" />
      <text :x="geom.xF + 7" :y="geom.centerY - 5" class="ref-label">F</text>
      <text :x="geom.xF + 7" :y="geom.centerY + 10" class="ref-label">O</text>

      <!-- 右端上方待命切槽刀与刀宽 W -->
      <g :class="['tool-group', { active: isActive('w') }]">
        <rect
          :x="geom.toolLeft"
          y="10"
          :width="geom.toolW"
          height="22"
          rx="1.5"
          class="tool-body"
        />
        <line :x1="geom.toolLeft" y1="8" :x2="geom.toolLeft" y2="34" class="tool-edge" />
        <text
          :x="geom.toolLeft + geom.toolW / 2"
          y="24"
          text-anchor="middle"
          class="tool-label"
        >
          W
        </text>
      </g>
    </svg>
  </div>
</template>

<style scoped>
.diagram-panel {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  min-width: 0;
  min-height: 0;
  background: #f8fafc;
}

.diagram-bar {
  display: flex;
  flex: 0 0 30px;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  height: 30px;
  padding: 0 12px;
  background: #ffffff;
  border-bottom: 1px solid var(--border-subtle);
}

.diagram-title {
  display: flex;
  align-items: center;
  gap: 5px;
  color: #0f172a;
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
}

.diagram-title :deep(.n-icon) {
  color: var(--color-primary);
}

.diagram-hint {
  overflow: hidden;
  color: #94a3b8;
  font-size: 11px;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.groove-diagram {
  display: block;
  flex: 1 1 auto;
  width: 100%;
  height: 100%;
  min-height: 0;
  overflow: visible;
}

.center-line {
  fill: none;
  stroke: #94a3b8;
  stroke-width: 1;
  stroke-dasharray: 6 4;
  opacity: 0.75;
  vector-effect: non-scaling-stroke;
}

.part-profile {
  fill: rgba(148, 163, 184, 0.1);
  stroke: #334155;
  stroke-width: 1.5;
  stroke-linejoin: round;
  stroke-linecap: round;
  vector-effect: non-scaling-stroke;
}

.face-line {
  fill: none;
  stroke: #475569;
  stroke-width: 1.8;
  vector-effect: non-scaling-stroke;
}

.dim-line,
.dim-tick {
  fill: none;
  stroke: #64748b;
  stroke-width: 1;
  vector-effect: non-scaling-stroke;
}

.ext-line {
  fill: none;
  stroke: #cbd5e1;
  stroke-width: 0.8;
  stroke-dasharray: 2 2;
  vector-effect: non-scaling-stroke;
}

.dim-text {
  fill: #475569;
  font-family: var(--font-sans);
  font-size: 9px;
  font-weight: 600;
}

.dim-group.active .dim-line,
.dim-group.active .dim-tick {
  stroke: #2563eb;
  stroke-width: 1.5;
}

.dim-group.active .ext-line {
  stroke: #60a5fa;
  stroke-width: 1;
}

.dim-group.active .dim-text {
  fill: #2563eb;
  font-weight: 700;
}

.corner-dot {
  fill: #ffffff;
  stroke: #334155;
  stroke-width: 1;
  vector-effect: non-scaling-stroke;
}

.corner-text {
  fill: #334155;
  font-family: Georgia, "Times New Roman", serif;
  font-size: 9px;
  font-style: italic;
  font-weight: 700;
}

.corner-group.active .corner-dot {
  fill: #2563eb;
  stroke: #2563eb;
}

.corner-group.active .corner-text {
  fill: #2563eb;
}

.origin-dot {
  fill: #2563eb;
  stroke: #ffffff;
  stroke-width: 1;
  vector-effect: non-scaling-stroke;
}

.ref-label {
  fill: #475569;
  font-family: var(--font-sans);
  font-size: 9px;
  font-weight: 700;
}

.tool-body {
  fill: rgba(56, 189, 248, 0.2);
  stroke: #0ea5e9;
  stroke-width: 1;
  vector-effect: non-scaling-stroke;
}

.tool-edge {
  fill: none;
  stroke: #059669;
  stroke-width: 2.4;
  stroke-linecap: round;
  vector-effect: non-scaling-stroke;
}

.tool-label {
  fill: #0369a1;
  font-family: var(--font-sans);
  font-size: 9px;
  font-weight: 700;
}

.tool-group.active .tool-body {
  fill: rgba(37, 99, 235, 0.16);
  stroke: #2563eb;
  stroke-width: 1.5;
}

.tool-group.active .tool-label {
  fill: #2563eb;
}
</style>
