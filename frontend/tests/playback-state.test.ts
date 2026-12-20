import test from 'node:test'
import assert from 'node:assert/strict'
import { ref } from 'vue'
import type { CalculateResult, ToolStep } from '../src/types/cam'
import { usePlayback } from '../src/composables/usePlayback.ts'

globalThis.requestAnimationFrame = () => 1
globalThis.cancelAnimationFrame = () => {}

function makeStep(overrides: Partial<ToolStep>): ToolStep {
  return {
    index: 0,
    lineNumber: 1,
    layerIndex: 0,
    moveType: 'G00',
    phase: 'approach',
    fromZ: 0,
    fromX: 0,
    toZ: 0,
    toX: 0,
    gcodeLine: 'G00 X0.000',
    ...overrides,
  }
}

function makeSteps(): ToolStep[] {
  return [
    makeStep({ index: 0, lineNumber: 1, toZ: 0, toX: 12, gcodeLine: 'G00 X12.000' }),
    makeStep({ index: 1, lineNumber: 2, layerIndex: 1, fromX: 12, toZ: 12, toX: 12, gcodeLine: 'G00 Z12.000' }),
    makeStep({ index: 2, lineNumber: 3, layerIndex: 1, moveType: 'G01', phase: 'plunge_mid', fromZ: 12, fromX: 12, toZ: 12, toX: -38, gcodeLine: 'G01 X-38.000 F0.1' }),
    makeStep({ index: 3, lineNumber: 4, layerIndex: 1, phase: 'retract', fromZ: 12, fromX: -38, toZ: 12, toX: 12, gcodeLine: 'G00 X12.000' }),
  ]
}

function setup(): {
  playback: ReturnType<typeof usePlayback>
  result: ReturnType<typeof ref<CalculateResult | null>>
} {
  const steps = makeSteps()
  const result = ref<CalculateResult | null>({
    valid: true,
    issues: [],
    layers: [],
    steps,
    gcodeLines: steps.map((step) => step.gcodeLine),
    gcodeText: steps.map((step) => step.gcodeLine).join('\n'),
    totalCuts: 1,
    layerCount: 1,
    truncated: false,
  } as unknown as CalculateResult)
  return { playback: usePlayback(result), result }
}

const HEADER_LINES = ['T0101', 'G99', 'G00 Y0.25', 'M03 S180', 'M08']
const FOOTER_LINES = ['M05', 'M09', 'M30']

function setupWithProgramBlocks(): {
  playback: ReturnType<typeof usePlayback>
  gcodeLines: string[]
} {
  const steps = makeSteps().map((step, index) => ({ ...step, lineNumber: HEADER_LINES.length + index + 1 }))
  const gcodeLines = [...HEADER_LINES, ...steps.map((step) => step.gcodeLine), ...FOOTER_LINES]
  const result = ref<CalculateResult | null>({
    valid: true,
    issues: [],
    layers: [],
    steps,
    gcodeLines,
    gcodeText: gcodeLines.join('\n'),
    totalCuts: 1,
    layerCount: 1,
    truncated: false,
  } as unknown as CalculateResult)
  return { playback: usePlayback(result), gcodeLines }
}

test('advance progresses within a step and across steps while playing', () => {
  const { playback } = setup()
  playback.togglePlay()
  assert.equal(playback.isPlaying.value, true)

  playback.advance(25)
  assert.equal(playback.activeStepIndex.value, 0)
  assert.ok(Math.abs(playback.segmentProgress.value - 0.5) < 1e-9)

  playback.advance(30)
  assert.equal(playback.activeStepIndex.value, 1)
  assert.ok(Math.abs(playback.segmentProgress.value - 0.05) < 1e-9)
})

test('togglePlay pauses and advance does nothing while paused', () => {
  const { playback } = setup()
  playback.togglePlay()
  playback.advance(10)
  playback.togglePlay()
  assert.equal(playback.isPlaying.value, false)

  const index = playback.activeStepIndex.value
  const progress = playback.segmentProgress.value
  playback.advance(500)
  assert.equal(playback.activeStepIndex.value, index)
  assert.equal(playback.segmentProgress.value, progress)
})

test('reaching the end stops playback and togglePlay replays from the start', () => {
  const { playback } = setup()
  playback.togglePlay()
  playback.advance(5000)

  assert.equal(playback.isPlaying.value, false)
  assert.equal(playback.activeStepIndex.value, 3)
  assert.equal(playback.segmentProgress.value, 1)

  playback.togglePlay()
  assert.equal(playback.isPlaying.value, true)
  assert.equal(playback.activeStepIndex.value, 0)
  assert.equal(playback.segmentProgress.value, 0)
})

test('nextStep and prevStep step through and clamp at both ends', () => {
  const { playback } = setup()

  playback.nextStep()
  assert.equal(playback.activeStepIndex.value, 1)
  assert.equal(playback.segmentProgress.value, 1)
  playback.nextStep()
  assert.equal(playback.activeStepIndex.value, 2)
  playback.nextStep()
  playback.nextStep()
  assert.equal(playback.activeStepIndex.value, 3)

  playback.prevStep()
  assert.equal(playback.activeStepIndex.value, 2)
  assert.equal(playback.segmentProgress.value, 1)
  playback.prevStep()
  playback.prevStep()
  playback.prevStep()
  assert.equal(playback.activeStepIndex.value, 0)
  assert.equal(playback.segmentProgress.value, 1)
})

test('seekToStep halts playback, rounds and clamps the target', () => {
  const { playback } = setup()
  playback.togglePlay()
  playback.seekToStep(1.6)
  assert.equal(playback.isPlaying.value, false)
  assert.equal(playback.activeStepIndex.value, 2)
  assert.equal(playback.segmentProgress.value, 1)

  playback.seekToStep(-5)
  assert.equal(playback.activeStepIndex.value, 0)
  playback.seekToStep(99)
  assert.equal(playback.activeStepIndex.value, 3)
})

test('jumpToLine finds exact and nearest preceding lines and halts playback', () => {
  const { playback } = setup()
  playback.togglePlay()
  playback.jumpToLine(3)
  assert.equal(playback.isPlaying.value, false)
  assert.equal(playback.activeStepIndex.value, 2)
  assert.equal(playback.segmentProgress.value, 1)

  playback.jumpToLine(2.5)
  assert.equal(playback.activeStepIndex.value, 1)
  playback.jumpToLine(999)
  assert.equal(playback.activeStepIndex.value, 3)
  playback.jumpToLine(0)
  assert.equal(playback.activeStepIndex.value, 0)
})

test('jumpToLine maps a motion line to its own step through the header offset', () => {
  const { playback } = setupWithProgramBlocks()

  playback.jumpToLine(6)
  assert.equal(playback.activeStepIndex.value, 0)
  assert.equal(playback.currentLineNumber.value, 6)

  playback.jumpToLine(8)
  assert.equal(playback.activeStepIndex.value, 2)
  assert.equal(playback.currentLineNumber.value, 8)

  playback.jumpToLine(9)
  assert.equal(playback.activeStepIndex.value, 3)
  assert.equal(playback.currentLineNumber.value, 9)
})

test('jumpToLine sends header lines to the first step and footer lines to the last step', () => {
  const { playback, gcodeLines } = setupWithProgramBlocks()
  assert.equal(gcodeLines.length, 12)

  playback.jumpToLine(9)
  playback.jumpToLine(1)
  assert.equal(playback.activeStepIndex.value, 0)
  assert.equal(playback.segmentProgress.value, 1)
  playback.jumpToLine(5)
  assert.equal(playback.activeStepIndex.value, 0)
  playback.jumpToLine(0)
  assert.equal(playback.activeStepIndex.value, 0)

  playback.jumpToLine(10)
  assert.equal(playback.activeStepIndex.value, 3)
  playback.jumpToLine(12)
  assert.equal(playback.activeStepIndex.value, 3)
})

test('the highlighted line always points at a motion line, never at a header or footer line', () => {
  const { playback, gcodeLines } = setupWithProgramBlocks()

  for (const clicked of [1, 5, 6, 7, 8, 9, 10, 12]) {
    playback.jumpToLine(clicked)
    const current = playback.currentLineNumber.value
    assert.ok(current !== null, `line ${clicked} left no highlighted line`)
    assert.ok(current >= 6 && current <= 9, `line ${clicked} highlighted ${current}`)
    assert.match(gcodeLines[current - 1] ?? '', /^G0[01]/)
  }
})
