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

function assertLabelsAreReadable(layout: GrooveDiagramLayout, caseName: string): void {
  const [width, height] = layout.viewBox.split(' ').map(Number).slice(2)
  assert.equal(layout.labels.length, 13, `${caseName}: expected every annotation to be placed`)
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
    ['d1', 'd2', 'l3', 'l1', 'l4', 'l2', 'w', 'corner-a', 'corner-b', 'corner-c', 'corner-d', 'ref-F', 'ref-O'],
  )
  for (const label of layout.labels) {
    assert.ok(label.x2 - label.x1 >= label.text.length * 3, `${label.key} box too narrow`)
    assert.ok(label.y2 - label.y1 >= label.fontSize * 0.7, `${label.key} box too short`)
    assert.ok(label.x1 <= label.x && label.x <= label.x2, `${label.key} anchor outside the box`)
  }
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
