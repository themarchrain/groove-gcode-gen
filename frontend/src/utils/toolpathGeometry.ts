import type { GeometryPreview } from '../types/cam'

export interface GeometryPoint {
  z: number
  r: number
}

export type ProfileSide = 'right' | 'left'

const DEFAULT_ARC_STEPS = 48

// 单侧黄色余量边界（从槽口外圆沿斜壁到槽底目标半径）：
// 余量圆弧有效半径为 0 时是直线；否则斜壁直线（与理论斜壁平行）走到等距圆弧上端切点的半径后，
// 按实际安全边界水平折入圆弧切点，再沿同心等距圆弧到槽底，保证虚线终点与每层 G01 的下切边界重合。
export function allowanceSideProfile(
  g: GeometryPreview,
  side: ProfileSide,
  arcSteps = DEFAULT_ARC_STEPS,
): GeometryPoint[] {
  const fillet = side === 'right' ? g.rightFillet : g.leftFillet
  const topZ = side === 'right' ? g.zRightAllowanceTop : g.zLeftAllowanceTop
  const bottomZ = side === 'right' ? g.zRightAllowanceBottom : g.zLeftAllowanceBottom
  const mouthZ = side === 'right' ? g.zPointA : g.zPointB
  const vertexZ = side === 'right' ? g.zPointC : g.zPointD
  const outerR = g.dMajor / 2
  const bottomR = g.xTarget / 2
  const points: GeometryPoint[] = [{ z: topZ, r: outerR }]
  if (!(fillet && fillet.effectiveRadius > 0)) {
    points.push({ z: bottomZ, r: bottomR })
    return points
  }

  const tanR = fillet.allowanceWallTanR
  const steps = Math.max(1, Math.round(arcSteps))
  const startAngleOf = (z: number, r: number) => {
    const angle = Math.atan2(r - fillet.centerR, z - fillet.centerZ)
    // 左直壁时 atan2 对 +0 返回 +π，需折回 -π 才能沿下半圆扫向槽底
    return side === 'left' && angle > -Math.PI / 2 ? angle - 2 * Math.PI : angle
  }
  const appendArc = (startAngle: number) => {
    const endAngle = -Math.PI / 2
    for (let i = 1; i <= steps; i++) {
      const angle = startAngle + ((endAngle - startAngle) * i) / steps
      points.push({
        z: fillet.centerZ + fillet.effectiveRadius * Math.cos(angle),
        r: fillet.centerR + fillet.effectiveRadius * Math.sin(angle),
      })
    }
  }
  if (tanR >= outerR) {
    // 余量圆角切点已到外圆或更高：从等距圆弧与外圆的交点起弧，不再画超出毛坯的斜壁段
    const gap = fillet.centerR - outerR
    const sideSign = side === 'right' ? 1 : -1
    const zTop = fillet.centerZ + sideSign * Math.sqrt(Math.max(0, fillet.effectiveRadius ** 2 - gap ** 2))
    points[0] = { z: zTop, r: outerR }
    appendArc(startAngleOf(zTop, outerR))
    return points
  }

  const slope = (vertexZ - mouthZ) / (g.dMinor / 2 - outerR)
  points.push({ z: topZ + (tanR - outerR) * slope, r: tanR })
  points.push({ z: fillet.allowanceWallTanZ, r: tanR })
  appendArc(startAngleOf(fillet.allowanceWallTanZ, tanR))
  return points
}
