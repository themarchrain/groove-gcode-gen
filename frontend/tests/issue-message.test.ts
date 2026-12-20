import test from 'node:test'
import assert from 'node:assert/strict'
import type { ValidationIssue } from '../src/types/cam.ts'
import { formatIssueMessage, issueFields } from '../src/utils/issueMessage.ts'

const LABELS = new Map<string, string>([
  ['d1', '大径 D1'],
  ['d2', '槽底小径 D2'],
  ['l1', '右槽口 L1'],
  ['l3', '右槽底 L3'],
  ['programHeader', '程序头'],
  ['programFooter', '程序尾'],
  ['r1', '右底圆弧 R1'],
  ['r2', '左底圆弧 R2'],
  ['stepOver', '横向步距 S'],
  ['feed', '进给速度 F'],
  ['zStart', '初始安全 Z_start'],
])

function message(field: string, code: string, text: string): string {
  const issue: ValidationIssue = { level: 'error', field, code, message: text }
  return formatIssueMessage(issue, LABELS)
}

test('issueFields marks every input owned by a shared geometry error', () => {
  const overlap: ValidationIssue = {
    level: 'error',
    field: 'r1',
    code: 'ERR_BOTTOM_ARCS_OVERLAP',
    message: '槽底左右圆弧 R1、R2 相交（所需槽底跨度超过 L4 - L3），请减小圆弧半径或增大槽底宽度',
  }
  assert.deepEqual(issueFields(overlap), ['r1', 'r2'])
  assert.equal(formatIssueMessage(overlap, LABELS), overlap.message)

  assert.deepEqual(issueFields({ level: 'error', field: 'w', code: 'ERR_TOP_WIDTH_TOO_NARROW', message: '' }), ['w'])
  assert.deepEqual(issueFields({ level: 'error', field: 'r2', code: 'ERR_R2_EXCEEDS_WALL', message: '' }), ['r2'])
  assert.deepEqual(issueFields({ level: 'error', field: '', code: 'ERR_STEP_LIMIT_EXCEEDED', message: '' }), [])
})

test('formatIssueMessage prefixes the parameter name when the message omits the field', () => {
  assert.equal(message('l1', 'ERR_PARSE_DECIMAL', '请输入有效的数值'), '右槽口 L1：请输入有效的数值')
  assert.equal(message('stepOver', 'ERR_PARSE_DECIMAL', '请输入有效的数值'), '横向步距 S：请输入有效的数值')
  assert.equal(message('zStart', 'ERR_PARSE_DECIMAL', '请输入有效的数值'), '初始安全 Z_start：请输入有效的数值')
})

test('formatIssueMessage keeps messages that already name their field', () => {
  const resolution = '横向步距 S 不能小于最小分辨率 0.001 mm'
  assert.equal(message('stepOver', 'ERR_STEP_MIN_RESOLUTION', resolution), resolution)

  const order = '轴向距离必须满足 0 ≤ L1 ≤ L3 < L4 ≤ L2，当前参数存在倒扣或边界交叉，直柄切槽刀无法加工'
  assert.equal(message('l1', 'ERR_GEOMETRY_ORDER', order), order)
  assert.equal(message('l3', 'ERR_GEOMETRY_ORDER', order), order)
})

test('formatIssueMessage matches the field symbol as a case-sensitive whole token', () => {
  const diameters = '零件大径 D1 必须严格大于槽底小径 D2'
  assert.equal(message('d2', 'ERR_D_MINOR_POSITIVE', diameters), diameters)
  assert.equal(message('d2', 'ERR_PARSE_DECIMAL', '大径 D1 取值异常'), '槽底小径 D2：大径 D1 取值异常')
  assert.equal(message('d1', 'ERR_PARSE_DECIMAL', '槽底小径 D2 取值异常'), '大径 D1：槽底小径 D2 取值异常')
  assert.equal(message('feed', 'ERR_PARSE_DECIMAL', 'FANUC 格式输出已启用'), '进给速度 F：FANUC 格式输出已启用')
})

test('formatIssueMessage leaves issues without a known field unchanged', () => {
  const limit = '刀路总步数超过 100,000 步安全上限，请增大每层切深 n 或横向步距 S 后重试'
  assert.equal(message('', 'ERR_STEP_LIMIT_EXCEEDED', limit), limit)
  assert.equal(message('unknown', 'ERR_PARSE_DECIMAL', '请输入有效的数值'), '请输入有效的数值')
})

test('formatIssueMessage treats a parameter name written in Chinese as naming its field', () => {
  const headerASCII = '程序头仅支持英文、数字及 ASCII 符号，请勿包含中文注释'
  assert.equal(message('programHeader', 'ERR_HEADER_NON_ASCII', headerASCII), headerASCII)
  const footerASCII = '程序尾仅支持英文、数字及 ASCII 符号，请勿包含中文注释'
  assert.equal(message('programFooter', 'ERR_FOOTER_NON_ASCII', footerASCII), footerASCII)

  assert.equal(message('programHeader', 'ERR_PARSE_DECIMAL', '请输入有效的数值'), '程序头：请输入有效的数值')
  assert.equal(message('programFooter', 'ERR_PARSE_DECIMAL', '请输入有效的数值'), '程序尾：请输入有效的数值')
  assert.equal(message('programFooter', 'ERR_PARSE_DECIMAL', '程序头有误'), '程序尾：程序头有误')
})
