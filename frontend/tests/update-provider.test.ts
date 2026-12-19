import test from 'node:test'
import assert from 'node:assert/strict'
import { formatUpdateProvider } from '../src/utils/updateProvider.ts'

test('formatUpdateProvider returns canonical labels for known providers', () => {
  assert.equal(formatUpdateProvider('gitee'), 'Gitee')
  assert.equal(formatUpdateProvider('github'), 'GitHub')
})

test('formatUpdateProvider preserves unknown provider name', () => {
  assert.equal(formatUpdateProvider(' custom '), 'custom')
  assert.equal(formatUpdateProvider(''), '')
})
