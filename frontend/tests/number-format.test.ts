import test from 'node:test'
import assert from 'node:assert/strict'
import {
  formatNumberDisplay,
  normalizeNumberValue,
  parseNumberDisplay,
} from '../src/utils/numberFormat.ts'

test('formatNumberDisplay removes binary step drift', () => {
  assert.equal(formatNumberDisplay(0.14 + 0.01), '0.15')
  assert.equal(formatNumberDisplay(0.1 + 0.02), '0.12')
  assert.equal(formatNumberDisplay(0.1 + 0.2), '0.3')
  assert.equal(formatNumberDisplay(-0), '0')
})

test('formatNumberDisplay expands tiny exponential numbers without losing significance', () => {
  assert.equal(formatNumberDisplay(1e-7), '0.0000001')
  assert.equal(formatNumberDisplay(1.234567890123e-10), '0.000000000123456789012')
  assert.equal(formatNumberDisplay(null), '')
})

test('parseNumberDisplay sanitizes long-tail input before it reaches the backend', () => {
  assert.equal(parseNumberDisplay('0.15000000000000002'), 0.15)
  assert.equal(parseNumberDisplay(' 1,234.5000000000002 '), 1234.5)
  assert.equal(parseNumberDisplay(''), null)
  assert.equal(parseNumberDisplay('-'), null)
  assert.equal(parseNumberDisplay('abc'), null)
})

test('normalizeNumberValue handles non-finite values and negative zero', () => {
  assert.equal(normalizeNumberValue(0.15000000000000002), 0.15)
  assert.ok(Object.is(normalizeNumberValue(-0), 0))
  assert.ok(Number.isNaN(normalizeNumberValue(Number.NaN)))
  assert.equal(normalizeNumberValue(Number.POSITIVE_INFINITY), Number.POSITIVE_INFINITY)
})
