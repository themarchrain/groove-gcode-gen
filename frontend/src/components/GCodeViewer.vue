<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { NButton, NIcon, NTag, useMessage } from 'naive-ui'
import { CopyOutline, DocumentTextOutline, DownloadOutline } from '@vicons/ionicons5'
import { ExportGCode } from '../../wailsjs/go/main/App'
import type { CalculateResult } from '../types/cam'
import { normalizeGCodeForClipboard } from '../utils/gcodeText'

interface CodeToken {
  text: string
  className: string
}

const props = withDefaults(
  defineProps<{
    result: CalculateResult | null
    invalid?: boolean
    selectedLine?: number | null
    defaultName?: string
  }>(),
  {
    invalid: false,
    selectedLine: null,
    defaultName: 'groove_gcode.nc',
  },
)

const emit = defineEmits<{
  (e: 'seek-line', lineNumber: number): void
}>()

const message = useMessage()
const scrollerRef = ref<HTMLElement | null>(null)
const listRef = ref<HTMLElement | null>(null)
const exporting = ref(false)
let highlightedEl: HTMLElement | null = null
let lastResultRef: CalculateResult | null = null

const lines = computed<string[]>(() => {
  if (!props.result?.valid) {
    return []
  }
  return props.result.gcodeLines ?? []
})

const canOperate = computed(() => props.result?.valid === true && lines.value.length > 0)

const truncatedLayer = computed<number | null>(() => {
  if (!props.result?.truncated) {
    return null
  }
  const warning = props.result.issues?.find(
    (issue) => issue.code === 'WARN_DEEP_LAYER_TRUNCATED',
  )
  const match = warning?.message.match(/第\s*(\d+)\s*层/)
  if (match) {
    return Number(match[1])
  }
  return (props.result.layerCount ?? 0) + 1
})

const tokenPattern = /(G0[01])|(F-?\d+(?:\.\d+)?)|([XYZ]-?\d+(?:\.\d+)?)|(\s+)|(.)/g

function tokenize(line: string): CodeToken[] {
  const tokens: CodeToken[] = []
  tokenPattern.lastIndex = 0
  let match: RegExpExecArray | null
  while ((match = tokenPattern.exec(line)) !== null) {
    if (match[1]) {
      tokens.push({
        text: match[1],
        className: match[1] === 'G01' ? 'tok-g01' : 'tok-g00',
      })
    } else if (match[2]) {
      tokens.push({ text: match[2], className: 'tok-feed' })
    } else if (match[3]) {
      tokens.push({ text: match[3], className: 'tok-coord' })
    } else {
      tokens.push({ text: match[0], className: '' })
    }
  }
  return tokens
}

const tokenizedLines = computed<CodeToken[][]>(() => lines.value.map((line) => tokenize(line)))

function handleLineClick(event: MouseEvent) {
  const target = event.target as HTMLElement | null
  const row = target?.closest<HTMLElement>('.code-row')
  if (!row || !listRef.value || !listRef.value.contains(row)) {
    return
  }
  const lineNumber = Number(row.dataset.line)
  if (Number.isInteger(lineNumber) && lineNumber > 0) {
    emit('seek-line', lineNumber)
  }
}

function applySelection() {
  if (highlightedEl) {
    highlightedEl.classList.remove('is-selected')
    highlightedEl = null
  }
  const line = props.selectedLine
  const container = listRef.value
  const scroller = scrollerRef.value
  if (!container || !scroller || !line || line < 1) {
    return
  }
  const row = container.children[line - 1] as HTMLElement | undefined
  if (!row) {
    return
  }
  row.classList.add('is-selected')
  highlightedEl = row

  const scrollerRect = scroller.getBoundingClientRect()
  const rowRect = row.getBoundingClientRect()
  const margin = 4
  if (rowRect.top < scrollerRect.top + margin) {
    scroller.scrollTop -= scrollerRect.top + margin - rowRect.top
  } else if (rowRect.bottom > scrollerRect.bottom - margin) {
    scroller.scrollTop += rowRect.bottom - (scrollerRect.bottom - margin)
  }
}

function syncViewerAfterRender() {
  const scroller = scrollerRef.value
  if (scroller && props.result !== lastResultRef) {
    lastResultRef = props.result
    scroller.scrollTop = 0
  }
  applySelection()
}

watch(
  [() => props.selectedLine, tokenizedLines, () => props.result],
  () => {
    nextTick(syncViewerAfterRender)
  },
  { immediate: true, flush: 'post' },
)

onMounted(() => {
  nextTick(syncViewerAfterRender)
})

async function copyToClipboard(text: string): Promise<void> {
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text)
      return
    } catch {
      // Fall back to the legacy selection-based copy path below.
    }
  }
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.setAttribute('readonly', '')
  textarea.style.position = 'fixed'
  textarea.style.top = '-9999px'
  textarea.style.opacity = '0'
  document.body.appendChild(textarea)
  textarea.select()
  const copied = document.execCommand('copy')
  document.body.removeChild(textarea)
  if (!copied) {
    throw new Error('clipboard unavailable')
  }
}

async function handleCopy() {
  if (!canOperate.value || !props.result) {
    return
  }
  try {
    await copyToClipboard(normalizeGCodeForClipboard(props.result.gcodeText))
    message.success(`已复制 ${lines.value.length} 行 G 代码到剪贴板`)
  } catch {
    message.error('复制失败，请手动选择代码复制')
  }
}

function errorText(error: unknown): string {
  if (error instanceof Error) {
    return error.message
  }
  if (typeof error === 'string') {
    return error
  }
  return '未知错误'
}

async function handleExport() {
  if (!canOperate.value || !props.result || exporting.value) {
    return
  }
  exporting.value = true
  try {
    const savedPath = await ExportGCode(
      props.result.gcodeText,
      props.defaultName || 'groove_gcode.nc',
    )
    if (savedPath) {
      message.success(`G 代码已导出：${savedPath}`)
    }
  } catch (error) {
    message.error(`导出失败：${errorText(error)}`)
  } finally {
    exporting.value = false
  }
}
</script>

<template>
  <section class="gcode-viewer" aria-label="G 代码预览区">
    <header class="gcode-header">
      <div class="gcode-title-group">
        <div class="gcode-title">
          <NIcon size="16"><DocumentTextOutline /></NIcon>
          <span>G 代码</span>
        </div>
        <div v-if="canOperate && result" class="gcode-summary tabular-nums">
          <span>共 {{ result.layerCount }} 层</span>
          <i>·</i>
          <span>{{ result.totalCuts }} 刀</span>
          <i>·</i>
          <span>{{ lines.length }} 行指令</span>
          <NTag
            v-if="result.truncated"
            class="truncate-tag"
            type="warning"
            size="small"
            :bordered="false"
            round
          >
            已于第 {{ truncatedLayer }} 层截断
          </NTag>
        </div>
        <div v-else class="gcode-summary-empty">
          {{ invalid ? '参数错误 · 旧 G 代码已清空' : '等待生成结果' }}
        </div>
      </div>

      <div class="gcode-actions">
        <NButton size="small" secondary :disabled="!canOperate" @click="handleCopy">
          <template #icon>
            <NIcon><CopyOutline /></NIcon>
          </template>
          复制代码
        </NButton>
        <NButton
          size="small"
          type="primary"
          :disabled="!canOperate"
          :loading="exporting"
          @click="handleExport"
        >
          <template #icon>
            <NIcon><DownloadOutline /></NIcon>
          </template>
          导出 G 代码
        </NButton>
      </div>
    </header>

    <div ref="scrollerRef" class="gcode-body" @click="handleLineClick">
      <div v-if="canOperate" ref="listRef" class="code-list">
        <div
          v-for="(tokens, index) in tokenizedLines"
          :key="index"
          class="code-row"
          :data-line="index + 1"
        >
          <span class="line-number">{{ index + 1 }}</span>
          <code class="line-code"><template v-for="(token, tokenIndex) in tokens" :key="tokenIndex"><span :class="token.className">{{ token.text }}</span></template></code>
        </div>
      </div>
      <div v-else class="gcode-empty">
        <NIcon size="30" :depth="3"><DocumentTextOutline /></NIcon>
        <p v-if="invalid">
          当前参数存在错误，旧 G 代码与统计数据已清空，请修正后重新计算。
        </p>
        <p v-else>
          填写参数并点击「计算并生成 G 代码」后，这里将显示纯 G00 / G01 指令。
        </p>
      </div>
    </div>
  </section>
</template>

<style scoped>
.gcode-viewer {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow: hidden;
  background: var(--bg-panel);
}

.gcode-header {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 7px 12px;
  background: #ffffff;
  border-bottom: 1px solid var(--border-subtle);
}

.gcode-title-group {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.gcode-title {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 5px;
  color: #0f172a;
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
}

.gcode-title :deep(.n-icon) {
  color: var(--color-primary);
}

.gcode-summary {
  display: flex;
  align-items: center;
  gap: 5px;
  overflow: hidden;
  color: #475569;
  font-size: 12px;
  white-space: nowrap;
}

.gcode-summary i {
  color: #cbd5e1;
  font-style: normal;
}

.truncate-tag {
  margin-left: 4px;
  font-family: var(--font-sans);
  font-size: 11px;
}

.gcode-summary-empty {
  overflow: hidden;
  color: #94a3b8;
  font-size: 12px;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.gcode-actions {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 8px;
}

.gcode-body {
  flex: 1 1 auto;
  min-height: 0;
  overflow: auto;
  background: #ffffff;
  font-family: var(--font-mono);
  font-size: 12px;
  line-height: 20px;
}

.code-list {
  width: max-content;
  min-width: 100%;
}

.code-row {
  display: flex;
  align-items: stretch;
  min-width: max-content;
  cursor: pointer;
  border-left: 3px solid transparent;
}

.code-row:hover {
  background: #f8fafc;
}

.code-row.is-selected {
  background: #dbeafe;
  border-left-color: var(--color-primary);
}

.line-number {
  flex: 0 0 52px;
  padding: 0 10px 0 6px;
  color: #94a3b8;
  background: #f8fafc;
  border-right: 1px solid #eef2f7;
  font-variant-numeric: tabular-nums;
  text-align: right;
  user-select: none;
}

.code-row.is-selected .line-number {
  color: #1d4ed8;
  background: #bfdbfe;
}

.line-code {
  display: block;
  padding: 0 12px;
  color: #334155;
  font-family: var(--font-mono);
  white-space: pre;
}

.tok-g00 {
  color: #64748b;
  font-weight: 600;
}

.tok-g01 {
  color: #0e7490;
  font-weight: 700;
}

.tok-feed {
  color: #b45309;
  font-weight: 600;
}

.tok-coord {
  color: #334155;
}

.gcode-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  height: 100%;
  min-height: 110px;
  padding: 12px 24px;
  color: #94a3b8;
  font-family: var(--font-sans);
  text-align: center;
}

.gcode-empty p {
  max-width: 480px;
  margin: 0;
  font-size: 12px;
  line-height: 1.6;
}
</style>
