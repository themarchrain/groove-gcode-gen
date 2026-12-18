import test from 'node:test'
import assert from 'node:assert/strict'
import { normalizeGCodeForClipboard } from '../src/utils/gcodeText.ts'

test('clipboard G-code matches exported CRLF text with trailing line ending', () => {
  const input = 'G00 X52.500 Z3.000\nG01 X49.500 F0.15'
  const want = 'G00 X52.500 Z3.000\r\nG01 X49.500 F0.15\r\n'
  assert.equal(normalizeGCodeForClipboard(input), want)
})

test('clipboard G-code normalizes mixed line endings and trims trailing blank lines', () => {
  const input = 'G00 X52.500 Z3.000\r\nG01 X49.500 F0.1\rG00 Z100.000\n\n'
  const want = 'G00 X52.500 Z3.000\r\nG01 X49.500 F0.1\r\nG00 Z100.000\r\n'
  assert.equal(normalizeGCodeForClipboard(input), want)
})

test('clipboard G-code handles empty text', () => {
  assert.equal(normalizeGCodeForClipboard('\n\n'), '')
  assert.equal(normalizeGCodeForClipboard(''), '')
})
