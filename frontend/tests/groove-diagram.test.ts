import test from 'node:test'
import assert from 'node:assert/strict'
import {
  createDefaultParams,
  createTestCaseParams,
  type GrooveParams,
} from '../src/types/cam.ts'
import {
  buildGrooveDiagram,
  formatDiagramValue,
  labelsOverlap,
  type GrooveDiagramLayout,
} from '../src/utils/grooveDiagram.ts'

const GEOMETRY_FIELDS = ['d1', 'd2', 'l1', 'l3', 'l2', 'l4', 'w'] as const
const FIELD_SYMBOLS: Record<(typeof GEOMETRY_FIELDS)[number], string> = {
  d1: 'D1',
  d2: 'D2',
  l1: 'L1',
  l3: 'L3',
  l2: 'L2',
  l4: 'L4',
  w: 'W',
}

const REFERENCE_CASES: Record<string, Partial<GrooveParams>> = {
  defaults: {},
  'TC-01': createTestCaseParams(),
  'TC-02': {
    ...createTestCaseParams(),
    l1: '2',
    l3: '5',
    l4: '40',
    l2: '55',
  },
  'TC-03': {
    d1: '30',
    d2: '20',
    l1: '2',
    l2: '11',
    l3: '2',
    l4: '11',
    w: '2.0',
    layerDepth: '3',
    stepOver: '1.7',
    allowance: '0',
  },
  'TC-04': {
    d1: '50.3',
    d2: '49.0',
    l1: '1',
    l2: '11',
    l3: '2',
    l4: '10',
    w: '2.0',
    layerDepth: '0.1',
    stepOver: '1.0',
    allowance: '0',
  },
  'TC-05': {
    d1: '40',
    d2: '20',
    l1: '2',
    l2: '16',
    l3: '8',
    l4: '10',
    w: '3.0',
    layerDepth: '1',
    stepOver: '1.5',
    allowance: '0',
  },
  'deep V groove': {
    ...createTestCaseParams(),
    d1: '120',
    d2: '12',
    l1: '2',
    l3: '4.8',
    l4: '5.8',
    l2: '15.8',
    w: '1',
  },
  'steep-wall V groove': {
    ...createTestCaseParams(),
    d1: '50.5',
    d2: '12',
    l1: '40',
    l3: '50',
    l4: '51',
    l2: '51.8',
    w: '25',
  },
  'slot at the face': {
    ...createTestCaseParams(),
    d2: '20',
    l1: '0',
    l3: '0.5',
    l4: '2.5',
    l2: '3',
    w: '2',
  },
}

function textOf(layout: GrooveDiagramLayout, field: string): string | undefined {
  return layout.labels.find((label) => label.field === field && label.kind === 'dim')?.text
}

function assertLabelsAreReadable(layout: GrooveDiagramLayout, caseName: string, expectedCount = 13): void {
  const [width, height] = layout.viewBox.split(' ').map(Number).slice(2)
  assert.equal(layout.labels.length, expectedCount, `${caseName}: expected every annotation to be placed`)
  for (const label of layout.labels) {
    assert.ok(
      label.x1 >= 0 && label.y1 >= 0 && label.x2 <= width && label.y2 <= height,
      `${caseName}: label ${label.key} (${label.text}) leaves the viewBox: ` +
        JSON.stringify([label.x1, label.y1, label.x2, label.y2]),
    )
  }
  for (const [index, first] of layout.labels.entries()) {
    for (const second of layout.labels.slice(index + 1)) {
      assert.ok(
        !labelsOverlap(first, second),
        `${caseName}: label ${first.key} (${first.text}) overlaps ${second.key} (${second.text})`,
      )
    }
  }
}

test('formatDiagramValue trims input and rounds beyond three decimals', () => {
  assert.equal(formatDiagramValue('50.5'), '50.5')
  assert.equal(formatDiagramValue(' 6.0 '), '6')
  assert.equal(formatDiagramValue('50.123456'), '50.123')
  assert.equal(formatDiagramValue('3.14159'), '3.142')
  assert.equal(formatDiagramValue('0.0001'), '0')
  assert.equal(formatDiagramValue('-3.5'), '-3.5')
})

test('formatDiagramValue returns null for empty or non-numeric input', () => {
  assert.equal(formatDiagramValue(''), null)
  assert.equal(formatDiagramValue('   '), null)
  assert.equal(formatDiagramValue('abc'), null)
  assert.equal(formatDiagramValue('NaN'), null)
  assert.equal(formatDiagramValue('Infinity'), null)
})

test('buildGrooveDiagram labels carry the symbol and the live value for TC-01', () => {
  const layout = buildGrooveDiagram(createTestCaseParams())

  assert.equal(textOf(layout, 'd1'), 'D1 50.5')
  assert.equal(textOf(layout, 'd2'), 'D2 27')
  assert.equal(textOf(layout, 'l1'), 'L1 3.2')
  assert.equal(textOf(layout, 'l3'), 'L3 6')
  assert.equal(textOf(layout, 'l4'), 'L4 68')
  assert.equal(textOf(layout, 'l2'), 'L2 70.8')
  assert.equal(textOf(layout, 'w'), 'W 4')
})

test('buildGrooveDiagram falls back to the bare symbol for empty or invalid input', () => {
  for (const field of GEOMETRY_FIELDS) {
    for (const raw of ['', '   ', 'abc']) {
      const layout = buildGrooveDiagram({ ...createTestCaseParams(), [field]: raw })
      assert.equal(textOf(layout, field), FIELD_SYMBOLS[field], `${field}=${JSON.stringify(raw)}`)
    }
  }

  const layout = buildGrooveDiagram({
    ...createTestCaseParams(),
    d1: 'Infinity',
    l3: 'NaN',
  })
  const joined = layout.labels.map((label) => label.text).join(' ')
  assert.doesNotMatch(joined, /NaN|undefined|Infinity|null/)
})

test('buildGrooveDiagram keeps labels readable for the reference cases', () => {
  for (const [name, overrides] of Object.entries(REFERENCE_CASES)) {
    const base = name === 'defaults' ? createDefaultParams() : createTestCaseParams()
    assertLabelsAreReadable(buildGrooveDiagram({ ...base, ...overrides }), name)
  }
})

test('buildGrooveDiagram keeps labels readable across a parameter sweep', () => {
  let checked = 0
  for (const d2 of ['27', '20', '44']) {
    for (const [l1, l3] of [['3.2', '6'], ['0', '0.5'], ['1', '12'], ['10', '11']]) {
      for (const bottom of [2, 12, 62, 150]) {
        for (const leftWall of [0.5, 3, 15]) {
          for (const w of ['2', '4', '12']) {
            const l4 = Number(l3) + bottom
            const l2 = l4 + leftWall
            const layout = buildGrooveDiagram({
              ...createTestCaseParams(),
              d2,
              l1,
              l3,
              l4: String(l4),
              l2: String(l2),
              w,
            })
            const caseName = `D2=${d2} L1=${l1} L3=${l3} L4=${l4} L2=${l2} W=${w}`
            assertLabelsAreReadable(layout, caseName)
            checked++
          }
        }
      }
    }
  }
  assert.equal(checked, 432)
})

test('buildGrooveDiagram keeps large three-decimal D1, D2 and W labels inside the viewBox', () => {
  const cases: Record<string, Partial<GrooveParams>> = {
    'D1 120.255': { d1: '120.255' },
    'D1 250.125': { d1: '250.125' },
    'D1 1000.125': { d1: '1000.125' },
    'D2 120.255': { d2: '120.255' },
    'D2 1000.125': { d2: '1000.125' },
    'D1 1200.125 with D2 1000.125': { d1: '1200.125', d2: '1000.125' },
    'W 12.255': { w: '12.255' },
    'W 100.125': { w: '100.125' },
    'W 1000.125': { w: '1000.125' },
    'D1 250.125 with W 100.125': { d1: '250.125', w: '100.125' },
    'D1 1200.125 with D2 1000.125 and W 1000.125': { d1: '1200.125', d2: '1000.125', w: '1000.125' },
  }
  for (const [name, overrides] of Object.entries(cases)) {
    const layout = buildGrooveDiagram({ ...createTestCaseParams(), ...overrides })
    for (const field of ['d1', 'd2', 'w'] as const) {
      if (overrides[field] !== undefined) {
        assert.equal(textOf(layout, field), `${FIELD_SYMBOLS[field]} ${overrides[field]}`, `${name}: label text`)
      }
    }
    assertLabelsAreReadable(layout, name)
  }
})

test('buildGrooveDiagram keeps large D2 labels readable in narrow and wide grooves', () => {
  const axialCases: Record<string, Partial<GrooveParams>> = {
    'slot at the face': { l1: '0', l3: '0.5', l4: '2.5', l2: '3' },
    'TC-01': {},
    'short bottom': { l1: '10', l3: '30', l4: '30.5', l2: '60' },
    'default groove': { l1: '4', l3: '8', l4: '42', l2: '48' },
  }
  const diameters: Record<string, Pick<GrooveParams, 'd1' | 'd2'>> = {
    'D1 250.125 / D2 120.255': { d1: '250.125', d2: '120.255' },
    'D1 1200.125 / D2 1000.125': { d1: '1200.125', d2: '1000.125' },
  }
  for (const [axialName, axial] of Object.entries(axialCases)) {
    for (const [diameterName, pair] of Object.entries(diameters)) {
      const layout = buildGrooveDiagram({ ...createTestCaseParams(), ...axial, ...pair })
      assert.equal(textOf(layout, 'd2'), `D2 ${pair.d2}`, `${axialName} ${diameterName}: label text`)
      assert.equal(textOf(layout, 'd1'), `D1 ${pair.d1}`, `${axialName} ${diameterName}: label text`)
      assertLabelsAreReadable(layout, `${axialName} with ${diameterName}`)
    }
  }
})

test('buildGrooveDiagram gives every label a box that can back an active pill', () => {
  const layout = buildGrooveDiagram(createTestCaseParams())

  assert.deepEqual(
    layout.labels.map((label) => label.key),
    ['d1', 'd2', 'l3', 'l4', 'l1', 'l2', 'w', 'corner-a', 'corner-b', 'corner-c', 'corner-d', 'ref-F', 'ref-O'],
  )
  for (const label of layout.labels) {
    assert.ok(label.x2 - label.x1 >= label.text.length * 3, `${label.key} box too narrow`)
    assert.ok(label.y2 - label.y1 >= label.fontSize * 0.7, `${label.key} box too short`)
    assert.ok(label.x1 <= label.x && label.x <= label.x2, `${label.key} anchor outside the box`)
  }
})

function dimOf(layout: GrooveDiagramLayout, field: string) {
  const dim = layout.axialDims.find((item) => item.field === field)
  assert.ok(dim, `${field} dimension is missing`)
  return dim
}

function referenceLayout(name: string, overrides: Partial<GrooveParams> = {}) {
  const base = name === 'defaults' ? createDefaultParams() : createTestCaseParams()
  return buildGrooveDiagram({ ...base, ...REFERENCE_CASES[name], ...overrides })
}

test('buildGrooveDiagram puts L3 and L4 above the part and L1 and L2 below', () => {
  for (const name of Object.keys(REFERENCE_CASES)) {
    const layout = referenceLayout(name)
    const l3 = dimOf(layout, 'l3')
    const l4 = dimOf(layout, 'l4')
    const l1 = dimOf(layout, 'l1')
    const l2 = dimOf(layout, 'l2')
    assert.ok(l3.y < layout.faceTop && l4.y < layout.faceTop, `${name}: L3 and L4 should sit above the part`)
    assert.ok(l1.y > layout.faceBottom && l2.y > layout.faceBottom, `${name}: L1 and L2 should sit below the part`)
    assert.equal(l3.featureY, layout.innerTop, `${name}: L3 measures to the theoretical vertex c`)
    assert.equal(l4.featureY, layout.innerTop, `${name}: L4 measures to the theoretical vertex d`)
    assert.equal(l1.featureY, layout.faceBottom, `${name}: L1 measures to a mouth corner`)
    assert.equal(l2.featureY, layout.faceBottom, `${name}: L2 measures to a mouth corner`)
    // 较短的尺寸靠内一排：上方 L3 在 L4 之下，下方 L1 在 L2 之上
    assert.ok(l3.y > l4.y, `${name}: L3 should be the inner row above the part`)
    assert.ok(l1.y < l2.y, `${name}: L1 should be the inner row below the part`)
    for (const field of ["l3", "l4"] as const) {
      assert.ok(layout.labels.find((label) => label.key === field)!.y < layout.faceTop, `${name}: ${field} label`)
    }
    for (const field of ["l1", "l2"] as const) {
      assert.ok(layout.labels.find((label) => label.key === field)!.y > layout.faceBottom, `${name}: ${field} label`)
    }
  }
})

const FILLET_CASES: Record<string, [string, string]> = {
  symmetric: ['5', '5'],
  'right only': ['6', '0'],
  asymmetric: ['1', '8'],
  'three-decimal': ['12.125', '0.375'],
}

test('buildGrooveDiagram rounds the profile and labels R1 / R2 only for positive radii', () => {
  const sharp = buildGrooveDiagram(createTestCaseParams())
  assert.doesNotMatch(sharp.profilePath, / A /)
  assert.equal(textOf(sharp, 'r1'), undefined)
  assert.equal(textOf(sharp, 'r2'), undefined)
  assert.deepEqual(sharp.filletArcs, [])

  const layout = buildGrooveDiagram({ ...createTestCaseParams(), r1: '5', r2: '3' })
  assert.match(layout.profilePath, / A /)
  assert.equal(textOf(layout, 'r1'), 'R1 5')
  assert.equal(textOf(layout, 'r2'), 'R2 3')
  assert.deepEqual(
    layout.filletArcs.map((arc) => arc.field),
    ['r1', 'r2'],
  )
  for (const arc of layout.filletArcs) {
    assert.match(arc.path, /^M -?[\d.]+ -?[\d.]+ A [\d.]+ [\d.]+ 0 0 [01] -?[\d.]+ -?[\d.]+ M -?[\d.]+ -?[\d.]+ A [\d.]+ [\d.]+ 0 0 [01] -?[\d.]+ -?[\d.]+$/)
  }
  // L3 / L4 引出线与拐点仍指向未倒圆的理论顶点
  const l3 = dimOf(layout, 'l3')
  const l4 = dimOf(layout, 'l4')
  assert.equal(l3.x, dimOf(sharp, 'l3').x)
  assert.equal(l4.x, dimOf(sharp, 'l4').x)
  assert.deepEqual(
    layout.corners.filter((corner) => corner.field === 'l3' || corner.field === 'l4'),
    [
      { field: 'l3', x: l3.x, y: layout.innerTop },
      { field: 'l4', x: l4.x, y: layout.innerTop },
    ],
  )
  // R1 标注留在拐点 c 左侧的槽内，R2 标注留在拐点 d 右侧
  const labelOf = (field: string) => layout.labels.find((label) => label.key === field)!
  assert.ok(labelOf('r1').x2 <= l3.x, 'R1 label should stay left of corner c')
  assert.ok(labelOf('r2').x1 >= l4.x, 'R2 label should stay right of corner d')
  assertLabelsAreReadable(layout, 'TC-01 with fillets', 15)
})

function arcSweeps(path: string): string[] {
  const tokens = path.trim().split(/\s+/)
  const sweeps: string[] = []
  let i = 0
  while (i < tokens.length) {
    const command = tokens[i++]
    if (command === 'M' || command === 'L') {
      i += 2
    } else if (command === 'A') {
      sweeps.push(tokens[i + 4])
      i += 7
    } else {
      assert.fail(`unexpected path command ${command}`)
    }
  }
  return sweeps
}

test('buildGrooveDiagram orients every fillet arc inward on both halves', () => {
  const layout = buildGrooveDiagram({ ...createTestCaseParams(), r1: '5', r2: '3' })
  assert.deepEqual(arcSweeps(layout.profilePath), ['0', '0', '0', '0'])
  assert.deepEqual(
    layout.filletArcs.map((arc) => ({ field: arc.field, sweeps: arcSweeps(arc.path) })),
    [
      { field: 'r1', sweeps: ['1', '0'] },
      { field: 'r2', sweeps: ['0', '1'] },
    ],
  )
})

test('buildGrooveDiagram reveals a zero-radius label only while its input is active', () => {
  const layout = buildGrooveDiagram(createTestCaseParams(), 'r1')
  assert.equal(textOf(layout, 'r1'), 'R1 0')
  assert.equal(textOf(layout, 'r2'), undefined)
  assert.equal(layout.filletArcs.length, 0)
  assertLabelsAreReadable(layout, 'TC-01 with R1 active', 14)

  for (const raw of ['', '   ', 'abc']) {
    const fallback = buildGrooveDiagram({ ...createTestCaseParams(), r1: raw, r2: '4' }, 'r1')
    assert.equal(textOf(fallback, 'r1'), 'R1', `r1=${JSON.stringify(raw)}`)
    assert.equal(textOf(fallback, 'r2'), 'R2 4', `r1=${JSON.stringify(raw)}`)
  }
})

test('buildGrooveDiagram keeps fillet labels readable for the reference cases', () => {
  for (const name of Object.keys(REFERENCE_CASES)) {
    for (const [filletName, [r1, r2]] of Object.entries(FILLET_CASES)) {
      const layout = referenceLayout(name, { r1, r2 })
      assert.equal(textOf(layout, 'r1'), r1 === '0' ? undefined : `R1 ${formatDiagramValue(r1)}`, `${name} / ${filletName}`)
      assert.equal(textOf(layout, 'r2'), r2 === '0' ? undefined : `R2 ${formatDiagramValue(r2)}`, `${name} / ${filletName}`)
      assertLabelsAreReadable(layout, `${name} / ${filletName}`, 13 + Number(r1 !== '0') + Number(r2 !== '0'))
    }
  }
})

const THIN_CORE_NARROW_AXIAL: Record<string, Partial<GrooveParams>> = {
  'slot at the face': { l1: '0', l3: '0.5', l4: '2.5', l2: '3' },
  'narrow mid part': { l1: '0.5', l3: '1', l4: '1.5', l2: '2.5' },
  'narrow away from the face': { l1: '10', l3: '10.5', l4: '12', l2: '13' },
  'one millimetre features': { l1: '2', l3: '2.5', l4: '5.5', l2: '6' },
}

test('buildGrooveDiagram keeps corner letters clear of D2 in narrow thin-core grooves', () => {
  let checked = 0
  for (const d2 of ['12', '12.625', '5']) {
    for (const [name, axial] of Object.entries(THIN_CORE_NARROW_AXIAL)) {
      for (const [filletName, radii] of Object.entries({ sharp: {}, round: { r1: '1', r2: '1' } })) {
        const layout = buildGrooveDiagram({ ...createTestCaseParams(), ...axial, d2, ...radii })
        assertLabelsAreReadable(layout, `D2=${d2} ${name} / ${filletName}`, radii.r1 ? 15 : 13)
        checked++
      }
    }
  }
  assert.equal(checked, 24)
})

test('buildGrooveDiagram anchors short axial labels clear of the face line', () => {
  const layout = buildGrooveDiagram(createTestCaseParams())
  const faceX = layout.faceX

  for (const field of ['l3', 'l1', 'l4', 'l2']) {
    const label = layout.labels.find((item) => item.key === field)
    assert.ok(label && label.x2 <= faceX, `${field} label crosses the face line`)
  }
  const toolLabel = layout.labels.find((item) => item.key === 'w')
  assert.ok(toolLabel && toolLabel.x1 >= faceX, 'tool label crosses the face line')
})

test('labelsOverlap reports intersection with positive area only', () => {
  const box = { x1: 0, y1: 0, x2: 10, y2: 10 }
  assert.equal(labelsOverlap(box, { x1: 9, y1: 9, x2: 12, y2: 12 }), true)
  assert.equal(labelsOverlap(box, { x1: 10, y1: 0, x2: 12, y2: 10 }), false)
  assert.equal(labelsOverlap(box, { x1: 0, y1: 11, x2: 10, y2: 12 }), false)
})
