import test from 'node:test'
import assert from 'node:assert/strict'
import {
  NUMERIC_FIELD_KEYS,
  createDefaultParams,
  createTestCaseParams,
  normalizeLoadedParams,
} from '../src/types/cam.ts'

test('default params use the D1/D2/L1~L4 keys with the documented values', () => {
  assert.deepEqual(createDefaultParams(), {
    d1: '50',
    d2: '30',
    l1: '4',
    l2: '48',
    l3: '8',
    l4: '42',
    w: '4',
    layerDepth: '1',
    stepOver: '3',
    allowance: '0.5',
    feed: '0.1',
    zStart: '3.0',
    allowanceMode: 'horizontal',
    safeRetract: true,
  })
})

test('TC-01 params carry the standard example values', () => {
  const params = createTestCaseParams()

  assert.equal(params.d1, '50.5')
  assert.equal(params.d2, '27')
  assert.equal(params.l1, '3.2')
  assert.equal(params.l2, '70.8')
  assert.equal(params.l3, '6')
  assert.equal(params.l4, '68')
  assert.equal(params.w, '4')
  assert.equal(params.allowance, '0.4')
})

test('NUMERIC_FIELD_KEYS lists the twelve numeric keys in form order', () => {
  assert.deepEqual(NUMERIC_FIELD_KEYS, [
    'd1',
    'd2',
    'l1',
    'l2',
    'l3',
    'l4',
    'w',
    'layerDepth',
    'stepOver',
    'allowance',
    'feed',
    'zStart',
  ])
})

test('normalizeLoadedParams reads renamed keys and ignores legacy keys', () => {
  const params = normalizeLoadedParams({
    d1: '51.2',
    dMajor: '9',
    l3: '9',
    n1: '1',
    feed: '0.2',
    safeRetract: false,
  } as unknown as Record<string, unknown>)

  assert.equal(params.d1, '51.2')
  assert.equal(params.l3, '9')
  assert.equal(params.feed, '0.2')
  assert.equal(params.safeRetract, false)
  assert.equal(params.d2, '30')
})

test('normalizeLoadedParams falls back to defaults for missing input', () => {
  assert.deepEqual(normalizeLoadedParams(null), createDefaultParams())
  assert.deepEqual(normalizeLoadedParams(undefined), createDefaultParams())
  assert.deepEqual(normalizeLoadedParams({}), createDefaultParams())
})
