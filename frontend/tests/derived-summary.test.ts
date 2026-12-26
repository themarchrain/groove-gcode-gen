import test from 'node:test'
import assert from 'node:assert/strict'
import { createTestCaseParams, type GrooveParams } from '../src/types/cam.ts'
import { buildDerivedSummary } from '../src/utils/derivedSummary.ts'

function summaryValues(overrides: Partial<GrooveParams>): string[] {
  return buildDerivedSummary({ ...createTestCaseParams(), ...overrides }).map(
    (item) => item.value,
  )
}

test('buildDerivedSummary lists the six derived items in display order', () => {
  const items = buildDerivedSummary(createTestCaseParams())

  assert.deepEqual(
    items.map((item) => [item.key, item.label, item.formula, item.unit]),
    [
      ['mouthWidth', '槽口宽', 'L2-L1', 'mm'],
      ['bottomWidth', '槽底宽', 'L4-L3', 'mm'],
      ['sideDepth', '单边槽深', '', 'mm'],
      ['targetDiameter', '目标底径', 'D2+A', 'mm'],
      ['sideAllowance', '单边余量', 'A/2', 'mm'],
      ['layerCount', '预估层数', '', '层'],
    ],
  )
})

test('buildDerivedSummary computes the TC-01 standard example', () => {
  assert.deepEqual(summaryValues({}), [
    '67.6 mm',
    '62 mm',
    '11.75 mm',
    '27.4 mm',
    '0.2 mm',
    '24 层',
  ])
})

test('buildDerivedSummary removes binary float tails from every difference', () => {
  assert.equal(summaryValues({ l1: '0.1', l2: '0.4' })[0], '0.3 mm')
  assert.equal(summaryValues({ l3: '0.2', l4: '0.7' })[1], '0.5 mm')
  assert.equal(summaryValues({ d1: '0.3', d2: '0.1' })[2], '0.1 mm')
  assert.equal(summaryValues({ d2: '0.1', allowance: '0.2' })[3], '0.3 mm')
  assert.equal(summaryValues({ allowance: '0.3' })[4], '0.15 mm')
})

test('buildDerivedSummary does not over-estimate the layer count on float traps', () => {
  assert.equal(summaryValues({ d1: '50', d2: '30.5', allowance: '0', layerDepth: '0.1' })[5], '195 层')
  assert.equal(summaryValues({ d1: '50.3', d2: '49', allowance: '0', layerDepth: '0.1' })[5], '13 层')
  assert.equal(summaryValues({ d1: '50', d2: '26.9995', allowance: '0', layerDepth: '1' })[5], '23 层')
  assert.equal(summaryValues({ layerDepth: '0.01' })[5], '2309 层')
  assert.equal(summaryValues({ d1: '28', d2: '27', allowance: '0', layerDepth: '1' })[5], '1 层')
})

test('buildDerivedSummary falls back to a dash for empty or non-numeric input', () => {
  assert.equal(summaryValues({ l2: '' })[0], '—')
  assert.equal(summaryValues({ l1: '   ' })[0], '—')
  assert.equal(summaryValues({ l3: 'abc' })[1], '—')
  assert.equal(summaryValues({ d1: 'x' })[2], '—')
  assert.equal(summaryValues({ d2: '' })[3], '—')
  assert.equal(summaryValues({ allowance: 'n/a' })[4], '—')
  assert.equal(summaryValues({ layerDepth: '' })[5], '—')
})

test('buildDerivedSummary falls back to a dash for inverted axial distances', () => {
  assert.equal(summaryValues({ l1: '70.8', l2: '70.8' })[0], '—')
  assert.equal(summaryValues({ l1: '71', l2: '70.8' })[0], '—')
  assert.equal(summaryValues({ l4: '6' })[1], '—')
  assert.equal(summaryValues({ l4: '5', l2: '70.8' })[1], '—')
})

test('buildDerivedSummary falls back to a dash for invalid depth inputs', () => {
  assert.equal(summaryValues({ d1: '27', d2: '27' })[2], '—')
  assert.equal(summaryValues({ d1: '20', d2: '27' })[2], '—')
  assert.equal(summaryValues({ d2: '0' })[3], '—')
  assert.equal(summaryValues({ allowance: '-0.5' })[3], '—')
  assert.equal(summaryValues({ allowance: '-0.5' })[4], '—')
  assert.equal(summaryValues({ d1: '30', d2: '27.4', allowance: '2.6' })[5], '—')
  assert.equal(summaryValues({ d1: '27.5', d2: '27', allowance: '0.5' })[5], '—')
  assert.equal(summaryValues({ layerDepth: '0.009' })[5], '—')
  assert.equal(summaryValues({ layerDepth: '0.0009' })[5], '—')
  assert.equal(summaryValues({ layerDepth: '-1' })[5], '—')
  assert.equal(summaryValues({ d2: '0' })[5], '—')
})

test('buildDerivedSummary falls back to a dash when a subtrahend is zero or negative', () => {
  assert.equal(summaryValues({ d2: '0' })[2], '—')
  assert.equal(summaryValues({ d2: '-10' })[2], '—')
  assert.equal(summaryValues({ l1: '-5' })[0], '—')
  assert.equal(summaryValues({ l3: '-2' })[1], '—')
})

test('buildDerivedSummary still derives values from zero axial offsets and a positive minor diameter', () => {
  assert.equal(summaryValues({ l1: '0' })[0], '70.8 mm')
  assert.equal(summaryValues({ l3: '0' })[1], '68 mm')
  assert.equal(summaryValues({ d2: '0.001' })[2], '25.2495 mm')
})
