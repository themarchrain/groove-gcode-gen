<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { NConfigProvider, NMessageProvider, dateZhCN, zhCN } from 'naive-ui'
import { Calculate, LoadPreset, SavePreset } from '../wailsjs/go/main/App'
import type { update } from '../wailsjs/go/models'
import HeaderBar from './components/HeaderBar.vue'
import GrooveDiagramSvg from './components/GrooveDiagramSvg.vue'
import ParamForm from './components/ParamForm.vue'
import ToolpathCanvas from './components/ToolpathCanvas.vue'
import PlaybackControls from './components/PlaybackControls.vue'
import GCodeViewer from './components/GCodeViewer.vue'
import SafetyBanner from './components/SafetyBanner.vue'
import WelcomeDialog from './components/WelcomeDialog.vue'
import UpdateDialog from './components/UpdateDialog.vue'
import AboutDialog from './components/AboutDialog.vue'
import { usePlayback } from './composables/usePlayback'
import { camThemeOverrides } from './theme/naiveTheme'
import {
  createDefaultParams,
  normalizeLoadedParams,
  type CalculateResult,
  type GrooveParams,
  type ParamField,
  type ValidationIssue,
} from './types/cam'

const params = reactive<GrooveParams>(createDefaultParams())
const issues = ref<ValidationIssue[]>([])
const result = ref<CalculateResult | null>(null)
const calculating = ref(false)
const activeField = ref<string | null>(null)
const notice = ref<string | null>(null)
const canvasRef = ref<InstanceType<typeof ToolpathCanvas> | null>(null)
const welcomeRef = ref<InstanceType<typeof WelcomeDialog> | null>(null)
const updateRef = ref<InstanceType<typeof UpdateDialog> | null>(null)
const aboutRef = ref<InstanceType<typeof AboutDialog> | null>(null)
const welcomeResolved = ref(false)

const {
  isPlaying,
  activeStepIndex,
  segmentProgress,
  speedMultiplier,
  viewportMode,
  totalSteps,
  currentLineNumber,
  currentZ,
  currentX,
  togglePlay,
  replay,
  nextStep,
  prevStep,
  seekToStep,
  jumpToLine,
  setSpeed,
  setViewportMode,
  resetPlayback,
} = usePlayback(result)

const hasErrors = computed(() =>
  issues.value.some((issue) => issue.level === 'error'),
)

const hasValidResult = computed(() => result.value?.valid === true)

const selectedLine = computed<number | null>(() => currentLineNumber.value)

const defaultExportName = computed(() => {
  const geometry = result.value?.valid ? result.value.geometry : undefined
  if (!geometry) {
    return 'groove_gcode.nc'
  }
  return `groove_D1_${geometry.dMajor}_D2_${geometry.dMinor}.nc`
})

function hasWailsBridge(): boolean {
  const bridge = (window as unknown as { go?: unknown }).go
  return Boolean(bridge)
}

function resetCalculationState() {
  issues.value = []
  result.value = null
  resetPlayback()
}

function handleUpdateField(field: ParamField, value: string | boolean) {
  if (field === 'safeRetract') {
    if (typeof value === 'boolean') {
      params.safeRetract = value
    }
  } else if (field === 'allowanceMode') {
    if (value === 'normal' || value === 'horizontal') {
      params.allowanceMode = value
    }
  } else if (typeof value === 'string') {
    params[field] = value
  }
  resetCalculationState()
  notice.value = null
}

function handleReplaceParams(next: GrooveParams) {
  Object.assign(params, next)
  resetCalculationState()
  notice.value = null
  activeField.value = null
}

async function handleCalculate() {
  if (calculating.value) {
    return
  }
  if (!hasWailsBridge()) {
    resetCalculationState()
    notice.value = '未检测到桌面端接口，请在 Wails 应用中运行后重试。'
    return
  }

  calculating.value = true
  notice.value = null
  try {
    const computedResult = await Calculate({ ...params })
    issues.value = Array.isArray(computedResult.issues) ? computedResult.issues : []
    if (!computedResult.valid) {
      result.value = null
      resetPlayback()
      return
    }

    result.value = computedResult
    try {
      await SavePreset({ ...params })
    } catch {
      notice.value = 'G 代码已生成，但保存本地预设失败，请检查用户配置目录的写入权限。'
    }
  } catch {
    issues.value = []
    result.value = null
    resetPlayback()
    notice.value = '计算请求失败，请确认应用后端已正常启动后重试。'
  } finally {
    calculating.value = false
  }
}

function handleSeekLine(lineNumber: number) {
  jumpToLine(lineNumber)
}

function handleResetView() {
  canvasRef.value?.resetView()
}

function openAbout() {
  aboutRef.value?.open()
}

function handleAboutUpdateAvailable(info: update.Info) {
  updateRef.value?.openWithInfo(info)
}

function handleAboutShowWelcome() {
  welcomeRef.value?.open()
}

onMounted(async () => {
  if (!hasWailsBridge()) {
    return
  }
  try {
    const loaded = await LoadPreset()
    Object.assign(params, normalizeLoadedParams(loaded))
  } catch {
    notice.value = '读取上次保存的参数失败，已使用默认参数。'
  }
})
</script>

<template>
  <NConfigProvider
    :locale="zhCN"
    :date-locale="dateZhCN"
    :theme-overrides="camThemeOverrides"
  >
    <NMessageProvider :max="3">
      <div class="app-shell">
        <HeaderBar
          :params="params"
          @update-field="handleUpdateField"
          @replace-params="handleReplaceParams"
          @open-about="openAbout"
        />

        <div class="workspace">
          <aside class="left-panel">
            <ParamForm
              :params="params"
              :issues="issues"
              :calculating="calculating"
              :generated="hasValidResult"
              :notice="notice"
              @update-field="handleUpdateField"
              @focus-field="activeField = $event"
              @calculate="handleCalculate"
            />
          </aside>

          <main class="right-panel">
            <div class="simulation-pane">
              <ToolpathCanvas
                ref="canvasRef"
                :result="result"
                :params="params"
                :active-step-index="activeStepIndex"
                :segment-progress="segmentProgress"
                :current-z="currentZ"
                :current-x="currentX"
                :viewport-mode="viewportMode"
                :invalid="hasErrors"
              />
              <PlaybackControls
                :is-playing="isPlaying"
                :active-step-index="activeStepIndex"
                :total-steps="totalSteps"
                :speed-multiplier="speedMultiplier"
                :viewport-mode="viewportMode"
                :disabled="!hasValidResult"
                @toggle-play="togglePlay"
                @replay="replay"
                @prev-step="prevStep"
                @next-step="nextStep"
                @seek-step="seekToStep"
                @update:speed-multiplier="setSpeed"
                @update:viewport-mode="setViewportMode"
                @reset-view="handleResetView"
              />
            </div>

            <div class="bottom-panel">
              <GrooveDiagramSvg
                class="diagram-pane"
                :params="params"
                :active-field="activeField"
              />
              <GCodeViewer
                class="gcode-pane"
                :result="result"
                :invalid="hasErrors"
                :selected-line="selectedLine"
                :default-name="defaultExportName"
                @seek-line="handleSeekLine"
              />
            </div>
          </main>
        </div>

        <SafetyBanner />
      </div>
      <WelcomeDialog ref="welcomeRef" @resolved="welcomeResolved = true" />
      <UpdateDialog ref="updateRef" :enabled="welcomeResolved" />
      <AboutDialog
        ref="aboutRef"
        @update-available="handleAboutUpdateAvailable"
        @show-welcome="handleAboutShowWelcome"
      />
    </NMessageProvider>
  </NConfigProvider>
</template>

<style scoped>
.app-shell {
  display: flex;
  flex-direction: column;
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  background: var(--bg-app);
}

.workspace {
  display: flex;
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
}

.left-panel {
  display: flex;
  flex: 0 0 370px;
  flex-direction: column;
  width: 370px;
  min-height: 0;
  overflow: hidden;
  background: var(--bg-panel);
  border-right: 1px solid var(--border-subtle);
}

.right-panel {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
}

.simulation-pane {
  display: flex;
  flex: 62 1 0;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
  background: #0b1120;
}

.bottom-panel {
  display: flex;
  flex: 38 1 0;
  min-height: 0;
  overflow: hidden;
  border-top: 1px solid var(--border-subtle);
}

.diagram-pane {
  flex: 1 1 50%;
  min-width: 0;
  min-height: 0;
  border-right: 1px solid var(--border-subtle);
}

.gcode-pane {
  flex: 1 1 50%;
  min-width: 0;
  min-height: 0;
}
</style>
