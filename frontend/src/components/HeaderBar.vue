<script setup lang="ts">
import {
  NButton,
  NIcon,
  NRadioButton,
  NRadioGroup,
  NTag,
  NTooltip,
  useMessage,
} from 'naive-ui'
import {
  CloseOutline,
  CopyOutline,
  FlaskOutline,
  InformationCircleOutline,
  RefreshOutline,
  RemoveOutline,
  ShieldCheckmarkOutline,
  SquareOutline,
} from '@vicons/ionicons5'
import { onBeforeUnmount, onMounted, ref } from 'vue'
import {
  Quit,
  WindowIsMaximised,
  WindowMinimise,
  WindowToggleMaximise,
} from '../../wailsjs/runtime/runtime'
import {
  createDefaultParams,
  createTestCaseParams,
  type AllowanceMode,
  type GrooveParams,
} from '../types/cam'

const props = defineProps<{
  params: GrooveParams
}>()

const emit = defineEmits<{
  (e: 'update-field', field: 'allowanceMode', value: AllowanceMode): void
  (e: 'replace-params', value: GrooveParams): void
  (e: 'open-about'): void
}>()

const message = useMessage()
const isMaximised = ref(false)

function hasRuntime(): boolean {
  return Boolean((window as unknown as { runtime?: unknown }).runtime)
}

function syncMaximisedState() {
  if (!hasRuntime()) {
    return
  }
  WindowIsMaximised()
    .then((value) => {
      isMaximised.value = value
    })
    .catch(() => {})
}

function handleMinimise() {
  if (hasRuntime()) {
    WindowMinimise()
  }
}

function handleToggleMaximise() {
  if (!hasRuntime()) {
    return
  }
  WindowToggleMaximise()
  window.setTimeout(syncMaximisedState, 80)
}

function handleClose() {
  if (hasRuntime()) {
    Quit()
  }
}

function handleModeChange(value: string | number) {
  const mode: AllowanceMode = value === 'normal' ? 'normal' : 'horizontal'
  if (mode !== props.params.allowanceMode) {
    emit('update-field', 'allowanceMode', mode)
  }
}

function loadTestCase() {
  emit('replace-params', createTestCaseParams())
  message.success('已载入 TC-01 标准算例，点击「计算并生成 G 代码」即可查看结果')
}

function resetDefaults() {
  emit('replace-params', createDefaultParams())
  message.info('已恢复默认参数')
}

function openAbout() {
  emit('open-about')
}

onMounted(() => {
  syncMaximisedState()
  window.addEventListener('resize', syncMaximisedState)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', syncMaximisedState)
})
</script>

<template>
  <header class="header-bar">
    <div class="header-actions">
      <div class="mode-switch">
        <span class="mode-label">余量口径</span>
        <NRadioGroup
          :value="params.allowanceMode"
          size="small"
          name="allowance-mode"
          @update:value="handleModeChange"
        >
          <NRadioButton value="horizontal">Z 向水平偏置</NRadioButton>
          <NRadioButton value="normal">斜壁法向偏置</NRadioButton>
        </NRadioGroup>
        <NTooltip trigger="hover" placement="bottom">
          <template #trigger>
            <span class="mode-help" tabindex="0" aria-label="余量口径说明">
              <NIcon size="15"><InformationCircleOutline /></NIcon>
            </span>
          </template>
          <div class="mode-tooltip">
            <p><strong>Z 向水平偏置：</strong>每侧沿 Z 向缩进 A / 2。</p>
            <p><strong>斜壁法向偏置：</strong>每侧沿斜壁法向缩进 (A / 2) × √(1 + (ΔZ / ΔR)²)，斜角越大缩进越多。</p>
          </div>
        </NTooltip>
      </div>

      <div class="header-divider" aria-hidden="true" />

      <NButton size="small" secondary type="primary" @click="loadTestCase">
        <template #icon>
          <NIcon><FlaskOutline /></NIcon>
        </template>
        载入测试算例
      </NButton>
      <NButton size="small" secondary @click="resetDefaults">
        <template #icon>
          <NIcon><RefreshOutline /></NIcon>
        </template>
        重置默认
      </NButton>

      <NTooltip trigger="hover" placement="bottom-end">
        <template #trigger>
          <NTag
            class="safety-badge"
            :type="params.safeRetract ? 'success' : 'warning'"
            size="small"
            round
            :bordered="false"
          >
            <template #icon>
              <NIcon><ShieldCheckmarkOutline /></NIcon>
            </template>
            {{ params.safeRetract ? '防撞保护已开启' : '防撞保护已关闭' }}
          </NTag>
        </template>
        SafeRetract 开启时，每层切深 n ≥ 2.0 mm 会按上一层直径 + 2.0 mm 自动抬高抬刀高度，避免 G00 横移撞刀。
      </NTooltip>
    </div>

    <div class="header-right">
      <NTooltip trigger="hover" placement="bottom-end">
        <template #trigger>
          <button type="button" class="about-btn" aria-label="关于与更新" @click="openAbout">
            <NIcon size="16"><InformationCircleOutline /></NIcon>
          </button>
        </template>
        关于与更新
      </NTooltip>

      <div class="win-controls">
        <button type="button" class="win-btn" aria-label="最小化" @click="handleMinimise">
          <NIcon size="16"><RemoveOutline /></NIcon>
        </button>
        <button
          type="button"
          class="win-btn"
          :aria-label="isMaximised ? '还原' : '最大化'"
          @click="handleToggleMaximise"
        >
          <NIcon size="16">
            <CopyOutline v-if="isMaximised" />
            <SquareOutline v-else />
          </NIcon>
        </button>
        <button type="button" class="win-btn is-close" aria-label="关闭" @click="handleClose">
          <NIcon size="16"><CloseOutline /></NIcon>
        </button>
      </div>
    </div>
  </header>
</template>

<style scoped>
.header-bar {
  display: flex;
  flex: 0 0 44px;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  height: 44px;
  padding: 0 0 0 12px;
  overflow: hidden;
  background: var(--bg-panel);
  border-bottom: 1px solid var(--border-subtle);
  --wails-draggable: drag;
}

.header-actions {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 8px;
  --wails-draggable: no-drag;
}

.header-right {
  display: flex;
  flex: 0 0 auto;
  align-self: stretch;
  align-items: stretch;
  margin-left: auto;
  --wails-draggable: no-drag;
}

.about-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 100%;
  padding: 0;
  color: #475569;
  background: transparent;
  border: 0;
  cursor: pointer;
  outline: none;
  transition: background-color 0.12s ease, color 0.12s ease;
}

.about-btn:hover {
  background: #e2e8f0;
}

.about-btn:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: -2px;
}

.win-controls {
  display: flex;
  flex: 0 0 auto;
  align-self: stretch;
  --wails-draggable: no-drag;
}

.win-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 46px;
  height: 100%;
  padding: 0;
  color: #475569;
  background: transparent;
  border: 0;
  cursor: pointer;
  outline: none;
  transition: background-color 0.12s ease, color 0.12s ease;
}

.win-btn:hover {
  background: #e2e8f0;
}

.win-btn:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: -2px;
}

.win-btn.is-close:hover {
  color: #ffffff;
  background: #e81123;
}

.mode-switch {
  display: flex;
  align-items: center;
  gap: 6px;
}

.mode-label {
  color: #64748b;
  font-size: 12px;
  white-space: nowrap;
}

.mode-help {
  display: inline-flex;
  align-items: center;
  color: #94a3b8;
  cursor: help;
  outline: none;
}

.mode-help:hover,
.mode-help:focus-visible {
  color: var(--color-primary);
}

.mode-tooltip {
  max-width: 300px;
  font-size: 12px;
  line-height: 1.55;
}

.mode-tooltip p {
  margin: 0;
}

.mode-tooltip p + p {
  margin-top: 4px;
}

.header-divider {
  width: 1px;
  height: 20px;
  margin: 0 2px;
  background: var(--border-subtle);
}

.safety-badge {
  cursor: help;
  font-variant-numeric: tabular-nums;
}
</style>
