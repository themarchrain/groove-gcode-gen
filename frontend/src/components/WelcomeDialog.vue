<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { NButton, NCheckbox, NIcon, NModal, useMessage } from 'naive-ui'
import {
  ConstructOutline,
  InformationCircleOutline,
  PlayOutline,
  ShieldCheckmarkOutline,
} from '@vicons/ionicons5'
import {
  DismissWelcome,
  GetAppVersion,
  ShouldShowWelcome,
} from '../../wailsjs/go/main/App'
import appIcon from '../assets/app-icon.png'

const emit = defineEmits<{
  (e: 'resolved'): void
}>()

const message = useMessage()
const show = ref(false)
const dontShowAgain = ref(false)
const version = ref('')
let resolved = false

function hasWailsBridge(): boolean {
  return Boolean((window as unknown as { go?: unknown }).go)
}

function emitResolved() {
  if (resolved) {
    return
  }
  resolved = true
  emit('resolved')
}

async function handleStart() {
  if (dontShowAgain.value && hasWailsBridge()) {
    try {
      await DismissWelcome()
    } catch {
      message.error('保存启动偏好失败，下次启动仍会显示本说明。')
    }
  }
  show.value = false
}

function open() {
  dontShowAgain.value = false
  show.value = true
}

defineExpose({ open })

onMounted(async () => {
  if (!hasWailsBridge()) {
    show.value = true
    return
  }
  GetAppVersion()
    .then((value) => {
      version.value = value
    })
    .catch(() => {})
  try {
    show.value = await ShouldShowWelcome()
  } catch {
    show.value = true
  }
  if (!show.value) {
    emitResolved()
  }
})
</script>

<template>
  <NModal
    v-model:show="show"
    :mask-closable="false"
    :close-on-esc="false"
    :closable="false"
    transform-origin="center"
    @after-leave="emitResolved"
  >
    <div class="welcome-dialog" role="dialog" aria-modal="true" aria-labelledby="welcome-title">
      <div class="welcome-hero">
        <div class="hero-grid" aria-hidden="true" />
        <img :src="appIcon" class="welcome-icon" alt="" draggable="false" />
        <div class="hero-copy">
          <div class="hero-eyebrow">欢迎使用</div>
          <h2 id="welcome-title" class="hero-title">外圆倒梯形细腰槽粗加工 G 代码生成工具</h2>
          <p class="hero-subtitle">{{ version ? `GrooveCode · v${version}` : 'GrooveCode' }}</p>
        </div>
      </div>

      <div class="welcome-body">
        <p class="welcome-lead">
          输入零件几何（槽底可选圆角 R1 / R2）、切槽刀与切削参数，自动规划分层扩切刀路，生成带可编辑程序头尾的 FANUC G00 / G01 粗加工程序。
        </p>

        <div class="feature-list">
          <div class="feature-item">
            <span class="feature-icon">
              <NIcon size="16"><ConstructOutline /></NIcon>
            </span>
            <div class="feature-copy">
              <div class="feature-title">参数化刀路规划</div>
              <div class="feature-desc">
                根据几何与切削参数自动分层、中点下切并向左右扩切，支持槽底圆角 R1 / R2 的防过切余量边界，输出精确的 G00 / G01 指令。
              </div>
            </div>
          </div>
          <div class="feature-item">
            <span class="feature-icon">
              <NIcon size="16"><PlayOutline /></NIcon>
            </span>
            <div class="feature-copy">
              <div class="feature-title">刀路仿真与代码联动</div>
              <div class="feature-desc">
                播放或单步查看刀具轨迹，点击走刀指令或程序头尾行即可定位到对应刀位。
              </div>
            </div>
          </div>
          <div class="feature-item">
            <span class="feature-icon">
              <NIcon size="16"><ShieldCheckmarkOutline /></NIcon>
            </span>
            <div class="feature-copy">
              <div class="feature-title">安全校验与保护</div>
              <div class="feature-desc">
                实时校验参数合法性，SafeRetract 开启时自动抬高抬刀高度，降低横移撞刀风险。
              </div>
            </div>
          </div>
        </div>

        <div class="welcome-tip">
          <NIcon size="14"><InformationCircleOutline /></NIcon>
          <span>首次使用可点击顶栏「载入测试算例」，再点击「计算并生成 G 代码」查看完整效果。</span>
        </div>
      </div>

      <div class="welcome-footer">
        <NCheckbox v-model:checked="dontShowAgain">不再弹出</NCheckbox>
        <NButton type="primary" @click="handleStart">开始使用</NButton>
      </div>
    </div>
  </NModal>
</template>

<style scoped>
.welcome-dialog {
  width: 600px;
  max-width: calc(100vw - 40px);
  overflow: hidden;
  background: #ffffff;
  border: 1px solid #dbe3ee;
  border-radius: 10px;
  box-shadow: 0 20px 60px rgba(15, 23, 42, 0.28);
}

.welcome-hero {
  position: relative;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 22px 26px 20px;
  overflow: hidden;
  background: #0b1120;
}

.hero-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(56, 189, 248, 0.08) 1px, transparent 1px),
    linear-gradient(90deg, rgba(56, 189, 248, 0.08) 1px, transparent 1px),
    radial-gradient(circle at 18% 20%, rgba(37, 99, 235, 0.35), transparent 55%);
  background-size: 24px 24px, 24px 24px, auto;
  pointer-events: none;
}

.welcome-icon {
  position: relative;
  display: block;
  flex: 0 0 62px;
  width: 62px;
  height: 62px;
  object-fit: contain;
  filter: drop-shadow(0 8px 16px rgba(0, 0, 0, 0.4));
}

.hero-copy {
  position: relative;
  min-width: 0;
}

.hero-eyebrow {
  color: #22d3ee;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.12em;
}

.hero-title {
  margin: 4px 0 0;
  color: #f8fafc;
  font-size: 22px;
  font-weight: 700;
  line-height: 1.3;
  letter-spacing: 0.01em;
}

.hero-subtitle {
  margin: 5px 0 0;
  color: #94a3b8;
  font-size: 12px;
  line-height: 1.4;
  letter-spacing: 0.02em;
}

.welcome-body {
  padding: 20px 26px 18px;
}

.welcome-lead {
  margin: 0 0 16px;
  color: #334155;
  font-size: 13px;
  line-height: 1.65;
}

.feature-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.feature-item {
  display: flex;
  align-items: flex-start;
  gap: 11px;
}

.feature-icon {
  display: inline-flex;
  flex: 0 0 30px;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  color: #2563eb;
  background: #eff6ff;
  border: 1px solid #dbeafe;
  border-radius: 8px;
}

.feature-copy {
  min-width: 0;
}

.feature-title {
  color: #0f172a;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.35;
}

.feature-desc {
  margin-top: 2px;
  color: #64748b;
  font-size: 12px;
  line-height: 1.55;
}

.welcome-tip {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin-top: 16px;
  padding: 9px 11px;
  color: #475569;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  font-size: 12px;
  line-height: 1.5;
}

.welcome-tip .n-icon {
  flex: 0 0 auto;
  margin-top: 1px;
  color: #2563eb;
}

.welcome-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 26px;
  background: #f8fafc;
  border-top: 1px solid #e2e8f0;
}

.welcome-footer :deep(.n-checkbox) {
  align-items: center;
}

.welcome-footer :deep(.n-checkbox .n-checkbox-box-wrapper) {
  height: var(--n-size);
}

.welcome-footer :deep(.n-checkbox__label) {
  padding-top: 0;
  padding-bottom: 0;
  color: #475569;
  font-size: 12px;
  line-height: 1;
}

.welcome-footer .n-button {
  min-width: 96px;
}

@media (max-width: 640px) {
  .welcome-hero {
    gap: 12px;
    padding: 18px 18px 16px;
  }

  .welcome-icon {
    flex-basis: 52px;
    width: 52px;
    height: 52px;
  }

  .hero-title {
    font-size: 19px;
  }

  .welcome-body {
    padding: 16px 18px;
  }

  .welcome-footer {
    padding: 12px 18px;
  }
}
</style>
