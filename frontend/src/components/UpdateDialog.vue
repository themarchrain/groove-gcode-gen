<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NButton, NCheckbox, NModal, useMessage } from 'naive-ui'
import { EventsOn, Quit } from '../../wailsjs/runtime/runtime'
import {
  CheckForUpdates,
  DownloadAndInstallUpdate,
  GetSkippedUpdateVersion,
  SkipUpdateVersion,
} from '../../wailsjs/go/main/App'
import type { update } from '../../wailsjs/go/models'

type Phase = 'prompt' | 'downloading' | 'ready'

type DownloadProgressEvent = {
  downloaded?: number
  total?: number
  percent?: number
}

const props = defineProps<{
  enabled: boolean
}>()

const message = useMessage()
const show = ref(false)
const info = ref<update.Info | null>(null)
const skipVersion = ref(false)
const phase = ref<Phase>('prompt')
const errorMessage = ref('')
const progress = ref({ downloaded: 0, total: 0, percent: -1 })
let checked = false
let offProgress: (() => void) | null = null

const progressLabel = computed(() => {
  if (progress.value.percent < 0) {
    return ''
  }
  return `${Math.max(0, Math.min(100, progress.value.percent))}%`
})

const progressStyle = computed(() => {
  if (progress.value.percent < 0) {
    return undefined
  }
  return { width: `${Math.max(0, Math.min(100, progress.value.percent))}%` }
})

const progressDetail = computed(() => {
  if (progress.value.total <= 0) {
    return ''
  }
  return `${formatSize(progress.value.downloaded)} / ${formatSize(progress.value.total)}`
})

function formatSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) {
    return '0 MB'
  }
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

function describeError(error: unknown): string {
  if (typeof error === 'string' && error.trim()) {
    return error
  }
  if (error instanceof Error && error.message.trim()) {
    return error.message
  }
  return '请稍后重试。'
}

function hasWailsBridge(): boolean {
  return Boolean((window as unknown as { go?: unknown }).go)
}

function handleDownloadProgress(payload: DownloadProgressEvent) {
  if (phase.value !== 'downloading') {
    return
  }
  progress.value = {
    downloaded: Number(payload?.downloaded) || 0,
    total: Number(payload?.total) || 0,
    percent: typeof payload?.percent === 'number' ? payload.percent : -1,
  }
}

async function runCheck() {
  if (checked || !hasWailsBridge()) {
    return
  }
  checked = true
  try {
    const result = await CheckForUpdates()
    if (!result.available) {
      return
    }
    let skipped = ''
    try {
      skipped = await GetSkippedUpdateVersion()
    } catch {
      skipped = ''
    }
    if (skipped && skipped === result.latestVersion) {
      return
    }
    info.value = result
    phase.value = 'prompt'
    errorMessage.value = ''
    show.value = true
  } catch {
    // 检查失败不打断正常使用
  }
}

async function persistSkipIfNeeded() {
  if (!skipVersion.value || !info.value) {
    return
  }
  try {
    await SkipUpdateVersion(info.value.latestVersion)
  } catch {
    message.error('保存跳过版本失败，下次启动仍会提示该版本。')
  }
}

async function handleLater() {
  if (phase.value !== 'prompt') {
    return
  }
  await persistSkipIfNeeded()
  show.value = false
}

async function handleUpdate() {
  if (!info.value || phase.value !== 'prompt' || !hasWailsBridge()) {
    return
  }
  phase.value = 'downloading'
  errorMessage.value = ''
  progress.value = { downloaded: 0, total: 0, percent: -1 }
  try {
    await DownloadAndInstallUpdate()
    phase.value = 'ready'
    window.setTimeout(() => {
      try {
        Quit()
      } catch {
        // 由后端退出流程接管
      }
    }, 700)
  } catch (error) {
    phase.value = 'prompt'
    errorMessage.value = `更新失败：${describeError(error)}`
  }
}

function openWithInfo(nextInfo: update.Info) {
  checked = true
  info.value = nextInfo
  phase.value = 'prompt'
  errorMessage.value = ''
  skipVersion.value = false
  progress.value = { downloaded: 0, total: 0, percent: -1 }
  show.value = true
}

defineExpose({ openWithInfo })

watch(
  () => props.enabled,
  (enabled) => {
    if (enabled) {
      void runCheck()
    }
  },
  { immediate: true },
)

onMounted(() => {
  if (!hasWailsBridge()) {
    return
  }
  try {
    offProgress = EventsOn('update:download', handleDownloadProgress)
  } catch {
    offProgress = null
  }
})

onBeforeUnmount(() => {
  offProgress?.()
})
</script>

<template>
  <NModal
    v-model:show="show"
    :mask-closable="false"
    :close-on-esc="false"
    :closable="false"
    transform-origin="center"
  >
    <div v-if="info" class="update-dialog" role="dialog" aria-modal="true" aria-labelledby="update-title">
      <div class="update-header">
        <div class="update-eyebrow">软件更新</div>
        <h2 id="update-title" class="update-title">发现新版本 v{{ info.latestVersion }}</h2>
        <p class="update-current">当前版本 v{{ info.currentVersion }}</p>
      </div>

      <div class="update-body">
        <template v-if="phase === 'prompt'">
          <div v-if="info.releaseName" class="release-name">{{ info.releaseName }}</div>
          <div class="release-notes">
            <template v-if="info.releaseNotes">{{ info.releaseNotes }}</template>
            <span v-else class="release-notes-empty">该版本未提供更新说明。</span>
          </div>
          <div v-if="errorMessage" class="update-error">{{ errorMessage }}</div>
          <div class="update-hint">更新将自动下载并安装，完成后应用会自动重启。</div>
        </template>

        <template v-else-if="phase === 'downloading'">
          <div class="progress-head">
            <span class="progress-title">正在下载更新</span>
            <span class="progress-percent">{{ progressLabel }}</span>
          </div>
          <div class="progress-track">
            <div
              class="progress-bar"
              :class="{ indeterminate: progress.percent < 0 }"
              :style="progressStyle"
            />
          </div>
          <div class="progress-detail">{{ progressDetail || '请稍候…' }}</div>
          <div class="update-hint">下载完成后将自动校验、安装并重启应用，请勿关闭窗口。</div>
        </template>

        <template v-else>
          <div class="ready-block">
            <div class="ready-title">更新已下载</div>
            <div class="ready-desc">应用即将关闭并自动完成安装，随后重新启动。</div>
          </div>
        </template>
      </div>

      <div v-if="phase === 'prompt'" class="update-footer">
        <NCheckbox v-model:checked="skipVersion">跳过此版本</NCheckbox>
        <div class="update-actions">
          <NButton @click="handleLater">稍后再说</NButton>
          <NButton type="primary" @click="handleUpdate">{{ errorMessage ? '重试更新' : '立即更新' }}</NButton>
        </div>
      </div>
    </div>
  </NModal>
</template>

<style scoped>
.update-dialog {
  width: 500px;
  max-width: calc(100vw - 40px);
  overflow: hidden;
  background: #ffffff;
  border: 1px solid #dbe3ee;
  border-radius: 10px;
  box-shadow: 0 20px 60px rgba(15, 23, 42, 0.28);
}

.update-header {
  padding: 22px 26px 16px;
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
}

.update-eyebrow {
  color: #2563eb;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.12em;
}

.update-title {
  margin: 4px 0 0;
  color: #0f172a;
  font-size: 20px;
  font-weight: 700;
  line-height: 1.3;
}

.update-current {
  margin: 5px 0 0;
  color: #64748b;
  font-size: 12px;
  line-height: 1.4;
}

.update-body {
  padding: 18px 26px;
}

.release-name {
  margin-bottom: 8px;
  color: #0f172a;
  font-size: 13px;
  font-weight: 600;
}

.release-notes {
  max-height: 220px;
  overflow-y: auto;
  color: #334155;
  font-size: 13px;
  line-height: 1.65;
  white-space: pre-wrap;
  word-break: break-word;
}

.release-notes-empty {
  color: #94a3b8;
}

.update-hint {
  margin-top: 14px;
  color: #64748b;
  font-size: 12px;
  line-height: 1.55;
}

.update-error {
  margin-top: 14px;
  padding: 9px 11px;
  color: #b91c1c;
  background: #fef2f2;
  border: 1px solid #fecaca;
  border-radius: 6px;
  font-size: 12px;
  line-height: 1.5;
  word-break: break-word;
}

.progress-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.progress-title {
  color: #0f172a;
  font-size: 14px;
  font-weight: 600;
}

.progress-percent {
  color: #2563eb;
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.progress-track {
  position: relative;
  height: 8px;
  margin-top: 14px;
  overflow: hidden;
  background: #e2e8f0;
  border-radius: 999px;
}

.progress-bar {
  height: 100%;
  background: #2563eb;
  border-radius: 999px;
  transition: width 0.15s ease-out;
}

.progress-bar.indeterminate {
  width: 35%;
  animation: update-progress-slide 1.2s ease-in-out infinite;
}

@keyframes update-progress-slide {
  0% {
    transform: translateX(-100%);
  }
  100% {
    transform: translateX(300%);
  }
}

.progress-detail {
  min-height: 18px;
  margin-top: 8px;
  color: #64748b;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.ready-block {
  padding: 6px 0 2px;
}

.ready-title {
  color: #0f172a;
  font-size: 14px;
  font-weight: 600;
}

.ready-desc {
  margin-top: 6px;
  color: #64748b;
  font-size: 12px;
  line-height: 1.55;
}

.update-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 26px;
  background: #f8fafc;
  border-top: 1px solid #e2e8f0;
}

.update-footer :deep(.n-checkbox) {
  align-items: center;
}

.update-footer :deep(.n-checkbox .n-checkbox-box-wrapper) {
  height: var(--n-size);
}

.update-footer :deep(.n-checkbox__label) {
  padding-top: 0;
  padding-bottom: 0;
  color: #475569;
  font-size: 12px;
  line-height: 1;
}

.update-actions {
  display: flex;
  gap: 8px;
}

.update-actions .n-button {
  min-width: 88px;
}
</style>
