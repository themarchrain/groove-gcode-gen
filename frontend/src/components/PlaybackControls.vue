<script setup lang="ts">
import { computed } from 'vue'
import {
  NButton,
  NButtonGroup,
  NConfigProvider,
  NIcon,
  NSelect,
  NSlider,
  darkTheme,
  type GlobalThemeOverrides,
  type SelectOption,
} from 'naive-ui'
import {
  LocateOutline,
  PauseOutline,
  PlayBackOutline,
  PlayForwardOutline,
  PlayOutline,
  RefreshOutline,
} from '@vicons/ionicons5'
import { PLAYBACK_SPEEDS, type ViewportMode } from '../composables/usePlayback'

const props = withDefaults(
  defineProps<{
    isPlaying: boolean
    activeStepIndex: number
    totalSteps: number
    speedMultiplier: number
    viewportMode: ViewportMode
    disabled?: boolean
  }>(),
  {
    disabled: false,
  },
)

const emit = defineEmits<{
  (e: 'toggle-play'): void
  (e: 'replay'): void
  (e: 'prev-step'): void
  (e: 'next-step'): void
  (e: 'seek-step', stepIndex: number): void
  (e: 'update:speed-multiplier', value: number): void
  (e: 'update:viewport-mode', mode: ViewportMode): void
  (e: 'reset-view'): void
}>()

const playbackThemeOverrides: GlobalThemeOverrides = {
  common: {
    primaryColor: '#22D3EE',
    primaryColorHover: '#67E8F9',
    primaryColorPressed: '#06B6D4',
    primaryColorSuppl: '#22D3EE',
  },
}

const speedOptions: SelectOption[] = PLAYBACK_SPEEDS.map((speed) => ({
  label: `${speed}×`,
  value: speed,
}))

const playbackDisabled = computed(() => props.disabled || props.totalSteps <= 0)
const sliderMax = computed(() => Math.max(props.totalSteps - 1, 0))
const sliderValue = computed(() => {
  if (props.totalSteps <= 0) {
    return 0
  }
  return Math.min(Math.max(props.activeStepIndex, 0), sliderMax.value)
})
const displayStep = computed(() => {
  if (props.totalSteps <= 0) {
    return 0
  }
  return Math.min(props.activeStepIndex + 1, props.totalSteps)
})

function handleSliderUpdate(value: number | number[]) {
  if (playbackDisabled.value) {
    return
  }
  const numeric = Array.isArray(value) ? value[0] : value
  if (typeof numeric === 'number' && Number.isFinite(numeric)) {
    emit('seek-step', Math.round(numeric))
  }
}

function handleSpeedUpdate(value: number | string | null) {
  const numeric = typeof value === 'number' ? value : Number(value)
  if (Number.isFinite(numeric)) {
    emit('update:speed-multiplier', numeric)
  }
}

function toggleViewport(mode: ViewportMode) {
  if (props.viewportMode !== mode) {
    emit('update:viewport-mode', mode)
  }
}
</script>

<template>
  <div class="playback-bar" aria-label="播放控制条">
    <NConfigProvider :theme="darkTheme" :theme-overrides="playbackThemeOverrides">
      <div class="playback-inner" :class="{ 'is-disabled': playbackDisabled }">
        <div class="transport-group">
          <NButton
            size="small"
            quaternary
            circle
            :disabled="playbackDisabled"
            aria-label="上一步"
            title="上一步（定位至目标步终点）"
            @click="emit('prev-step')"
          >
            <template #icon>
              <NIcon><PlayBackOutline /></NIcon>
            </template>
          </NButton>

          <NButton
            size="small"
            type="primary"
            circle
            :disabled="playbackDisabled"
            :aria-label="isPlaying ? '暂停' : '播放'"
            :title="isPlaying ? '暂停' : '播放'"
            @click="emit('toggle-play')"
          >
            <template #icon>
              <NIcon>
                <PauseOutline v-if="isPlaying" />
                <PlayOutline v-else />
              </NIcon>
            </template>
          </NButton>

          <NButton
            size="small"
            quaternary
            circle
            :disabled="playbackDisabled"
            aria-label="下一步"
            title="下一步（定位至目标步终点）"
            @click="emit('next-step')"
          >
            <template #icon>
              <NIcon><PlayForwardOutline /></NIcon>
            </template>
          </NButton>

          <NButton
            size="small"
            quaternary
            circle
            :disabled="playbackDisabled"
            aria-label="重播"
            title="从头重播"
            @click="emit('replay')"
          >
            <template #icon>
              <NIcon><RefreshOutline /></NIcon>
            </template>
          </NButton>
        </div>

        <NSlider
          class="timeline-slider"
          :value="sliderValue"
          :min="0"
          :max="sliderMax"
          :step="1"
          :disabled="playbackDisabled"
          :tooltip="false"
          @update:value="handleSliderUpdate"
        />

        <span
          class="step-readout tabular-nums"
          :title="playbackDisabled ? '暂无有效刀路' : '当前步 / 总步数'"
        >
          {{ displayStep }} / {{ totalSteps }}
        </span>

        <NSelect
          class="speed-select"
          size="small"
          :value="speedMultiplier"
          :options="speedOptions"
          :disabled="playbackDisabled"
          :consistent-menu-width="false"
          aria-label="播放倍速"
          title="播放倍速"
          @update:value="handleSpeedUpdate"
        />

        <NButtonGroup class="viewport-toggle" size="small">
          <NButton
            :type="viewportMode === 'groove' ? 'primary' : 'default'"
            :secondary="viewportMode !== 'groove'"
            @click="toggleViewport('groove')"
          >
            槽区特写
          </NButton>
          <NButton
            :type="viewportMode === 'all' ? 'primary' : 'default'"
            :secondary="viewportMode !== 'all'"
            @click="toggleViewport('all')"
          >
            全程视图
          </NButton>
        </NButtonGroup>

        <NButton
          size="small"
          secondary
          class="reset-view-button"
          aria-label="复位视角"
          title="复位视角（也可双击画布）"
          @click="emit('reset-view')"
        >
          <template #icon>
            <NIcon><LocateOutline /></NIcon>
          </template>
          复位视角
        </NButton>
      </div>
    </NConfigProvider>
  </div>
</template>

<style scoped>
.playback-bar {
  flex: 0 0 46px;
  height: 46px;
  overflow: hidden;
  background: #0f172a;
  border-top: 1px solid rgba(148, 163, 184, 0.16);
}

.playback-inner {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  height: 46px;
  padding: 0 10px;
}

.transport-group {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 3px;
}

.transport-group :deep(.n-button) {
  --n-height: 26px !important;
  --n-width: 26px !important;
}

.timeline-slider {
  flex: 1 1 160px;
  min-width: 80px;
}

.step-readout {
  flex: 0 0 auto;
  min-width: 68px;
  color: #94a3b8;
  font-family: var(--font-mono);
  font-size: 11px;
  text-align: right;
  white-space: nowrap;
}

.speed-select {
  flex: 0 0 78px;
  width: 78px;
}

.viewport-toggle {
  flex: 0 0 auto;
}

.viewport-toggle :deep(.n-button) {
  --n-height: 26px !important;
  font-size: 12px;
}

.reset-view-button {
  flex: 0 0 auto;
}

.reset-view-button :deep(.n-button__content),
.playback-inner :deep(.n-button) {
  font-size: 12px;
}

.playback-inner :deep(.n-button) {
  --n-height: 26px !important;
}

.playback-inner.is-disabled .step-readout {
  color: #64748b;
}
</style>
