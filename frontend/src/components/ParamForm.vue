<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NForm,
  NFormItem,
  NGrid,
  NGridItem,
  NIcon,
  NInput,
  NInputNumber,
  NSwitch,
} from 'naive-ui'
import { ChevronDownOutline, ConstructOutline } from '@vicons/ionicons5'
import {
  DEFAULT_PROGRAM_FOOTER,
  DEFAULT_PROGRAM_HEADER,
  type GrooveParams,
  type NumericField,
  type ParamField,
  type ValidationIssue,
} from '../types/cam'
import { buildDerivedSummary } from '../utils/derivedSummary'
import { formatIssueMessage, issueFields } from '../utils/issueMessage'
import { countProgramLines } from '../utils/programBlock'
import {
  formatNumberDisplay,
  normalizeNumberValue,
  parseNumberDisplay,
} from '../utils/numberFormat'

interface NumberFieldDef {
  field: NumericField
  label: string
  unit: string
  step: number
  span?: 1 | 2
}

type ProgramField = 'programHeader' | 'programFooter'

const props = defineProps<{
  params: GrooveParams
  issues: ValidationIssue[]
  calculating: boolean
  generated: boolean
  notice?: string | null
}>()

const emit = defineEmits<{
  (e: 'update-field', field: ParamField, value: string | boolean): void
  (e: 'focus-field', field: string | null): void
  (e: 'calculate'): void
}>()

const geometryFields: NumberFieldDef[] = [
  { field: 'd1', label: '大径 D1', unit: 'mm', step: 0.1 },
  { field: 'd2', label: '槽底小径 D2', unit: 'mm', step: 0.1 },
  { field: 'l1', label: '右槽口 L1', unit: 'mm', step: 0.1 },
  { field: 'l3', label: '右槽底 L3', unit: 'mm', step: 0.1 },
  { field: 'l2', label: '左槽口 L2', unit: 'mm', step: 0.1 },
  { field: 'l4', label: '左槽底 L4', unit: 'mm', step: 0.1 },
  { field: 'r1', label: '右底圆弧 R1', unit: 'mm', step: 0.1 },
  { field: 'r2', label: '左底圆弧 R2', unit: 'mm', step: 0.1 },
]

const cuttingFields: NumberFieldDef[] = [
  { field: 'w', label: '切槽刀宽 W', unit: 'mm', step: 0.1 },
  { field: 'layerDepth', label: '每层切深 n', unit: 'mm', step: 0.1 },
  { field: 'stepOver', label: '横向步距 S', unit: 'mm', step: 0.1 },
  { field: 'allowance', label: '总留余量 A', unit: 'mm', step: 0.1 },
  { field: 'feed', label: '进给速度 F', unit: 'mm/r', step: 0.01, span: 2 },
]

const zStartField: NumberFieldDef[] = [
  { field: 'zStart', label: '初始安全 Z_start', unit: 'mm', step: 0.5 },
]

const fieldLabels = new Map<string, string>([
  ...[...geometryFields, ...cuttingFields, ...zStartField].map((field) => [field.field, field.label] as const),
  ['programHeader', '程序头'],
  ['programFooter', '程序尾'],
])

const numericInputProps = {
  class: 'tabular-nums',
  inputmode: 'decimal' as const,
  autocomplete: 'off',
  spellcheck: false,
}

const hoveredField = ref<NumericField | null>(null)
const focusedField = ref<NumericField | null>(null)

watch([hoveredField, focusedField], () => {
  emit('focus-field', focusedField.value ?? hoveredField.value)
})

onBeforeUnmount(() => {
  emit('focus-field', null)
})

const errorIssues = computed(() =>
  props.issues.filter((issue) => issue.level === 'error'),
)

const warningIssues = computed(() =>
  props.issues.filter((issue) => issue.level === 'warning'),
)

const hasIssues = computed(() =>
  Boolean(errorIssues.value.length || warningIssues.value.length || props.notice),
)

const derivedItems = computed(() => buildDerivedSummary(props.params))

const errorsByField = computed(() => {
  const map = new Map<string, string[]>()
  for (const issue of errorIssues.value) {
    for (const field of issueFields(issue)) {
      const messages = map.get(field) ?? []
      messages.push(issue.message)
      map.set(field, messages)
    }
  }
  return map
})

// 字段下只保留红框：错误文案统一显示在底部槽位，避免提示文字改变表单高度
function fieldError(field: string): string {
  const messages = errorsByField.value.get(field)
  return messages?.length ? messages.join('；') : ''
}

const programSectionRef = ref<HTMLElement | null>(null)
const programExpanded = ref(false)

const programLineSummary = computed(
  () => `${countProgramLines(props.params.programHeader)} 行 / ${countProgramLines(props.params.programFooter)} 行`,
)

const programErrorCount = computed(
  () => errorIssues.value.filter((issue) => issue.field === 'programHeader' || issue.field === 'programFooter').length,
)

// 头尾报错时自动展开并滚动到该区块：每次计算都会换一份 issues，手动折叠后再点计算仍会重新展开
watch([() => props.issues, programErrorCount], () => {
  if (programErrorCount.value > 0) {
    programExpanded.value = true
    void nextTick(() => programSectionRef.value?.scrollIntoView({ block: 'nearest', behavior: 'smooth' }))
  }
})

function numberValue(field: NumericField): number | null {
  const raw = props.params[field].trim()
  if (!raw) {
    return null
  }
  const parsed = Number(raw)
  return Number.isFinite(parsed) ? parsed : null
}

function handleNumberUpdate(field: NumericField, value: number | null) {
  emit(
    'update-field',
    field,
    value === null ? '' : formatNumberDisplay(normalizeNumberValue(value)),
  )
}

function handleSafeRetractUpdate(value: boolean) {
  emit('update-field', 'safeRetract', value)
}

function handleProgramUpdate(field: ProgramField, value: string) {
  emit('update-field', field, value)
}

function restoreProgramDefaults() {
  emit('update-field', 'programHeader', DEFAULT_PROGRAM_HEADER)
  emit('update-field', 'programFooter', DEFAULT_PROGRAM_FOOTER)
}

function clearHover(field: NumericField) {
  if (hoveredField.value === field) {
    hoveredField.value = null
  }
}

function clearFocus(field: NumericField) {
  if (focusedField.value === field) {
    focusedField.value = null
  }
}

function handleFieldWheel(event: WheelEvent) {
  const wrapper = event.currentTarget as HTMLElement | null
  const active = document.activeElement
  if (wrapper && active instanceof HTMLElement && wrapper.contains(active)) {
    active.blur()
  }
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key !== 'Enter') {
    return
  }
  const target = event.target as HTMLElement | null
  if (target?.closest('.n-input-number')) {
    event.preventDefault()
    if (!props.calculating) {
      emit('calculate')
    }
  }
}

function handleCalculateClick() {
  if (!props.calculating) {
    emit('calculate')
  }
}

const safeRetractFeedback = computed(() =>
  props.params.safeRetract
    ? 'n ≥ 2.0 时按 X_prev + 2.0 抬刀'
    : '关闭：仅按 X_i + 2.0 抬刀，横移有撞刀风险',
)
</script>

<template>
  <div class="param-form" @keydown="handleKeydown">
    <NForm
      class="form-scroll"
      :model="params"
      label-placement="top"
      size="small"
      @submit.prevent
    >
      <section class="form-section">
        <div class="section-heading">
          <span class="section-bar" />
          <span>零件几何尺寸</span>
          <span class="section-hint">单位 mm</span>
        </div>
        <NGrid :cols="2" :x-gap="10" :y-gap="8">
          <NGridItem v-for="field in geometryFields" :key="field.field">
            <NFormItem
              :label="field.label"
              :validation-status="fieldError(field.field) ? 'error' : undefined"
              :show-feedback="false"
            >
              <div
                class="field-control"
                :title="fieldError(field.field) || undefined"
                @mouseenter="hoveredField = field.field"
                @mouseleave="clearHover(field.field)"
                @wheel="handleFieldWheel"
              >
                <NInputNumber
                  :value="numberValue(field.field)"
                  :status="fieldError(field.field) ? 'error' : undefined"
                  :step="field.step"
                  :show-button="false"
                  :format="formatNumberDisplay"
                  :parse="parseNumberDisplay"
                  :input-props="numericInputProps"
                  @update:value="handleNumberUpdate(field.field, $event)"
                  @focus="focusedField = field.field"
                  @blur="clearFocus(field.field)"
                >
                  <template #suffix>
                    <span class="unit-suffix">{{ field.unit }}</span>
                  </template>
                </NInputNumber>
              </div>
            </NFormItem>
          </NGridItem>
        </NGrid>
      </section>

      <section class="form-section">
        <div class="section-heading">
          <span class="section-bar" />
          <span>刀具与切削参数</span>
        </div>
        <NGrid :cols="2" :x-gap="10" :y-gap="8">
          <NGridItem
            v-for="field in cuttingFields"
            :key="field.field"
            :span="field.span ?? 1"
          >
            <NFormItem
              :label="field.label"
              :validation-status="fieldError(field.field) ? 'error' : undefined"
              :show-feedback="false"
            >
              <div
                class="field-control"
                :title="fieldError(field.field) || undefined"
                @mouseenter="hoveredField = field.field"
                @mouseleave="clearHover(field.field)"
                @wheel="handleFieldWheel"
              >
                <NInputNumber
                  :value="numberValue(field.field)"
                  :status="fieldError(field.field) ? 'error' : undefined"
                  :step="field.step"
                  :show-button="false"
                  :format="formatNumberDisplay"
                  :parse="parseNumberDisplay"
                  :input-props="numericInputProps"
                  @update:value="handleNumberUpdate(field.field, $event)"
                  @focus="focusedField = field.field"
                  @blur="clearFocus(field.field)"
                >
                  <template #suffix>
                    <span class="unit-suffix">{{ field.unit }}</span>
                  </template>
                </NInputNumber>
              </div>
            </NFormItem>
          </NGridItem>
        </NGrid>
      </section>

      <section class="form-section section-safety">
        <div class="section-heading">
          <span class="section-bar" />
          <span>安全与防撞设置</span>
        </div>
        <NGrid :cols="2" :x-gap="10" :y-gap="8">
          <NGridItem v-for="field in zStartField" :key="field.field">
            <NFormItem
              :label="field.label"
              :validation-status="fieldError(field.field) ? 'error' : undefined"
              :show-feedback="false"
            >
              <div
                class="field-control"
                :title="fieldError(field.field) || undefined"
                @mouseenter="hoveredField = field.field"
                @mouseleave="clearHover(field.field)"
                @wheel="handleFieldWheel"
              >
                <NInputNumber
                  :value="numberValue(field.field)"
                  :status="fieldError(field.field) ? 'error' : undefined"
                  :step="field.step"
                  :show-button="false"
                  :format="formatNumberDisplay"
                  :parse="parseNumberDisplay"
                  :input-props="numericInputProps"
                  @update:value="handleNumberUpdate(field.field, $event)"
                  @focus="focusedField = field.field"
                  @blur="clearFocus(field.field)"
                >
                  <template #suffix>
                    <span class="unit-suffix">{{ field.unit }}</span>
                  </template>
                </NInputNumber>
              </div>
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem
              label="安全抬刀保护"
              :feedback="safeRetractFeedback"
              :show-feedback="true"
            >
              <div class="switch-row">
                <NSwitch
                  :value="params.safeRetract"
                  @update:value="handleSafeRetractUpdate"
                />
                <span class="switch-text" :class="{ enabled: params.safeRetract }">
                  {{ params.safeRetract ? '已开启' : '已关闭' }}
                </span>
              </div>
            </NFormItem>
          </NGridItem>
        </NGrid>
      </section>

      <section ref="programSectionRef" class="form-section">
        <button
          type="button"
          class="section-heading program-toggle"
          :class="{ 'has-error': programErrorCount > 0 }"
          :aria-expanded="programExpanded"
          @click="programExpanded = !programExpanded"
        >
          <span class="section-bar" />
          <span>程序头 / 程序尾</span>
          <span v-if="programErrorCount" class="program-error">{{ programErrorCount }} 项错误</span>
          <span class="section-hint">{{ programLineSummary }}</span>
          <NIcon class="program-chevron" :class="{ expanded: programExpanded }">
            <ChevronDownOutline />
          </NIcon>
        </button>
        <div v-if="programExpanded" class="program-body">
          <NFormItem
            v-for="field in (['programHeader', 'programFooter'] as ProgramField[])"
            :key="field"
            :label="fieldLabels.get(field)"
            :validation-status="fieldError(field) ? 'error' : undefined"
            :show-feedback="false"
          >
            <NInput
              class="program-input"
              type="textarea"
              :value="params[field]"
              :status="fieldError(field) ? 'error' : undefined"
              :autosize="{ minRows: 3, maxRows: 8 }"
              :input-props="{ autocomplete: 'off', spellcheck: false }"
              placeholder="留空则不输出"
              @update:value="handleProgramUpdate(field, $event)"
            />
          </NFormItem>
          <NButton class="program-reset" size="tiny" quaternary @click="restoreProgramDefaults">
            恢复默认头尾
          </NButton>
        </div>
      </section>
    </NForm>

    <div class="form-footer">
      <div class="info-slot">
        <div v-if="hasIssues" class="validation-stack">
          <NAlert
            v-if="errorIssues.length"
            type="error"
            :bordered="false"
            title="参数校验未通过，旧 G 代码已清空"
          >
            <ul class="alert-list">
              <li v-for="(issue, index) in errorIssues" :key="`${issue.code}-${index}`">
                {{ formatIssueMessage(issue, fieldLabels) }}
              </li>
            </ul>
          </NAlert>
          <NAlert
            v-else-if="warningIssues.length"
            type="warning"
            :bordered="false"
            title="工艺安全提示，请确认后继续"
          >
            <ul class="alert-list">
              <li v-for="(issue, index) in warningIssues" :key="`${issue.code}-${index}`">
                {{ issue.message }}
              </li>
            </ul>
          </NAlert>
          <NAlert
            v-if="notice"
            type="info"
            :bordered="false"
            :show-icon="false"
            class="notice-alert"
          >
            {{ notice }}
          </NAlert>
        </div>

        <div v-else class="derived-card">
          <div class="derived-head">
            <span>派生尺寸快览</span>
            <span class="derived-badge" :class="{ ok: generated }">
              {{ generated ? '校验通过' : '待计算' }}
            </span>
          </div>
          <div class="derived-grid">
            <div v-for="item in derivedItems" :key="item.key" class="derived-item">
              <span class="derived-label">
                {{ item.label }}
                <i v-if="item.formula">{{ item.formula }}</i>
              </span>
              <b class="derived-value">{{ item.value }}</b>
            </div>
          </div>
        </div>
      </div>

      <NButton
        class="calculate-button"
        type="primary"
        :loading="calculating"
        @click="handleCalculateClick"
      >
        <template #icon>
          <NIcon><ConstructOutline /></NIcon>
        </template>
        {{ calculating ? '正在生成…' : '计算并生成 G 代码' }}
      </NButton>
      <div class="shortcut-hint">按 Enter 快速计算 · 滚轮不会改动数值</div>
    </div>
  </div>
</template>

<style scoped>
.param-form {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  min-height: 0;
  background: var(--bg-panel);
}

/* 右侧常驻滚动条槽位：滚动条出现或消失时表单列宽保持不变 */
.form-scroll {
  flex: 1 1 auto;
  min-height: 0;
  padding: 10px 4px 2px 12px;
  overflow-y: auto;
  scrollbar-gutter: stable;
}

.form-section + .form-section {
  margin-top: 12px;
}

.section-heading {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 6px;
  color: #334155;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.01em;
}

.section-bar {
  display: inline-block;
  width: 3px;
  height: 12px;
  background: var(--color-primary);
  border-radius: 2px;
}

.section-hint {
  margin-left: auto;
  color: #94a3b8;
  font-size: 10px;
  font-weight: 400;
}

.program-toggle {
  width: 100%;
  padding: 3px 2px 3px 0;
  font-family: inherit;
  text-align: left;
  background: transparent;
  border: 0;
  border-radius: 4px;
  cursor: pointer;
}

.program-toggle:hover {
  color: var(--color-primary);
}

.program-toggle.has-error {
  color: var(--color-error);
}

.program-error {
  padding: 0 6px;
  color: #ffffff;
  font-size: 10px;
  font-weight: 600;
  line-height: 15px;
  background: var(--color-error);
  border-radius: 999px;
}

.program-chevron {
  color: #94a3b8;
  transition: transform 0.15s ease;
}

.program-chevron.expanded {
  transform: rotate(180deg);
}

.program-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 6px 0 2px;
}

.program-reset {
  align-self: flex-end;
}

.program-input :deep(.n-input__textarea-el) {
  font-family: var(--font-mono);
  font-size: 11.5px;
  line-height: 1.55;
}

.field-control {
  width: 100%;
}

.param-form :deep(.n-form-item) {
  --n-label-height: 0px !important;
  margin-bottom: 0;
}

.param-form :deep(.n-form-item-label) {
  min-height: 0;
  padding: 0 0 3px 2px !important;
  color: #475569;
  font-weight: 500;
}

.param-form :deep(.n-form-item-feedback-wrapper) {
  min-height: 17px;
  padding-top: 1px;
}

.param-form :deep(.n-input-number) {
  width: 100%;
}

.param-form :deep(.n-input__input-el) {
  font-variant-numeric: tabular-nums;
}

.unit-suffix {
  color: #94a3b8;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  user-select: none;
}

.switch-row {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 28px;
}

.switch-text {
  color: #64748b;
  font-size: 12px;
  font-weight: 500;
}

.switch-text.enabled {
  color: var(--color-success);
}

.form-footer {
  flex: 0 0 auto;
  padding: 8px 12px;
  background: #ffffff;
  border-top: 1px solid var(--border-subtle);
  box-shadow: 0 -4px 10px rgba(15, 23, 42, 0.03);
}

.info-slot {
  flex: 0 0 auto;
  max-height: 146px;
  margin-bottom: 8px;
  overflow-y: auto;
}

.derived-card {
  box-sizing: border-box;
  padding: 8px 10px;
  background: #f8fafc;
  border: 1px solid var(--border-subtle);
  border-radius: 6px;
}

.derived-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  height: 18px;
  margin-bottom: 6px;
  color: #475569;
  font-size: 11px;
  font-weight: 600;
}

.derived-badge {
  padding: 0 6px;
  color: #64748b;
  font-size: 10px;
  font-weight: 500;
  line-height: 16px;
  background: #e2e8f0;
  border-radius: 999px;
}

.derived-badge.ok {
  color: var(--color-success);
  background: #d1fae5;
}

.derived-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 10px;
}

.derived-item {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 6px;
  height: 24px;
  color: #64748b;
  font-size: 11px;
  border-bottom: 1px dashed var(--border-subtle);
}

.derived-label i {
  margin-left: 3px;
  color: #94a3b8;
  font-style: normal;
}

.derived-value {
  color: #1e293b;
  font-family: var(--font-mono);
  font-size: 11.5px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.validation-stack {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.validation-stack :deep(.n-alert) {
  --n-padding: 6px 10px !important;
  --n-icon-size: 16px !important;
  --n-icon-margin: 6px 6px 0 9px !important;
  --n-icon-margin-left: 9px !important;
  --n-icon-margin-right: 6px !important;
  --n-line-height: 1.5 !important;
  border-radius: 6px;
}

.validation-stack :deep(.n-alert-body__title) {
  font-size: 12px;
  line-height: 16px;
  font-weight: 600;
}

.validation-stack :deep(.n-alert-body__title + .n-alert-body__content) {
  margin-top: 2px;
}

.validation-stack :deep(.n-alert-body__content) {
  font-size: 11px;
  line-height: 1.5;
}

.alert-list {
  margin: 3px 0 0;
  padding-left: 16px;
}

.alert-list li + li {
  margin-top: 2px;
}

.calculate-button {
  width: 100%;
  font-weight: 600;
}

.shortcut-hint {
  margin-top: 4px;
  color: #94a3b8;
  font-size: 10px;
  text-align: center;
}
</style>
