import test from 'node:test'
import assert from 'node:assert/strict'
import { DEFAULT_PROGRAM_FOOTER, DEFAULT_PROGRAM_HEADER } from '../src/types/cam.ts'
import { countProgramLines, programBlockLines } from '../src/utils/programBlock.ts'

test('programBlockLines splits on CRLF and LF, trims every line and drops blank lines', () => {
  assert.deepEqual(programBlockLines(''), [])
  assert.deepEqual(programBlockLines('   '), [])
  assert.deepEqual(programBlockLines('\r\n\n \t\n'), [])
  assert.deepEqual(programBlockLines('T0101\nG99'), ['T0101', 'G99'])
  assert.deepEqual(programBlockLines('T0101\r\nG99'), ['T0101', 'G99'])
  assert.deepEqual(programBlockLines('  T0101 \r\n\r\n\tG99\t\n\n'), ['T0101', 'G99'])
  assert.deepEqual(programBlockLines('M05\r\nM09\nM30'), ['M05', 'M09', 'M30'])
})

test('countProgramLines counts non-empty lines only', () => {
  assert.equal(countProgramLines(''), 0)
  assert.equal(countProgramLines('\n\n'), 0)
  assert.equal(countProgramLines(DEFAULT_PROGRAM_HEADER), 5)
  assert.equal(countProgramLines(DEFAULT_PROGRAM_FOOTER), 3)
  assert.equal(countProgramLines('\n\nM05\n\n'), 1)
})
