import test from 'node:test'
import assert from 'node:assert/strict'
import type { GeometryPreview } from '../src/types/cam.ts'
import { allowanceSideProfile } from '../src/utils/toolpathGeometry.ts'

// 以下快照取自后端 Calculate 的真实 GeometryPreview（TC-01，R1=5 / R2=3）；生成类型带 convertValues，这里按普通对象构造
type Snapshot = Omit<GeometryPreview, 'convertValues' | 'rightFillet' | 'leftFillet'> & {
  rightFillet: Omit<GeometryPreview['rightFillet'], 'convertValues'>
  leftFillet: Omit<GeometryPreview['leftFillet'], 'convertValues'>
}

function asPreview(snapshot: Snapshot): GeometryPreview {
  return snapshot as unknown as GeometryPreview
}

const HORIZONTAL: Snapshot = {
  dMajor: 50.5,
  dMinor: 27,
  xTarget: 27.4,
  zPointA: -3.2,
  zPointB: -70.8,
  zPointC: -6,
  zPointD: -68,
  zRightAllowanceTop: -3.4,
  zLeftAllowanceTop: -70.6,
  zRightAllowanceBottom: -9.949,
  zLeftAllowanceBottom: -65.631,
  toolWidth: 4,
  zStart: 3,
  rightFillet: {
    radius: 5,
    centerZ: -9.94851520046018,
    centerR: 18.5,
    wallTanZ: -5.08470628790876,
    wallTanR: 17.3409646846686,
    bottomTanZ: -9.94851520046018,
    effectiveRadius: 4.8,
    allowanceWallTanZ: -5.279258644410817,
    allowanceWallTanR: 17.387326097281854,
    allowanceBotTanZ: -9.94851520046018,
  },
  leftFillet: {
    radius: 3,
    centerZ: -65.63089087972389,
    centerR: 16.5,
    wallTanZ: -68.54917622725475,
    wallTanR: 15.804578810801159,
    bottomTanZ: -65.63089087972389,
    effectiveRadius: 2.8,
    allowanceWallTanZ: -68.35462387075269,
    allowanceWallTanR: 15.850940223414415,
    allowanceBotTanZ: -65.63089087972389,
  },
}

// 法向偏置只改变斜壁余量线位置（槽口余量点外移），圆弧快照不变
const NORMAL: Snapshot = {
  ...HORIZONTAL,
  zRightAllowanceTop: -3.406,
  zLeftAllowanceTop: -70.594,
}

// A=2.0（单边 1.0）、R1=0.8、R2=1.0：圆角整段落在余量以内，有效半径为 0，按斜壁直线留余量
const COVERED: Snapshot = {
  ...HORIZONTAL,
  xTarget: 29,
  zRightAllowanceTop: -4.2,
  zLeftAllowanceTop: -69.8,
  zRightAllowanceBottom: -6.762,
  zLeftAllowanceBottom: -67.238,
  rightFillet: {
    radius: 0.8,
    centerZ: -6.631762432073629,
    centerR: 14.3,
    wallTanZ: -5.853553006065401,
    wallTanR: 14.114554349546976,
    bottomTanZ: -6.631762432073629,
    effectiveRadius: 0,
    allowanceWallTanZ: -6.631762432073629,
    allowanceWallTanR: 14.3,
    allowanceBotTanZ: -6.631762432073629,
  },
  leftFillet: {
    radius: 1,
    centerZ: -67.21029695990796,
    centerR: 14.5,
    wallTanZ: -68.18305874241825,
    wallTanR: 14.268192936933719,
    bottomTanZ: -67.21029695990796,
    effectiveRadius: 0,
    allowanceWallTanZ: -67.21029695990796,
    allowanceWallTanR: 14.5,
    allowanceBotTanZ: -67.21029695990796,
  },
}

const SHARP: Snapshot = {
  ...HORIZONTAL,
  zRightAllowanceBottom: -6.152,
  zLeftAllowanceBottom: -67.848,
  rightFillet: { ...HORIZONTAL.rightFillet, radius: 0, effectiveRadius: 0 },
  leftFillet: { ...HORIZONTAL.leftFillet, radius: 0, effectiveRadius: 0 },
}

// 左斜壁竖直（L2 = L4）且 R2 > A/2：允许圆弧切在槽底，起始角必须落在 -π 而非 +π
const LEFT_STRAIGHT: Snapshot = {
  ...HORIZONTAL,
  dMajor: 50,
  dMinor: 30,
  xTarget: 32,
  zPointA: -4,
  zPointB: -20,
  zPointC: -8,
  zPointD: -20,
  zRightAllowanceTop: -5,
  zLeftAllowanceTop: -19,
  zRightAllowanceBottom: -11.385164807134505,
  zLeftAllowanceBottom: -14,
  rightFillet: {
    radius: 5,
    centerZ: -11.385164807134505,
    centerR: 20,
    wallTanZ: -6.742781352708207,
    wallTanR: 18.14304661822948,
    bottomTanZ: -11.385164807134505,
    effectiveRadius: 4,
    allowanceWallTanZ: -7.6712580435934665,
    allowanceWallTanR: 18.514437294583587,
    allowanceBotTanZ: -11.385164807134505,
  },
  leftFillet: {
    radius: 6,
    centerZ: -14,
    centerR: 21,
    wallTanZ: -20,
    wallTanR: 21,
    bottomTanZ: -14,
    effectiveRadius: 5,
    allowanceWallTanZ: -19,
    allowanceWallTanR: 21,
    allowanceBotTanZ: -14,
  },
}

// 合法大圆角（R1 = 34，理论切点 r = 24.958 ≤ 25）使余量圆角切点 allowanceWallTanR = 25.665 超出外圆
const LARGE_RIGHT: Snapshot = {
  ...HORIZONTAL,
  dMajor: 50,
  dMinor: 30,
  xTarget: 32,
  zPointA: -4,
  zPointB: -90,
  zPointC: -14,
  zPointD: -80,
  zRightAllowanceTop: -5,
  zLeftAllowanceTop: -89,
  zRightAllowanceBottom: -28.08326112068523,
  zLeftAllowanceBottom: -80,
  rightFillet: {
    radius: 34,
    centerZ: -28.08326112068523,
    centerR: 49,
    wallTanZ: -4.041630560342616,
    wallTanR: 24.958369439657385,
    bottomTanZ: -28.08326112068523,
    effectiveRadius: 33,
    allowanceWallTanZ: -4.748737341529164,
    allowanceWallTanR: 25.665476220843935,
    allowanceBotTanZ: -28.08326112068523,
  },
  leftFillet: {
    radius: 5,
    centerZ: -77.92893218813452,
    centerR: 20,
    wallTanZ: -81.46446609406726,
    wallTanR: 16.464466094067262,
    bottomTanZ: -77.92893218813452,
    effectiveRadius: 4,
    allowanceWallTanZ: -80.75735931288071,
    allowanceWallTanR: 17.17157287525381,
    allowanceBotTanZ: -77.92893218813452,
  },
}

test('allowanceSideProfile falls back to a straight line when the fillet fits inside the allowance', () => {
  for (const snapshot of [SHARP, COVERED]) {
    const g = asPreview(snapshot)
    assert.deepEqual(allowanceSideProfile(g, 'right'), [
      { z: g.zRightAllowanceTop, r: g.dMajor / 2 },
      { z: g.zRightAllowanceBottom, r: g.xTarget / 2 },
    ])
    assert.deepEqual(allowanceSideProfile(g, 'left'), [
      { z: g.zLeftAllowanceTop, r: g.dMajor / 2 },
      { z: g.zLeftAllowanceBottom, r: g.xTarget / 2 },
    ])
  }
})

test('allowanceSideProfile follows the offset arc once the layer enters the fillet zone', () => {
  const g = asPreview(HORIZONTAL)
  const fillet = HORIZONTAL.rightFillet
  const points = allowanceSideProfile(g, 'right', 48)
  assert.equal(points.length, 48 + 3)

  const [top, wallEnd, arcStart] = points
  assert.deepEqual(top, { z: g.zRightAllowanceTop, r: g.dMajor / 2 })
  assert.ok(Math.abs(wallEnd.r - fillet.allowanceWallTanR) < 1e-9)

  // 斜壁余量线斜率与理论斜壁一致：过槽口余量点、指向理论顶点 c
  const slope = (g.zPointC - g.zPointA) / (g.dMinor / 2 - g.dMajor / 2)
  assert.ok(Math.abs(wallEnd.z - (g.zRightAllowanceTop + (wallEnd.r - g.dMajor / 2) * slope)) < 1e-9)

  // 水平偏置下斜壁终点在等距圆弧上端切点右侧，二者之间是水平折入段
  const step = wallEnd.z - fillet.allowanceWallTanZ
  const cosAlpha = 11.75 / Math.hypot(11.75, 2.8)
  assert.ok(Math.abs(step - (0.2 * (1 - cosAlpha)) / cosAlpha) < 1e-3, `step = ${step}`)
  assert.deepEqual(arcStart, { z: fillet.allowanceWallTanZ, r: fillet.allowanceWallTanR })

  const last = points[points.length - 1]
  assert.ok(Math.abs(last.z - fillet.allowanceBotTanZ) < 1e-9)
  assert.ok(Math.abs(last.r - g.xTarget / 2) < 1e-9)
  for (const point of points.slice(2)) {
    const distance = Math.hypot(point.z - fillet.centerZ, point.r - fillet.centerR)
    assert.ok(Math.abs(distance - fillet.effectiveRadius) < 1e-9, `point ${JSON.stringify(point)} off the offset arc`)
    assert.ok(point.r >= g.xTarget / 2 - 1e-9 && point.r <= fillet.allowanceWallTanR + 1e-9)
  }
  for (let i = 1; i < points.length; i++) {
    assert.ok(points[i].r <= points[i - 1].r + 1e-12, 'profile must walk from the mouth to the bottom')
  }
})

test('allowanceSideProfile joins the offset arc with almost no step when the wall offset is normal to the wall', () => {
  const g = asPreview(NORMAL)
  const points = allowanceSideProfile(g, 'right', 8)
  const wallEnd = points[1]
  const arcStart = points[2]
  // 仅剩快照按 0.001 mm 舍入槽口余量点带来的偏差
  assert.ok(Math.abs(wallEnd.z - arcStart.z) < 1e-3, `step = ${wallEnd.z - arcStart.z}`)
})

test('allowanceSideProfile mirrors the offset arc on the left side', () => {
  const g = asPreview(HORIZONTAL)
  const fillet = HORIZONTAL.leftFillet
  const points = allowanceSideProfile(g, 'left', 12)
  assert.equal(points.length, 12 + 3)
  assert.deepEqual(points[0], { z: g.zLeftAllowanceTop, r: g.dMajor / 2 })
  const wallEnd = points[1]
  const arcStart = points[2]
  assert.ok(Math.abs(wallEnd.r - fillet.allowanceWallTanR) < 1e-9)
  const slope = (g.zPointD - g.zPointB) / (g.dMinor / 2 - g.dMajor / 2)
  assert.ok(Math.abs(wallEnd.z - (g.zLeftAllowanceTop + (wallEnd.r - g.dMajor / 2) * slope)) < 1e-9)
  assert.ok(wallEnd.z - fillet.allowanceWallTanZ < -1e-3, 'left wall line ends left of the arc tangent')
  assert.deepEqual(arcStart, { z: fillet.allowanceWallTanZ, r: fillet.allowanceWallTanR })
  const last = points[points.length - 1]
  assert.ok(Math.abs(last.z - fillet.allowanceBotTanZ) < 1e-9)
  assert.ok(Math.abs(last.r - g.xTarget / 2) < 1e-9)
  for (const point of points.slice(2)) {
    const distance = Math.hypot(point.z - fillet.centerZ, point.r - fillet.centerR)
    assert.ok(Math.abs(distance - fillet.effectiveRadius) < 1e-9, `point ${JSON.stringify(point)} off the offset arc`)
  }
})

test('allowanceSideProfile normalizes the left arc start when the left wall is straight', () => {
  const g = asPreview(LEFT_STRAIGHT)
  const fillet = LEFT_STRAIGHT.leftFillet
  const outerR = g.dMajor / 2
  const bottomR = g.xTarget / 2
  assert.ok(fillet.radius > 0 && fillet.effectiveRadius > 0 && fillet.allowanceWallTanR < outerR)
  const points = allowanceSideProfile(g, 'left', 12)
  assert.equal(points.length, 12 + 3)
  assert.deepEqual(points[0], { z: g.zLeftAllowanceTop, r: outerR })
  for (let i = 0; i < points.length; i++) {
    const point = points[i]
    assert.ok(
      point.r >= bottomR - 1e-9 && point.r <= outerR + 1e-9,
      `point ${i} r=${point.r} leaves [${bottomR}, ${outerR}]`,
    )
    if (i > 0) {
      assert.ok(point.r <= points[i - 1].r + 1e-12, `point ${i} raises r from ${points[i - 1].r} to ${point.r}`)
    }
    if (i >= 2) {
      const distance = Math.hypot(point.z - fillet.centerZ, point.r - fillet.centerR)
      assert.ok(Math.abs(distance - fillet.effectiveRadius) < 1e-9, `point ${i} is ${distance} from the arc center`)
    }
  }
  const last = points[points.length - 1]
  assert.ok(Math.abs(last.z - fillet.centerZ) < 1e-9)
  assert.ok(Math.abs(last.r - bottomR) < 1e-9)
})

test('allowanceSideProfile starts at the outer diameter when the offset arc tangent lies above it', () => {
  const g = asPreview(LARGE_RIGHT)
  const fillet = LARGE_RIGHT.rightFillet
  const outerR = g.dMajor / 2
  const bottomR = g.xTarget / 2
  assert.ok(fillet.allowanceWallTanR > outerR, 'fixture must push the offset arc tangent above D1 / 2')
  const points = allowanceSideProfile(g, 'right', 24)
  assert.equal(points.length, 24 + 1)
  const gap = fillet.centerR - outerR
  const expectedTopZ = fillet.centerZ + Math.sqrt(fillet.effectiveRadius ** 2 - gap ** 2)
  assert.ok(Math.abs(points[0].z - expectedTopZ) < 1e-9, `first point z=${points[0].z}, want ${expectedTopZ}`)
  assert.ok(Math.abs(points[0].r - outerR) < 1e-9)
  for (let i = 0; i < points.length; i++) {
    const point = points[i]
    const distance = Math.hypot(point.z - fillet.centerZ, point.r - fillet.centerR)
    assert.ok(Math.abs(distance - fillet.effectiveRadius) < 1e-9, `point ${i} is ${distance} from the arc center`)
    assert.ok(
      point.r >= bottomR - 1e-9 && point.r <= outerR + 1e-9,
      `point ${i} r=${point.r} leaves [${bottomR}, ${outerR}]`,
    )
    if (i > 0) {
      assert.ok(point.r <= points[i - 1].r + 1e-12, `point ${i} raises r from ${points[i - 1].r} to ${point.r}`)
    }
  }
  const last = points[points.length - 1]
  assert.ok(Math.abs(last.z - fillet.centerZ) < 1e-9)
  assert.ok(Math.abs(last.r - bottomR) < 1e-9)
})
