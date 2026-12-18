import test from 'node:test'
import assert from 'node:assert/strict'
import type { ToolStep } from '../src/types/cam'
import * as playback from '../src/composables/usePlayback.ts'

const resolvePlaybackCoordinates = (playback as typeof playback & {
  resolvePlaybackCoordinates?: (
    step: ToolStep | null | undefined,
    progress: number,
  ) => { z: number; x: number } | null
}).resolvePlaybackCoordinates

const isOriginApproachStep = (playback as typeof playback & {
  isOriginApproachStep?: (step: ToolStep | null | undefined) => boolean
}).isOriginApproachStep

function makeStep(overrides: Partial<ToolStep> = {}): ToolStep {
  return {
    index: 0,
    lineNumber: 1,
    layerIndex: 0,
    moveType: 'G00',
    phase: 'approach',
    fromZ: 0,
    fromX: 0,
    toZ: 3,
    toX: 52.5,
    gcodeLine: 'G00 X52.500 Z3.000',
    ...overrides,
  }
}

test('origin approach step is identified only when it starts at (0, 0)', () => {
  assert.equal(typeof isOriginApproachStep, 'function', 'isOriginApproachStep should be exported')
  const identify = isOriginApproachStep!
  assert.equal(identify(makeStep()), true)
  assert.equal(identify(makeStep({ index: 1 })), false)
  assert.equal(identify(makeStep({ phase: 'plunge_mid' })), false)
  assert.equal(identify(makeStep({ fromX: 30 })), false)
  assert.equal(identify(null), false)
})

test('initial standby position resolves the origin approach step to its safe start', () => {
  assert.equal(
    typeof resolvePlaybackCoordinates,
    'function',
    'resolvePlaybackCoordinates should be exported',
  )
  const resolve = resolvePlaybackCoordinates!
  const step = makeStep()
  assert.deepEqual(resolve(step, 0), { z: 3, x: 52.5 })
  assert.deepEqual(resolve(step, 0.5), { z: 3, x: 52.5 })
})

test('regular steps interpolate from their actual start position', () => {
  const resolve = resolvePlaybackCoordinates!
  const step = makeStep({
    index: 1,
    lineNumber: 2,
    layerIndex: 1,
    phase: 'plunge_mid',
    moveType: 'G01',
    fromZ: 3,
    fromX: 52.5,
    toZ: -39,
    toX: 49.5,
    gcodeLine: 'G01 X49.500 Z-39.000 F0.1',
  })
  assert.deepEqual(resolve(step, 0), { z: 3, x: 52.5 })
  assert.deepEqual(resolve(step, 0.5), { z: -18, x: 51 })
  assert.deepEqual(resolve(step, 1), { z: -39, x: 49.5 })
  assert.equal(resolve(null, 0), null)
})
