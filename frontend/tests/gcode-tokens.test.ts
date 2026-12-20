import test from 'node:test'
import assert from 'node:assert/strict'
import { tokenizeGCode } from '../src/utils/gcodeTokens.ts'

function tokens(line: string): [string, string][] {
  return tokenizeGCode(line).map((token) => [token.text, token.className])
}

test('tokenizeGCode keeps the G00 / G01 / coordinate / feed classes', () => {
  assert.deepEqual(tokens('G00 X52.500 Z3.000'), [
    ['G00', 'tok-g00'],
    [' ', ''],
    ['X52.500', 'tok-coord'],
    [' ', ''],
    ['Z3.000', 'tok-coord'],
  ])
  assert.deepEqual(tokens('G01 X49.500 F0.1'), [
    ['G01', 'tok-g01'],
    [' ', ''],
    ['X49.500', 'tok-coord'],
    [' ', ''],
    ['F0.1', 'tok-feed'],
  ])
  assert.deepEqual(tokens('G01 X-38.000 Z-70.481 F0.125'), [
    ['G01', 'tok-g01'],
    [' ', ''],
    ['X-38.000', 'tok-coord'],
    [' ', ''],
    ['Z-70.481', 'tok-coord'],
    [' ', ''],
    ['F0.125', 'tok-feed'],
  ])
})

test('tokenizeGCode colors other G codes, M, T and S words and Y coordinates', () => {
  assert.deepEqual(tokens('T0101'), [['T0101', 'tok-tool']])
  assert.deepEqual(tokens('G99'), [['G99', 'tok-g']])
  assert.deepEqual(tokens('G54'), [['G54', 'tok-g']])
  assert.deepEqual(tokens('G00 Y0.25'), [
    ['G00', 'tok-g00'],
    [' ', ''],
    ['Y0.25', 'tok-coord'],
  ])
  assert.deepEqual(tokens('M03 S180'), [
    ['M03', 'tok-m'],
    [' ', ''],
    ['S180', 'tok-speed'],
  ])
  assert.deepEqual(tokens('M05'), [['M05', 'tok-m']])
  assert.deepEqual(tokens('S1200.5'), [['S1200.5', 'tok-speed']])
})

test('tokenizeGCode never hands a bare letter or a longer word a code class', () => {
  assert.deepEqual(tokens('G'), [['G', '']])
  assert.deepEqual(tokens('G0'), [['G0', 'tok-g']])
  assert.deepEqual(tokens('G010'), [['G010', 'tok-g']])
  assert.deepEqual(tokens('M'), [['M', '']])
  assert.deepEqual(tokens('T'), [['T', '']])
  assert.deepEqual(tokens('S'), [['S', '']])
  assert.deepEqual(tokens('X'), [['X', '']])
  assert.deepEqual(tokens('G0 X1.0'), [
    ['G0', 'tok-g'],
    [' ', ''],
    ['X1.0', 'tok-coord'],
  ])
})

test('tokenizeGCode leaves comment text unstyled', () => {
  for (const line of ['(ROUGH PASS 1)', '(NO COOLANT)', '; END']) {
    assert.ok(
      tokenizeGCode(line).every((token) => token.className === ''),
      `${line} should not produce a colored token`,
    )
  }
})

test('tokenizeGCode always joins back to the original line', () => {
  const lines = [
    'T0101',
    'G99',
    'G00 Y0.25',
    'M03 S180',
    'M08',
    'G00 X52.500 Z3.000',
    'G01 X49.500 F0.1',
    'G00 X150.500',
    'G00 Z100.000',
    'M05',
    'M09',
    'M30',
    '(GROOVE D1 50.5)',
    '',
  ]
  for (const line of lines) {
    assert.equal(
      tokenizeGCode(line)
        .map((token) => token.text)
        .join(''),
      line,
    )
  }
})
