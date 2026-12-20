<script setup lang="ts">
import { computed } from 'vue'
import { NIcon } from 'naive-ui'
import { CubeOutline } from '@vicons/ionicons5'
import type { GrooveParams } from '../types/cam'
import { buildGrooveDiagram } from '../utils/grooveDiagram'

const props = defineProps<{
  params: GrooveParams
  activeField: string | null
}>()

const layout = computed(() => buildGrooveDiagram(props.params, props.activeField))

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
      :viewBox="layout.viewBox"
      preserveAspectRatio="xMidYMid meet"
      role="img"
      aria-label="外圆倒梯形细腰槽剖面与切槽刀宽度示意图"
    >
      <!-- 中心线与坐标基准端面 -->
      <line
        :x1="layout.centerLine.x1"
        :y1="layout.centerY"
        :x2="layout.centerLine.x2"
        :y2="layout.centerY"
        class="center-line"
      />
      <path :d="layout.profilePath" class="part-profile" />
      <line
        :x1="layout.faceX"
        :y1="layout.faceTop"
        :x2="layout.faceX"
        :y2="layout.faceBottom"
        class="face-line"
      />

      <!-- 大径 D1 标注 -->
      <g :class="['dim-group', { active: isActive('d1') }]">
        <line
          :x1="layout.dMajorDim.x"
          :y1="layout.dMajorDim.top"
          :x2="layout.dMajorDim.x"
          :y2="layout.dMajorDim.bottom"
          class="dim-line"
        />
        <line
          :x1="layout.dMajorDim.x - layout.dMajorDim.tickHalf"
          :y1="layout.dMajorDim.top"
          :x2="layout.dMajorDim.x + layout.dMajorDim.tickHalf"
          :y2="layout.dMajorDim.top"
          class="dim-tick"
        />
        <line
          :x1="layout.dMajorDim.x - layout.dMajorDim.tickHalf"
          :y1="layout.dMajorDim.bottom"
          :x2="layout.dMajorDim.x + layout.dMajorDim.tickHalf"
          :y2="layout.dMajorDim.bottom"
          class="dim-tick"
        />
        <line
          :x1="layout.dMajorDim.x"
          :y1="layout.dMajorDim.top"
          :x2="layout.outerLeftX"
          :y2="layout.dMajorDim.top"
          class="ext-line"
        />
        <line
          :x1="layout.dMajorDim.x"
          :y1="layout.dMajorDim.bottom"
          :x2="layout.outerLeftX"
          :y2="layout.dMajorDim.bottom"
          class="ext-line"
        />
      </g>

      <!-- 槽底小径 D2 标注，尺寸线在文字处断开 -->
      <g :class="['dim-group', { active: isActive('d2') }]">
        <line
          :x1="layout.dMinorDim.x"
          :y1="layout.innerTop"
          :x2="layout.dMinorDim.x"
          :y2="layout.dMinorDim.lineTop"
          class="dim-line"
        />
        <line
          :x1="layout.dMinorDim.x"
          :y1="layout.dMinorDim.lineBottom"
          :x2="layout.dMinorDim.x"
          :y2="layout.innerBottom"
          class="dim-line"
        />
        <line
          :x1="layout.dMinorDim.x - layout.dMinorDim.tickHalf"
          :y1="layout.innerTop"
          :x2="layout.dMinorDim.x + layout.dMinorDim.tickHalf"
          :y2="layout.innerTop"
          class="dim-tick"
        />
        <line
          :x1="layout.dMinorDim.x - layout.dMinorDim.tickHalf"
          :y1="layout.innerBottom"
          :x2="layout.dMinorDim.x + layout.dMinorDim.tickHalf"
          :y2="layout.innerBottom"
          class="dim-tick"
        />
      </g>

      <!-- 端面轴向延伸参考线 -->
      <line :x1="layout.faceX" :y1="layout.faceExtTop" :x2="layout.faceX" :y2="layout.faceTop" class="ext-line" />
      <line :x1="layout.faceX" :y1="layout.faceBottom" :x2="layout.faceX" :y2="layout.faceExtBottom" class="ext-line" />

      <!-- 轴向尺寸标注线：L1 / L3 / L4 / L2 -->
      <g
        v-for="dim in layout.axialDims"
        :key="dim.field"
        :class="['dim-group', { active: isActive(dim.field) }]"
      >
        <line :x1="dim.x" :y1="dim.featureY" :x2="dim.x" :y2="dim.y" class="ext-line" />
        <line :x1="layout.faceX" :y1="dim.y" :x2="dim.x" :y2="dim.y" class="dim-line" />
        <line :x1="layout.faceX" :y1="dim.y - 4" :x2="layout.faceX" :y2="dim.y + 4" class="dim-tick" />
        <line :x1="dim.x" :y1="dim.y - 4" :x2="dim.x" :y2="dim.y + 4" class="dim-tick" />
      </g>

      <!-- a / b / c / d 四个拐点 -->
      <g
        v-for="corner in layout.corners"
        :key="corner.field"
        :class="['corner-group', { active: isActive(corner.field) }]"
      >
        <circle :cx="corner.x" :cy="corner.y" r="2.2" class="corner-dot" />
      </g>

      <!-- 槽底圆角：聚焦或悬停 R1 / R2 时描亮对应圆弧 -->
      <path
        v-for="arc in layout.filletArcs"
        :key="arc.field"
        :d="arc.path"
        :class="['fillet-arc', { active: isActive(arc.field) }]"
      />

      <!-- 坐标系原点 O -->
      <circle :cx="layout.faceX" :cy="layout.centerY" r="2.8" class="origin-dot" />

      <!-- 右端上方待命切槽刀 -->
      <g :class="['tool-group', { active: isActive('w') }]">
        <rect
          :x="layout.tool.x"
          :y="layout.tool.y"
          :width="layout.tool.width"
          :height="layout.tool.height"
          rx="1.5"
          class="tool-body"
        />
        <line
          :x1="layout.tool.x"
          :y1="layout.tool.y - 3"
          :x2="layout.tool.x"
          :y2="layout.tool.y + layout.tool.height + 3"
          class="tool-edge"
        />
      </g>

      <!-- 文字标注层：最后绘制，描边遮住穿过的线；仅激活态加底衬 -->
      <g
        v-for="label in layout.labels"
        :key="label.key"
        :class="[
          'label-group',
          label.kind,
          { active: label.field && isActive(label.field), 'on-part': label.onPart },
        ]"
      >
        <rect
          v-if="label.field && isActive(label.field)"
          :x="label.x1"
          :y="label.y1"
          :width="label.x2 - label.x1"
          :height="label.y2 - label.y1"
          rx="3"
          class="label-pill"
        />
        <text :x="label.x" :y="label.y" :text-anchor="label.anchor" :font-size="label.fontSize">
          {{ label.text }}
        </text>
      </g>
    </svg>
  </div>
</template>

<style scoped>
.diagram-panel {
  --diagram-bg: #f8fafc;
  --diagram-part: #eef1f5;
  --diagram-active-bg: #dbeafe;

  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  min-width: 0;
  min-height: 0;
  background: var(--diagram-bg);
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
  fill: var(--diagram-part);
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

.dim-group.active .dim-line,
.dim-group.active .dim-tick {
  stroke: #2563eb;
  stroke-width: 1.5;
}

.dim-group.active .ext-line {
  stroke: #60a5fa;
  stroke-width: 1;
}

.label-group text {
  font-family: var(--font-sans);
  paint-order: stroke fill;
  stroke: var(--diagram-bg);
  stroke-width: 3px;
  stroke-linejoin: round;
}

.label-group.on-part text {
  stroke: var(--diagram-part);
}

.label-group.active text {
  stroke: var(--diagram-active-bg);
}

.label-pill {
  fill: var(--diagram-active-bg);
}

.dim text {
  fill: #475569;
  font-weight: 600;
}

.dim.active text {
  fill: #2563eb;
  font-weight: 700;
}

.corner text {
  font-family: Georgia, "Times New Roman", serif;
  font-style: italic;
  font-weight: 700;
  fill: #334155;
}

.corner.active text {
  fill: #2563eb;
}

.ref text {
  fill: #475569;
  font-weight: 700;
}

.corner-dot {
  fill: #ffffff;
  stroke: #334155;
  stroke-width: 1;
  vector-effect: non-scaling-stroke;
}

.corner-group.active .corner-dot {
  fill: #2563eb;
  stroke: #2563eb;
}

.fillet-arc {
  fill: none;
  stroke: transparent;
  stroke-width: 2.4;
  stroke-linecap: round;
  pointer-events: none;
  vector-effect: non-scaling-stroke;
}

.fillet-arc.active {
  stroke: #2563eb;
}

.origin-dot {
  fill: #2563eb;
  stroke: #ffffff;
  stroke-width: 1;
  vector-effect: non-scaling-stroke;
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

.tool-group.active .tool-body {
  fill: rgba(37, 99, 235, 0.16);
  stroke: #2563eb;
  stroke-width: 1.5;
}
</style>
