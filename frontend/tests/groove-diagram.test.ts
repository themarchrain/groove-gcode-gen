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

const GEOMETRY_FIELDS = ['dMajor', 'dMinor', 'l1', 'n1', 'l2', 'n2', 'w'] as const
const FIELD_SYMBOLS: Record<(typeof GEOMETRY_FIELDS)[number], string> = {
  dMajor: 'D',
  dMinor: 'd',
  l1: 'L1',
  n1: 'N1',
  l2: 'L2',
  n2: 'N2',
  w: 'W',
}

const REFERENCE_CASES: Record<string, Partial<GrooveParams>> = {
  defaults: {},
  'TC-01': createTestCaseParams(),
  'TC-02': {
    ...createTestCaseParams(),
    l1: '2',
    n1: '5',
    n2: '40',
    l2: '55',
  },
  'TC-03': {
    dMajor: '30',
    dMinor: '20',
    l1: '2',
    l2: '11',
    n1: '2',
    n2: '11',
    w: '2.0',
    layerDepth: '3',
    stepOver: '1.7',
    allowance: '0',
  },
  'TC-04': {
    dMajor: '50.3',
    dMinor: '49.0',
    l1: '1',
    l2: '11',
    n1: '2',
    n2: '10',
    w: '2.0',
    layerDepth: '0.1',
    stepOver: '1.0',
    allowance: '0',
  },
  'TC-05': {
    dMajor: '40',
    dMinor: '20',
    l1: '2',
    l2: '16',
    n1: '8',
    n2: '10',
    w: '3.0',
    layerDepth: '1',
    stepOver: '1.5',
    allowance: '0',
  },
  'deep V groove': {
    ...createTestCaseParams(),
    dMajor: '120',
    dMinor: '12',
    l1: '2',
    n1: '4.8',
    n2: '5.8',
    l2: '15.8',
    w: '1',
  },
  'steep-wall V groove': {
    ...createTestCaseParams(),
    dMajor: '50.5',
    dMinor: '12',
    l1: '40',
    n1: '50',
    n2: '51',
    l2: '51.8',
    w: '25',
  },
  'slot at the face': {
    ...createTestCaseParams(),
    dMinor: '20',
    l1: '0',
    n1: '0.5',
    n2: '2.5',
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

  assert.equal(textOf(layout, 'dMajor'), 'D 50.5')
  assert.equal(textOf(layout, 'dMinor'), 'd 27')
  assert.equal(textOf(layout, 'l1'), 'L1 3.2')
  assert.equal(textOf(layout, 'n1'), 'N1 6')
  assert.equal(textOf(layout, 'n2'), 'N2 68')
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
    dMajor: 'Infinity',
    n1: 'NaN',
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
  for (const dMinor of ['27', '20', '44']) {
    for (const [l1, n1] of [['3.2', '6'], ['0', '0.5'], ['1', '12'], ['10', '11']]) {
      for (const bottom of [2, 12, 62, 150]) {
        for (const leftWall of [0.5, 3, 15]) {
          for (const w of ['2', '4', '12']) {
            const n2 = Number(n1) + bottom
            const l2 = n2 + leftWall
            const layout = buildGrooveDiagram({
              ...createTestCaseParams(),
              dMinor,
              l1,
              n1,
              n2: String(n2),
              l2: String(l2),
              w,
            })
            const caseName = `d=${dMinor} L1=${l1} N1=${n1} N2=${n2} L2=${l2} W=${w}`
            assertLabelsAreReadable(layout, caseName)
            checked++
          }
        }
      }
    }
  }
  assert.equal(checked, 432)
})

test('buildGrooveDiagram keeps large three-decimal D and W labels inside the viewBox', () => {
  const cases: Record<string, Partial<GrooveParams>> = {
    'D 120.255': { dMajor: '120.255' },
    'D 250.125': { dMajor: '250.125' },
    'D 1000.125': { dMajor: '1000.125' },
    'W 12.255': { w: '12.255' },
    'W 100.125': { w: '100.125' },
    'W 1000.125': { w: '1000.125' },
    'D 250.125 with W 100.125': { dMajor: '250.125', w: '100.125' },
  }
  for (const [name, overrides] of Object.entries(cases)) {
    const layout = buildGrooveDiagram({ ...createTestCaseParams(), ...overrides })
    for (const field of ['dMajor', 'w'] as const) {
      if (overrides[field] !== undefined) {
        assert.equal(textOf(layout, field), `${FIELD_SYMBOLS[field]} ${overrides[field]}`, `${name}: label text`)
      }
    }
    assertLabelsAreReadable(layout, name)
  }
})

test('buildGrooveDiagram gives every label a box that can back an active pill', () => {
  const layout = buildGrooveDiagram(createTestCaseParams())

  assert.deepEqual(
    layout.labels.map((label) => label.key),
    ['dMajor', 'dMinor', 'n1', 'l1', 'n2', 'l2', 'w', 'corner-a', 'corner-b', 'corner-c', 'corner-d', 'ref-F', 'ref-O'],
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

  for (const field of ['n1', 'l1', 'n2', 'l2']) {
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
