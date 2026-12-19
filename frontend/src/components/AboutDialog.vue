<script setup lang="ts">
import { computed, ref } from 'vue'
import { NButton, NModal } from 'naive-ui'
import {
  CheckForUpdates,
  GetAppVersion,
  GetUpdateProvider,
} from '../../wailsjs/go/main/App'
import type { update } from '../../wailsjs/go/models'
import appIcon from '../assets/app-icon.png'
import { formatUpdateProvider } from '../utils/updateProvider'

const emit = defineEmits<{
  (e: 'update-available', info: update.Info): void
  (e: 'show-welcome'): void
}>()

const show = ref(false)
const version = ref('')
const provider = ref('')
const checking = ref(false)
const errorMessage = ref('')
const statusMessage = ref('')
let pendingAction: 'update' | 'welcome' | null = null
let pendingUpdate: update.Info | null = null

const versionText = computed(() => (version.value ? `v${version.value}` : '—'))
const providerText = computed(() => provider.value || '—')

function hasWailsBridge(): boolean {
  return Boolean((window as unknown as { go?: unknown }).go)
}

function describeError(error: unknown): string {
  if (typeof error === 'string' && error.trim()) {
    return error.trim()
  }
  if (error instanceof Error && error.message.trim()) {
    return error.message.trim()
  }
  return '请稍后重试。'
}

async function loadMeta() {
  if (!hasWailsBridge()) {
    return
  }
  if (!version.value) {
    try {
      version.value = await GetAppVersion()
    } catch {
      version.value = ''
    }
  }
  if (!provider.value) {
    try {
      provider.value = formatUpdateProvider(await GetUpdateProvider())
    } catch {
      provider.value = ''
    }
  }
}

function open() {
  errorMessage.value = ''
  statusMessage.value = ''
  pendingAction = null
  pendingUpdate = null
  show.value = true
  void loadMeta()
}

async function handleCheckUpdate() {
  if (checking.value) {
    return
  }
  if (!hasWailsBridge()) {
    errorMessage.value = '未检测到桌面端接口，请在 Wails 应用中运行后重试。'
    return
  }
  checking.value = true
  errorMessage.value = ''
  statusMessage.value = ''
  try {
    const result = await CheckForUpdates()
    if (result.available) {
      pendingAction = 'update'
      pendingUpdate = result
      show.value = false
      return
    }
    statusMessage.value = `当前已是最新版本 v${result.currentVersion || version.value}`
  } catch (error) {
    errorMessage.value = `检查更新失败：${describeError(error)}`
  } finally {
    checking.value = false
  }
}

function handleShowWelcome() {
  if (checking.value) {
    return
  }
  pendingAction = 'welcome'
  pendingUpdate = null
  show.value = false
}

function handleClose() {
  if (checking.value) {
    return
  }
  show.value = false
}

function handleAfterLeave() {
  const action = pendingAction
  const info = pendingUpdate
  pendingAction = null
  pendingUpdate = null
  if (action === 'update' && info) {
    emit('update-available', info)
  } else if (action === 'welcome') {
    emit('show-welcome')
  }
}

defineExpose({ open })
</script>

<template>
  <NModal
    v-model:show="show"
    :mask-closable="false"
    :close-on-esc="false"
    :closable="false"
    transform-origin="center"
    @after-leave="handleAfterLeave"
  >
    <div class="about-dialog" role="dialog" aria-modal="true" aria-labelledby="about-title">
      <div class="about-header">
        <img :src="appIcon" class="about-icon" alt="" draggable="false" />
        <div class="about-heading">
          <div class="about-eyebrow">关于</div>
          <h2 id="about-title" class="about-title">GrooveCode</h2>
          <p class="about-subtitle">外圆倒梯形细腰槽粗加工 G 代码生成工具</p>
        </div>
      </div>

      <div class="about-body">
        <div class="about-rows">
          <div class="about-row">
            <span class="about-label">当前版本</span>
            <span class="about-value">{{ versionText }}</span>
          </div>
          <div class="about-row">
            <span class="about-label">更新渠道</span>
            <span class="about-value">{{ providerText }}</span>
          </div>
        </div>

        <div v-if="statusMessage" class="about-status">{{ statusMessage }}</div>
        <div v-if="errorMessage" class="about-error">{{ errorMessage }}</div>
      </div>

      <div class="about-footer">
        <NButton :disabled="checking" @click="handleShowWelcome">查看使用说明</NButton>
        <div class="about-actions">
          <NButton :disabled="checking" @click="handleClose">关闭</NButton>
          <NButton type="primary" :loading="checking" @click="handleCheckUpdate">检查更新</NButton>
        </div>
      </div>
    </div>
  </NModal>
</template>

<style scoped>
.about-dialog {
  width: 440px;
  max-width: calc(100vw - 40px);
  overflow: hidden;
  background: #ffffff;
  border: 1px solid #dbe3ee;
  border-radius: 10px;
  box-shadow: 0 20px 60px rgba(15, 23, 42, 0.28);
}

.about-header {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 22px 26px 18px;
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
}

.about-icon {
  flex: 0 0 56px;
  width: 56px;
  height: 56px;
  object-fit: contain;
  filter: drop-shadow(0 4px 10px rgba(15, 23, 42, 0.18));
}

.about-heading {
  min-width: 0;
}

.about-eyebrow {
  color: #2563eb;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.12em;
}

.about-title {
  margin: 4px 0 0;
  color: #0f172a;
  font-size: 20px;
  font-weight: 700;
  line-height: 1.3;
}

.about-subtitle {
  margin: 4px 0 0;
  color: #64748b;
  font-size: 12px;
  line-height: 1.45;
}

.about-body {
  padding: 18px 26px;
}

.about-rows {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.about-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
}

.about-label {
  color: #64748b;
  font-size: 12px;
}

.about-value {
  color: #0f172a;
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.about-status {
  margin-top: 12px;
  padding: 9px 11px;
  color: #166534;
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
  border-radius: 6px;
  font-size: 12px;
  line-height: 1.5;
}

.about-error {
  margin-top: 12px;
  padding: 9px 11px;
  color: #b91c1c;
  background: #fef2f2;
  border: 1px solid #fecaca;
  border-radius: 6px;
  font-size: 12px;
  line-height: 1.5;
  word-break: break-word;
}

.about-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 26px;
  background: #f8fafc;
  border-top: 1px solid #e2e8f0;
}

.about-actions {
  display: flex;
  gap: 8px;
}

.about-actions .n-button {
  min-width: 80px;
}
</style>
