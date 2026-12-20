package cam

import (
	"github.com/shopspring/decimal"

	"groove-gcode-gen/internal/model"
)

// cornerFillet 槽底单侧圆角的相切几何；半径为 0 时圆心与切点都退化为理论顶点。
type cornerFillet struct {
	side      int // 1 为右侧（圆心在理论顶点左侧），-1 为左侧
	radius    decimal.Decimal
	sinAlpha  decimal.Decimal
	cosAlpha  decimal.Decimal
	tangent   decimal.Decimal // 理论顶点到两切点的切线长
	centerZ   decimal.Decimal
	centerR   decimal.Decimal
	effRadius decimal.Decimal // 等距余量圆弧半径 max(R - a_side, 0)
	tanEffD   decimal.Decimal // 等距圆弧上端切点所在直径，低于它的层才按圆弧求边界
}

// buildFillets 按理论顶点口径算出左右底角圆角；L3、L4 始终指未倒圆时斜壁与槽底延长线的交点。
func buildFillets(p parsedParams) (right, left cornerFillet) {
	height := p.d1.Sub(p.d2).Div(two)
	bottomR := p.d2.Div(two)
	aSide := p.allowance.Div(two)
	xTarget := p.d2.Add(p.allowance)
	right = newCornerFillet(1, p.r1, p.l3.Sub(p.l1), height, p.l3.Neg(), bottomR, aSide, xTarget)
	left = newCornerFillet(-1, p.r2, p.l2.Sub(p.l4), height, p.l4.Neg(), bottomR, aSide, xTarget)
	return right, left
}

func newCornerFillet(side int, radius, deltaZ, height, vertexZ, bottomR, aSide, xTarget decimal.Decimal) cornerFillet {
	wallLen, err := deltaZ.Mul(deltaZ).Add(height.Mul(height)).Sqrt()
	if err != nil {
		return cornerFillet{side: side}
	}
	f := cornerFillet{
		side:     side,
		radius:   radius,
		sinAlpha: deltaZ.Div(wallLen),
		cosAlpha: height.Div(wallLen),
		centerR:  bottomR.Add(radius),
	}
	f.tangent = radius.Mul(height).Div(wallLen.Add(deltaZ))
	f.centerZ = vertexZ.Sub(decimal.NewFromInt(int64(side)).Mul(f.tangent))
	if radius.GreaterThan(aSide) {
		f.effRadius = radius.Sub(aSide)
	} else {
		f.effRadius = decimal.Zero
	}
	f.tanEffD = xTarget.Add(two.Mul(f.effRadius.Mul(one.Sub(f.sinAlpha))))
	return f
}

// boundZ 给出直径 x 所在层的安全边界：落在等距圆弧段时按同心圆求交，否则沿用斜壁直线边界 lineZ。
func (f cornerFillet) boundZ(x, lineZ decimal.Decimal) decimal.Decimal {
	if !f.effRadius.GreaterThan(decimal.Zero) || !x.LessThan(f.tanEffD) {
		return lineZ
	}
	gap := f.centerR.Sub(x.Div(two))
	radicand := f.effRadius.Mul(f.effRadius).Sub(gap.Mul(gap))
	if radicand.IsNegative() {
		radicand = decimal.Zero
	}
	root, err := radicand.Sqrt()
	if err != nil {
		return lineZ
	}
	return f.centerZ.Add(decimal.NewFromInt(int64(f.side)).Mul(root))
}

// preview 输出给前端画圆弧的快照，数值保留完整精度。
func (f cornerFillet) preview() model.CornerFilletPreview {
	side := decimal.NewFromInt(int64(f.side))
	radiusTan := f.radius.Mul(f.cosAlpha)
	radiusDrop := f.radius.Mul(f.sinAlpha)
	effTan := f.effRadius.Mul(f.cosAlpha)
	effDrop := f.effRadius.Mul(f.sinAlpha)
	return model.CornerFilletPreview{
		Radius:            floatOf(f.radius),
		CenterZ:           floatOf(f.centerZ),
		CenterR:           floatOf(f.centerR),
		WallTanZ:          floatOf(f.centerZ.Add(side.Mul(radiusTan))),
		WallTanR:          floatOf(f.centerR.Sub(radiusDrop)),
		BottomTanZ:        floatOf(f.centerZ),
		EffectiveRadius:   floatOf(f.effRadius),
		AllowanceWallTanZ: floatOf(f.centerZ.Add(side.Mul(effTan))),
		AllowanceWallTanR: floatOf(f.centerR.Sub(effDrop)),
		AllowanceBotTanZ:  floatOf(f.centerZ),
	}
}

func floatOf(d decimal.Decimal) float64 {
	f, _ := d.Float64()
	return f
}
