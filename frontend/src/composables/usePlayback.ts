import { computed, getCurrentInstance, onBeforeUnmount, ref, watch, type Ref } from 'vue'
import type { CalculateResult, ToolStep } from '../types/cam'

export const PLAYBACK_SPEEDS = [0.5, 1, 2, 5, 10] as const
export type PlaybackSpeed = (typeof PLAYBACK_SPEEDS)[number]
export type ViewportMode = 'groove' | 'all'

const G00_SPEED_MM_PER_SEC = 120
const G01_SPEED_MM_PER_SEC = 25
const MIN_STEP_VISUAL_MS = 40
const MAX_FRAME_DELTA_MS = 250

function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), max)
}

function stepLength(step: ToolStep): number {
  const dz = step.toZ - step.fromZ
  const dr = (step.toX - step.fromX) / 2
  return Math.hypot(dz, dr)
}

function stepDurationMs(step: ToolStep, speedMultiplier: number): number {
  const baseSpeed = step.moveType === 'G00' ? G00_SPEED_MM_PER_SEC : G01_SPEED_MM_PER_SEC
  const rawDuration = (stepLength(step) / baseSpeed) * 1000
  return Math.max(MIN_STEP_VISUAL_MS, rawDuration) / speedMultiplier
}

export function isOriginApproachStep(step: ToolStep | null | undefined): boolean {
  return Boolean(
    step &&
      step.index === 0 &&
      step.phase === 'approach' &&
      step.fromZ === 0 &&
      step.fromX === 0,
  )
}

export function resolvePlaybackCoordinates(
  step: ToolStep | null | undefined,
  progress: number,
): { z: number; x: number } | null {
  if (!step) {
    return null
  }
  if (isOriginApproachStep(step)) {
    return { z: step.toZ, x: step.toX }
  }
  const clamped = clamp(progress, 0, 1)
  return {
    z: step.fromZ + (step.toZ - step.fromZ) * clamped,
    x: step.fromX + (step.toX - step.fromX) * clamped,
  }
}

export function usePlayback(result: Ref<CalculateResult | null>) {
  const steps = computed<ToolStep[]>(() => {
    const value = result.value
    if (!value?.valid || !Array.isArray(value.steps)) {
      return []
    }
    return value.steps
  })

  const isPlaying = ref(false)
  const activeStepIndex = ref(0)
  const segmentProgress = ref(0)
  const speedMultiplier = ref<number>(1)
  const viewportMode = ref<ViewportMode>('groove')

  let rafId: number | null = null
  let lastTimestamp: number | null = null

  const totalSteps = computed(() => steps.value.length)

  const activeStep = computed<ToolStep | null>(() => {
    const list = steps.value
    if (list.length === 0) {
      return null
    }
    return list[clamp(activeStepIndex.value, 0, list.length - 1)] ?? null
  })

  const currentLineNumber = computed<number | null>(() => activeStep.value?.lineNumber ?? null)

  const currentPosition = computed(() =>
    resolvePlaybackCoordinates(activeStep.value, segmentProgress.value),
  )

  const currentZ = computed(() => currentPosition.value?.z ?? 0)

  const currentX = computed(() => currentPosition.value?.x ?? 0)

  function haltAnimation() {
    if (rafId !== null) {
      cancelAnimationFrame(rafId)
      rafId = null
    }
    lastTimestamp = null
    isPlaying.value = false
  }

  function advance(deltaMs: number) {
    const list = steps.value
    if (list.length === 0) {
      haltAnimation()
      return
    }

    let remaining = Math.max(0, deltaMs)
    while (isPlaying.value && remaining > 0 && activeStepIndex.value < list.length) {
      const step = list[activeStepIndex.value]
      if (!step) {
        haltAnimation()
        return
      }
      const duration = stepDurationMs(step, speedMultiplier.value)
      const leftMs = Math.max(0, (1 - segmentProgress.value) * duration)
      if (remaining >= leftMs) {
        remaining -= leftMs
        if (activeStepIndex.value >= list.length - 1) {
          segmentProgress.value = 1
          haltAnimation()
          return
        }
        activeStepIndex.value += 1
        segmentProgress.value = 0
      } else {
        segmentProgress.value = Math.min(1, segmentProgress.value + remaining / duration)
        remaining = 0
      }
    }
  }

  function tick(timestamp: number) {
    rafId = null
    if (!isPlaying.value) {
      return
    }
    const delta = lastTimestamp === null ? 0 : clamp(timestamp - lastTimestamp, 0, MAX_FRAME_DELTA_MS)
    lastTimestamp = timestamp
    advance(delta)
    if (isPlaying.value) {
      rafId = requestAnimationFrame(tick)
    }
  }

  function startAnimation() {
    if (isPlaying.value || steps.value.length === 0) {
      return
    }
    isPlaying.value = true
    lastTimestamp = performance.now()
    rafId = requestAnimationFrame(tick)
  }

  function resetPlayback() {
    haltAnimation()
    activeStepIndex.value = 0
    segmentProgress.value = 0
  }

  function togglePlay() {
    const list = steps.value
    if (list.length === 0) {
      resetPlayback()
      return
    }
    if (isPlaying.value) {
      haltAnimation()
      return
    }
    if (activeStepIndex.value >= list.length - 1 && segmentProgress.value >= 1 - 1e-6) {
      activeStepIndex.value = 0
      segmentProgress.value = 0
    } else if (activeStepIndex.value >= list.length) {
      activeStepIndex.value = 0
      segmentProgress.value = 0
    }
    startAnimation()
  }

  function replay() {
    const list = steps.value
    if (list.length === 0) {
      resetPlayback()
      return
    }
    haltAnimation()
    activeStepIndex.value = 0
    segmentProgress.value = 0
    startAnimation()
  }

  function nextStep() {
    haltAnimation()
    const list = steps.value
    if (list.length === 0) {
      resetPlayback()
      return
    }
    const current = clamp(activeStepIndex.value, 0, list.length - 1)
    activeStepIndex.value = Math.min(list.length - 1, current + 1)
    segmentProgress.value = 1
  }

  function prevStep() {
    haltAnimation()
    const list = steps.value
    if (list.length === 0) {
      resetPlayback()
      return
    }
    const current = clamp(activeStepIndex.value, 0, list.length - 1)
    activeStepIndex.value = Math.max(0, current - 1)
    segmentProgress.value = 1
  }

  function seekToStep(index: number) {
    haltAnimation()
    const list = steps.value
    if (list.length === 0) {
      resetPlayback()
      return
    }
    activeStepIndex.value = clamp(Math.round(index), 0, list.length - 1)
    segmentProgress.value = 1
  }

  function jumpToLine(lineNumber: number) {
    haltAnimation()
    const list = steps.value
    if (list.length === 0) {
      resetPlayback()
      return
    }
    let targetIndex = list.findIndex((step) => step.lineNumber === lineNumber)
    if (targetIndex < 0) {
      targetIndex = 0
      for (let i = 0; i < list.length; i++) {
        if ((list[i]?.lineNumber ?? 0) <= lineNumber) {
          targetIndex = i
        } else {
          break
        }
      }
    }
    activeStepIndex.value = targetIndex
    segmentProgress.value = 1
  }

  function setSpeed(value: number) {
    if (!Number.isFinite(value)) {
      return
    }
    if ((PLAYBACK_SPEEDS as readonly number[]).includes(value)) {
      speedMultiplier.value = value
    }
  }

  function setViewportMode(mode: ViewportMode) {
    if (mode === 'groove' || mode === 'all') {
      viewportMode.value = mode
    }
  }

  watch(
    () => result.value,
    () => {
      resetPlayback()
    },
    { flush: 'sync' },
  )

  if (getCurrentInstance()) {
    onBeforeUnmount(() => {
      haltAnimation()
    })
  }

  return {
    isPlaying,
    activeStepIndex,
    segmentProgress,
    speedMultiplier,
    viewportMode,
    steps,
    totalSteps,
    activeStep,
    currentLineNumber,
    currentZ,
    currentX,
    advance,
    togglePlay,
    replay,
    nextStep,
    prevStep,
    seekToStep,
    jumpToLine,
    setSpeed,
    setViewportMode,
    resetPlayback,
  }
}
