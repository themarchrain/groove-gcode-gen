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
  FlaskOutline,
  InformationCircleOutline,
  RefreshOutline,
  ShieldCheckmarkOutline,
} from '@vicons/ionicons5'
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
}>()

const message = useMessage()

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
</script>

<template>
  <header class="header-bar">
    <div class="brand">
      <div class="brand-mark" aria-hidden="true">
        <span />
        <span />
        <span />
      </div>
      <h1 class="brand-title">外圆倒梯形细腰槽粗加工 G 代码生成工具</h1>
    </div>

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
  padding: 0 12px;
  overflow: hidden;
  background: var(--bg-panel);
  border-bottom: 1px solid var(--border-subtle);
}

.brand {
  display: flex;
  flex: 0 1 auto;
  align-items: center;
  gap: 9px;
  min-width: 0;
}

.brand-mark {
  display: flex;
  flex: 0 0 24px;
  align-items: flex-end;
  justify-content: center;
  gap: 2px;
  width: 24px;
  height: 24px;
  padding: 5px 4px;
  background: linear-gradient(145deg, #2563eb, #1e40af);
  border-radius: 6px;
  box-shadow: 0 1px 2px rgba(37, 99, 235, 0.28);
}

.brand-mark span {
  display: block;
  width: 3px;
  background: #ffffff;
  border-radius: 1px;
}

.brand-mark span:nth-child(1) {
  height: 8px;
  opacity: 0.75;
}

.brand-mark span:nth-child(2) {
  height: 5px;
  opacity: 0.95;
}

.brand-mark span:nth-child(3) {
  height: 11px;
  opacity: 0.85;
}

.brand-title {
  margin: 0;
  overflow: hidden;
  color: #0f172a;
  font-size: 14px;
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: 0.01em;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.header-actions {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 8px;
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
