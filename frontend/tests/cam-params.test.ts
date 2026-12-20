import test from 'node:test'
import assert from 'node:assert/strict'
import {
  DEFAULT_PROGRAM_FOOTER,
  DEFAULT_PROGRAM_HEADER,
  NUMERIC_FIELD_KEYS,
  createDefaultParams,
  createTestCaseParams,
  normalizeLoadedParams,
} from '../src/types/cam.ts'

const DEFAULT_HEADER = 'T0101\nG99\nG00 Y0.25\nM03 S180\nM08'
const DEFAULT_FOOTER = 'M05\nM09\nM30'

test('default header and footer match the documented lines', () => {
  assert.equal(DEFAULT_PROGRAM_HEADER, DEFAULT_HEADER)
  assert.equal(DEFAULT_PROGRAM_FOOTER, DEFAULT_FOOTER)
  assert.equal(DEFAULT_PROGRAM_HEADER.split('\n').length, 5)
  assert.equal(DEFAULT_PROGRAM_FOOTER.split('\n').length, 3)
})

test('default params use the D1/D2/L1~L4/R1/R2 keys with the documented values', () => {
  assert.deepEqual(createDefaultParams(), {
    d1: '50',
    d2: '30',
    l1: '4',
    l2: '48',
    l3: '8',
    l4: '42',
    r1: '0',
    r2: '0',
    w: '4',
    layerDepth: '1',
    stepOver: '3',
    allowance: '0.5',
    feed: '0.1',
    zStart: '3.0',
    allowanceMode: 'horizontal',
    safeRetract: true,
    programHeader: DEFAULT_HEADER,
    programFooter: DEFAULT_FOOTER,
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
  assert.equal(params.r1, '0')
  assert.equal(params.r2, '0')
  assert.equal(params.w, '4')
  assert.equal(params.allowance, '0.4')
  assert.equal(params.programHeader, DEFAULT_HEADER)
  assert.equal(params.programFooter, DEFAULT_FOOTER)
})

test('NUMERIC_FIELD_KEYS lists the fourteen numeric keys in form order', () => {
  assert.deepEqual(NUMERIC_FIELD_KEYS, [
    'd1',
    'd2',
    'l1',
    'l2',
    'l3',
    'l4',
    'r1',
    'r2',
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

test('normalizeLoadedParams reads fillet radii and falls back to zero for missing ones', () => {
  const edited = normalizeLoadedParams({ r1: '3.5', r2: '' } as unknown as Record<string, unknown>)
  assert.equal(edited.r1, '3.5')
  assert.equal(edited.r2, '')

  const missing = normalizeLoadedParams({ d1: '51.2' } as unknown as Record<string, unknown>)
  assert.equal(missing.r1, '0')
  assert.equal(missing.r2, '0')
})

test('normalizeLoadedParams falls back to defaults for missing input', () => {
  assert.deepEqual(normalizeLoadedParams(null), createDefaultParams())
  assert.deepEqual(normalizeLoadedParams(undefined), createDefaultParams())
  assert.deepEqual(normalizeLoadedParams({}), createDefaultParams())
})

test('normalizeLoadedParams reads edited program blocks and keeps defaults for missing ones', () => {
  const edited = normalizeLoadedParams({
    programHeader: 'T0101\nG99',
    programFooter: '',
  } as unknown as Record<string, unknown>)
  assert.equal(edited.programHeader, 'T0101\nG99')
  assert.equal(edited.programFooter, '')

  const partial = normalizeLoadedParams({
    programHeader: '(ROUGH)',
    programFooter: 7,
  } as unknown as Record<string, unknown>)
  assert.equal(partial.programHeader, '(ROUGH)')
  assert.equal(partial.programFooter, DEFAULT_FOOTER)
})
