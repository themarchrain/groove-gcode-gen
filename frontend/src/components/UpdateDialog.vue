<script setup lang="ts">
import { ref, watch } from 'vue'
import { NButton, NCheckbox, NModal, useMessage } from 'naive-ui'
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
import {
  CheckForUpdates,
  GetSkippedUpdateVersion,
  SkipUpdateVersion,
} from '../../wailsjs/go/main/App'
import type { update } from '../../wailsjs/go/models'

const props = defineProps<{
  enabled: boolean
}>()

const message = useMessage()
const show = ref(false)
const info = ref<update.Info | null>(null)
const skipVersion = ref(false)
let checked = false

function hasWailsBridge(): boolean {
  return Boolean((window as unknown as { go?: unknown }).go)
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
  await persistSkipIfNeeded()
  show.value = false
}

async function handleDownload() {
  const target = info.value
  if (!target) {
    return
  }
  const url = target.downloadUrl || target.releaseUrl
  if (!url) {
    message.error('未找到可用的下载地址，请前往发布页面查看。')
    return
  }
  await persistSkipIfNeeded()
  try {
    BrowserOpenURL(url)
  } catch {
    window.open(url, '_blank', 'noopener')
  }
  show.value = false
}

watch(
  () => props.enabled,
  (enabled) => {
    if (enabled) {
      void runCheck()
    }
  },
  { immediate: true },
)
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
        <div v-if="info.releaseName" class="release-name">{{ info.releaseName }}</div>
        <div class="release-notes">
          <template v-if="info.releaseNotes">{{ info.releaseNotes }}</template>
          <span v-else class="release-notes-empty">该版本未提供更新说明。</span>
        </div>
      </div>

      <div class="update-footer">
        <NCheckbox v-model:checked="skipVersion">跳过此版本</NCheckbox>
        <div class="update-actions">
          <NButton @click="handleLater">稍后再说</NButton>
          <NButton type="primary" @click="handleDownload">下载安装包</NButton>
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

.update-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 26px;
  background: #f8fafc;
  border-top: 1px solid #e2e8f0;
}

.update-footer :deep(.n-checkbox__label) {
  color: #475569;
  font-size: 12px;
}

.update-actions {
  display: flex;
  gap: 8px;
}

.update-actions .n-button {
  min-width: 88px;
}
</style>
