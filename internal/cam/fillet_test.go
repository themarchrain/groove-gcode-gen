package cam

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"groove-gcode-gen/internal/model"
)

// roundingSlack 是坐标按 0.01 mm 四舍五入（最大半步误差 0.005 mm）后仍允许的余量亏损
const roundingSlack = 5.001e-3

// polylineSlack 是成品圆弧用 4000 段折线逼近带来的矢高（R ≤ 8 时约 1e-7）
const polylineSlack = 1e-6

// 圆角算例都基于 TC-01，便于与无圆角基线逐层对照
func filletParams(r1, r2 string) model.GrooveParams {
	p := standardParams()
	p.R1, p.R2 = r1, r2
	return p
}

func asymmetricParams(r1, r2 string) model.GrooveParams {
	p := filletParams(r1, r2)
	p.L1, p.L3, p.L4, p.L2 = "2", "5", "40", "55"
	return p
}

func filletSweepCases() []struct {
	name   string
	params model.GrooveParams
} {
	steep := filletParams("5", "5")
	steep.L3, steep.L4 = "30", "32"
	vertical := filletParams("4", "4")
	vertical.L1, vertical.L3 = "5", "5"
	noAllowance := filletParams("5", "5")
	noAllowance.Allowance = "0"
	wideAllowance := filletParams("3", "3")
	wideAllowance.Allowance = "2.0"
	return []struct {
		name   string
		params model.GrooveParams
	}{
		{"对称 R1=R2=5", filletParams("5", "5")},
		{"单侧 R1=6", filletParams("6", "0")},
		{"不对称 R1=3 R2=8", filletParams("3", "8")},
		{"陡壁窄槽底", steep},
		{"右侧直壁", vertical},
		{"零余量", noAllowance},
		{"A=2.0", wideAllowance},
		{"TC-02 斜壁", asymmetricParams("3", "8")},
	}
}

func num(s string) float64 {
	if strings.TrimSpace(s) == "" {
		return 0
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		panic(err)
	}
	return v
}

type filletOracle struct {
	radius, eff, sin, cos, centerZ, centerR float64
}

// oracleFillet 按相切几何公式用浮点数独立算出单侧圆角；side 为 1 表示右侧（圆心在理论顶点左侧）
func oracleFillet(radius, height, vertexL, deltaZ, bottomR, aSide, side float64) (filletOracle, model.CornerFilletPreview) {
	wallLen := math.Sqrt(deltaZ*deltaZ + height*height)
	o := filletOracle{
		radius:  radius,
		sin:     deltaZ / wallLen,
		cos:     height / wallLen,
		centerZ: -vertexL - side*radius*height/(wallLen+deltaZ),
		centerR: bottomR + radius,
	}
	o.eff = math.Max(radius-aSide, 0)
	return o, model.CornerFilletPreview{
		Radius:            radius,
		CenterZ:           o.centerZ,
		CenterR:           o.centerR,
		WallTanZ:          o.centerZ + side*radius*o.cos,
		WallTanR:          o.centerR - radius*o.sin,
		BottomTanZ:        o.centerZ,
		EffectiveRadius:   o.eff,
		AllowanceWallTanZ: o.centerZ + side*o.eff*o.cos,
		AllowanceWallTanR: o.centerR - o.eff*o.sin,
		AllowanceBotTanZ:  o.centerZ,
	}
}

type grooveShape struct {
	d1, d2, l1, l3, l4, l2, w, aSide float64
	mode                             model.AllowanceMode
	right, left                      filletOracle
}

func shapeOf(p model.GrooveParams) grooveShape {
	height, bottomR := (num(p.D1)-num(p.D2))/2, num(p.D2)/2
	right, _ := oracleFillet(num(p.R1), height, num(p.L3), num(p.L3)-num(p.L1), bottomR, num(p.Allowance)/2, 1)
	left, _ := oracleFillet(num(p.R2), height, num(p.L4), num(p.L2)-num(p.L4), bottomR, num(p.Allowance)/2, -1)
	return grooveShape{
		d1: num(p.D1), d2: num(p.D2), l1: num(p.L1), l3: num(p.L3), l4: num(p.L4), l2: num(p.L2),
		w: num(p.W), aSide: num(p.Allowance) / 2, mode: p.AllowanceMode, right: right, left: left,
	}
}

func (s grooveShape) side(one float64) filletOracle {
	if one > 0 {
		return s.right
	}
	return s.left
}

// oracleWall 给出某一层直径 x 下单侧安全边界的 Z：进入等距圆弧段按同心圆求交，否则沿用斜壁直线
func (s grooveShape) oracleWall(x, side float64) float64 {
	o := s.side(side)
	t := (s.d1 - x) / (s.d1 - s.d2)
	var zNom float64
	if side > 0 {
		zNom = -(s.l1 + t*(s.l3-s.l1))
	} else {
		zNom = -(s.l2 - t*(s.l2-s.l4))
	}
	offset := s.aSide
	if s.mode == model.AllowanceNormal {
		offset = s.aSide / o.cos
	}
	r := x / 2
	if o.eff > 0 && r < s.d2/2+s.aSide+o.eff*(1-o.sin) {
		return o.centerZ + side*math.Sqrt(math.Max(0, o.eff*o.eff-(o.centerR-r)*(o.centerR-r)))
	}
	return zNom - side*offset
}

func (s grooveShape) oracleBounds(x float64) (zRight, zLeft float64) {
	return s.oracleWall(x, 1), s.oracleWall(x, -1)
}

// finishedSide 返回一侧成品轮廓的折线（槽口 → 斜壁 → 圆弧 → 槽底中点）；折线位于圆弧靠槽内一侧，算出的间隙只会偏保守
func (s grooveShape) finishedSide(side float64) [][2]float64 {
	outerR, bottomR := s.d1/2, s.d2/2
	o := s.side(side)
	mouthL, vertexL := s.l1, s.l3
	if side < 0 {
		mouthL, vertexL = s.l2, s.l4
	}
	mouth := [2]float64{-mouthL, outerR}
	mid := [2]float64{-(s.l3 + s.l4) / 2, bottomR}
	if o.radius <= 0 {
		return [][2]float64{mouth, {-vertexL, bottomR}, mid}
	}
	const steps = 4000
	alpha := math.Asin(o.sin)
	// arc[0] 为槽底切点 B，arc[steps] 为斜壁切点 W；两侧都按 W → B 的走向取点
	arc := make([][2]float64, 0, steps+1)
	for i := 0; i <= steps; i++ {
		theta := -math.Pi/2 + side*(math.Pi/2-alpha)*float64(i)/steps
		arc = append(arc, [2]float64{o.centerZ + o.radius*math.Cos(theta), o.centerR + o.radius*math.Sin(theta)})
	}
	pts := make([][2]float64, 0, steps+3)
	pts = append(pts, mouth)
	for i := len(arc) - 1; i >= 0; i-- {
		pts = append(pts, arc[i])
	}
	return append(pts, mid)
}

func distanceToPolyline(pt [2]float64, pts [][2]float64) float64 {
	best := math.Inf(1)
	for i := 1; i < len(pts); i++ {
		ax, ay := pts[i-1][0], pts[i-1][1]
		bx, by := pts[i][0], pts[i][1]
		dx, dy := bx-ax, by-ay
		t := 0.0
		if den := dx*dx + dy*dy; den > 0 {
			t = math.Max(0, math.Min(1, ((pt[0]-ax)*dx+(pt[1]-ay)*dy)/den))
		}
		best = math.Min(best, math.Hypot(pt[0]-(ax+t*dx), pt[1]-(ay+t*dy)))
	}
	return best
}

// inArcSpan 判断刃口点是否落在成品圆弧的角域内，只有这时「到圆心距离 ≤ Rk - A/2」才是必须满足的约束
func inArcSpan(o filletOracle, side, z, r float64) bool {
	if o.eff <= 0 {
		return false
	}
	theta := math.Atan2(r-o.centerR, z-o.centerZ)
	alpha := math.Asin(o.sin)
	const tol = 1e-9
	if side > 0 {
		return theta >= -math.Pi/2-tol && theta <= -alpha+tol
	}
	return theta >= -(math.Pi-alpha)-tol && theta <= -math.Pi/2+tol
}

func requiredClearance(s grooveShape, side float64) float64 {
	if s.mode == model.AllowanceNormal {
		return s.aSide
	}
	return s.aSide * s.side(side).cos
}

// assertEdgeClear 校验单个刃口点：到成品轮廓的距离不小于应留余量；落在圆弧角域时到圆心距离不超过等距圆弧半径
func assertEdgeClear(t *testing.T, ctx string, s grooveShape, side, z, r, slack float64) {
	t.Helper()
	pt := [2]float64{z, r}
	if clear := distanceToPolyline(pt, s.finishedSide(side)); clear < requiredClearance(s, side)-slack {
		t.Fatalf("%s: edge (%.4f, %.4f) clears the finished profile by %.6f, want ≥ %.6f", ctx, z, r, clear, requiredClearance(s, side))
	}
	o := s.side(side)
	if inArcSpan(o, side, z, r) {
		if dist := math.Hypot(z-o.centerZ, r-o.centerR); dist > o.eff+slack {
			t.Fatalf("%s: edge (%.4f, %.4f) inside the arc span is %.6f from the arc center, want ≤ %.6f", ctx, z, r, dist, o.eff)
		}
	}
}

func assertFilletPreview(t *testing.T, name string, got, want model.CornerFilletPreview) {
	t.Helper()
	pairs := []struct {
		field string
		got   float64
		want  float64
	}{
		{"Radius", got.Radius, want.Radius},
		{"CenterZ", got.CenterZ, want.CenterZ},
		{"CenterR", got.CenterR, want.CenterR},
		{"WallTanZ", got.WallTanZ, want.WallTanZ},
		{"WallTanR", got.WallTanR, want.WallTanR},
		{"BottomTanZ", got.BottomTanZ, want.BottomTanZ},
		{"EffectiveRadius", got.EffectiveRadius, want.EffectiveRadius},
		{"AllowanceWallTanZ", got.AllowanceWallTanZ, want.AllowanceWallTanZ},
		{"AllowanceWallTanR", got.AllowanceWallTanR, want.AllowanceWallTanR},
		{"AllowanceBotTanZ", got.AllowanceBotTanZ, want.AllowanceBotTanZ},
	}
	for _, pair := range pairs {
		if !approx(pair.got, pair.want, 1e-9) {
			t.Fatalf("%s fillet %s = %v, want %v", name, pair.field, pair.got, pair.want)
		}
	}
}

func TestFilletZeroRadiusMatchesStraightBottomOutput(t *testing.T) {
	cases := map[string]struct {
		params model.GrooveParams
		lines  int
		sha    string
	}{
		// sha 为无圆角直底基线对同一算例输出的 SHA-256
		"TC-01": {filletParams("", ""), 1593, "06cf74ad99f1e212b11a483c2f02a71ef009261b4bdd41470d92ddcb4af01ad4"},
		"TC-02": {asymmetricParams("", ""), 1083, "732aeb64f8e766ede3db2f57166ddbca56417d566128a06fce06fd0267b3c1b9"},
	}
	vertexZ := map[string][2]float64{"TC-01": {-6, -68}, "TC-02": {-5, -40}}
	for name, c := range cases {
		for _, radius := range []string{"0", "   ", ""} {
			p := c.params
			p.R1, p.R2 = radius, radius
			res := Calculate(p)
			assertValid(t, res)
			if len(res.Issues) != 0 {
				t.Fatalf("%s R=%q should not emit issues: %+v", name, radius, res.Issues)
			}
			if len(res.GCodeLines) != c.lines {
				t.Fatalf("%s R=%q produced %d lines, want %d", name, radius, len(res.GCodeLines), c.lines)
			}
			sum := sha256.Sum256([]byte(res.GCodeText))
			if got := hex.EncodeToString(sum[:]); got != c.sha {
				t.Fatalf("%s R=%q output sha256 = %s, want %s", name, radius, got, c.sha)
			}
			zc, zd := vertexZ[name][0], vertexZ[name][1]
			assertFilletPreview(t, name+" right", res.Geometry.RightFillet, model.CornerFilletPreview{
				CenterZ: zc, CenterR: 13.5, WallTanZ: zc, WallTanR: 13.5, BottomTanZ: zc,
				AllowanceWallTanZ: zc, AllowanceWallTanR: 13.5, AllowanceBotTanZ: zc,
			})
			assertFilletPreview(t, name+" left", res.Geometry.LeftFillet, model.CornerFilletPreview{
				CenterZ: zd, CenterR: 13.5, WallTanZ: zd, WallTanR: 13.5, BottomTanZ: zd,
				AllowanceWallTanZ: zd, AllowanceWallTanR: 13.5, AllowanceBotTanZ: zd,
			})
		}
	}
}

func TestFilletPreviewMatchesTangentGeometry(t *testing.T) {
	// (D1, D2, L1, L3, L4, L2, A) = (50.5, 27, 2, 5, 40, 55, 0.4)，左右斜壁跨度分别为 3 与 15
	res := Calculate(asymmetricParams("5", "3"))
	assertValid(t, res)
	right, rightPreview := oracleFillet(5, 11.75, 5, 3, 13.5, 0.2, 1)
	left, leftPreview := oracleFillet(3, 11.75, 40, 15, 13.5, 0.2, -1)
	assertFilletPreview(t, "right", res.Geometry.RightFillet, rightPreview)
	assertFilletPreview(t, "left", res.Geometry.LeftFillet, leftPreview)

	// 斜壁切点要落在理论斜壁直线上；槽底切点的半径等于 D2/2
	walls := map[string][][2]float64{
		"right": {{-2, 25.25}, {-5, 13.5}},
		"left":  {{-55, 25.25}, {-40, 13.5}},
	}
	for name, pair := range map[string]struct {
		o filletOracle
		f model.CornerFilletPreview
	}{
		"right": {right, res.Geometry.RightFillet},
		"left":  {left, res.Geometry.LeftFillet},
	} {
		if dist := math.Hypot(pair.f.WallTanZ-pair.f.CenterZ, pair.f.WallTanR-pair.f.CenterR); !approx(dist, pair.o.radius, 1e-9) {
			t.Fatalf("%s wall tangent is %.9f from the center, want %.9f", name, dist, pair.o.radius)
		}
		if off := distanceToPolyline([2]float64{pair.f.WallTanZ, pair.f.WallTanR}, walls[name]); off > 1e-9 {
			t.Fatalf("%s wall tangent is %.9f off the straight wall", name, off)
		}
		if !approx(pair.f.CenterR-pair.f.Radius, 13.5, 1e-9) {
			t.Fatalf("%s bottom tangent radius = %v, want 13.5", name, pair.f.CenterR-pair.f.Radius)
		}
	}
}

func TestWallBoundsFollowsOffsetArcs(t *testing.T) {
	for _, c := range filletSweepCases() {
		for _, mode := range []model.AllowanceMode{model.AllowanceHorizontal, model.AllowanceNormal} {
			ctx := fmt.Sprintf("%s/%s", c.name, mode)
			p := c.params
			p.AllowanceMode = mode
			parsed, _, hasError := validate(p)
			if hasError {
				t.Fatalf("%s: params rejected", ctx)
			}
			offsetRight, offsetLeft := computeOffsets(parsed)
			shape := shapeOf(p)
			shape.mode = mode
			xTarget := parsed.d2.Add(parsed.allowance)
			steps := 2000
			for i := 0; i <= steps; i++ {
				x := xTarget.Add(parsed.d1.Sub(xTarget).Mul(decimal.NewFromInt(int64(i))).Div(decimal.NewFromInt(int64(steps))))
				xF, _ := x.Float64()
				zLeft, zRight := wallBounds(x, parsed, offsetRight, offsetLeft)
				wantRight, wantLeft := shape.oracleBounds(xF)
				zRightF, _ := zRight.Float64()
				zLeftF, _ := zLeft.Float64()
				if !approx(zRightF, wantRight, 1e-9) || !approx(zLeftF, wantLeft, 1e-9) {
					t.Fatalf("%s: X=%.6f bounds = [%.9f, %.9f], want [%.9f, %.9f]", ctx, xF, zLeftF, zRightF, wantLeft, wantRight)
				}
				assertEdgeClear(t, ctx, shape, 1, zRightF, xF/2, polylineSlack)
				assertEdgeClear(t, ctx, shape, -1, zLeftF, xF/2, polylineSlack)
			}

			// 等距圆弧与斜壁直线在切点处的接缝：法向偏置相切，水平偏置留出 (A/2)(1 - cos α)/cos α 的水平差
			eps := decimal.RequireFromString("0.000000001")
			sides := []struct {
				one  float64
				f    cornerFillet
				o    filletOracle
				sign float64
			}{{1, parsed.rightFillet, shape.right, 1}, {-1, parsed.leftFillet, shape.left, -1}}
			for _, side := range sides {
				if side.o.eff <= 0 {
					continue
				}
				belowL, belowR := wallBounds(side.f.tanEffD.Sub(eps), parsed, offsetRight, offsetLeft)
				aboveL, aboveR := wallBounds(side.f.tanEffD.Add(eps), parsed, offsetRight, offsetLeft)
				gap := aboveR.Sub(belowR)
				if side.one < 0 {
					gap = belowL.Sub(aboveL)
				}
				gapF, _ := gap.Float64()
				want := 0.0
				if mode == model.AllowanceHorizontal {
					want = shape.aSide * (1 - side.o.cos) / side.o.cos
				}
				if !approx(gapF, want, 1e-6) {
					t.Fatalf("%s: junction step = %.9f, want %.9f", ctx, gapF, want)
				}
			}
		}
	}
}

func TestSymmetricFilletsNarrowLayersInsideArcZone(t *testing.T) {
	base := Calculate(filletParams("0", "0"))
	res := Calculate(filletParams("5", "5"))
	assertValid(t, res)
	if len(res.Layers) != len(base.Layers) {
		t.Fatalf("layer counts = %d/%d, want equal", len(res.Layers), len(base.Layers))
	}
	entered := 0
	narrowed := 0
	for i := range res.Layers {
		l, b := res.Layers[i], base.Layers[i]
		if l.ZRightBound > b.ZRightBound+1e-9 || l.ZLeftBound < b.ZLeftBound-1e-9 {
			t.Fatalf("layer %d bounds [%v, %v] are wider than the sharp-corner baseline [%v, %v]", l.LayerIndex, l.ZLeftBound, l.ZRightBound, b.ZLeftBound, b.ZRightBound)
		}
		rightInArc := l.TargetX < 2*res.Geometry.RightFillet.AllowanceWallTanR
		leftInArc := l.TargetX < 2*res.Geometry.LeftFillet.AllowanceWallTanR
		if rightInArc {
			if l.ZRightBound > b.ZRightBound+1e-9 {
				t.Fatalf("layer %d is inside the right arc zone but its right bound %v is wider than %v", l.LayerIndex, l.ZRightBound, b.ZRightBound)
			}
			if l.ZRightBound < b.ZRightBound-1e-9 {
				narrowed++
			}
			entered++
		} else if !approx(l.ZRightBound, b.ZRightBound, 1e-9) {
			t.Fatalf("layer %d right bound %v should match the baseline %v above the arc zone", l.LayerIndex, l.ZRightBound, b.ZRightBound)
		}
		if leftInArc {
			if l.ZLeftBound < b.ZLeftBound-1e-9 {
				t.Fatalf("layer %d is inside the left arc zone but its left bound %v is wider than %v", l.LayerIndex, l.ZLeftBound, b.ZLeftBound)
			}
			if l.ZLeftBound > b.ZLeftBound+1e-9 {
				narrowed++
			}
			entered++
		} else if !approx(l.ZLeftBound, b.ZLeftBound, 1e-9) {
			t.Fatalf("layer %d left bound %v should match the baseline %v above the arc zone", l.LayerIndex, l.ZLeftBound, b.ZLeftBound)
		}
	}
	if entered == 0 || narrowed == 0 {
		t.Fatal("no layer showed narrower bounds inside the arc zone")
	}
}

func TestFilletsApplyToEachSideIndependently(t *testing.T) {
	base := Calculate(filletParams("0", "0"))
	rightOnly := Calculate(filletParams("6", "0"))
	leftOnly := Calculate(filletParams("0", "8"))
	both := Calculate(filletParams("6", "8"))
	for _, res := range []*model.CalculateResult{&rightOnly, &leftOnly, &both} {
		assertValid(t, *res)
		if len(res.Layers) != len(base.Layers) {
			t.Fatalf("layer count = %d, want %d", len(res.Layers), len(base.Layers))
		}
	}
	differRight, differLeft := 0, 0
	for i := range both.Layers {
		b, r, l, x := base.Layers[i], rightOnly.Layers[i], leftOnly.Layers[i], both.Layers[i]
		if x.ZRightBound != r.ZRightBound || x.ZLeftBound != l.ZLeftBound {
			t.Fatalf("layer %d: combined bounds [%v, %v] != single-side bounds [%v, %v]", x.LayerIndex, x.ZLeftBound, x.ZRightBound, l.ZLeftBound, r.ZRightBound)
		}
		if r.ZLeftBound != b.ZLeftBound || l.ZRightBound != b.ZRightBound {
			t.Fatalf("layer %d: a one-sided fillet moved the opposite bound", x.LayerIndex)
		}
		if r.ZRightBound != b.ZRightBound {
			differRight++
		}
		if l.ZLeftBound != b.ZLeftBound {
			differLeft++
		}
	}
	if differRight == 0 || differLeft == 0 {
		t.Fatalf("layers changed by the fillets = %d/%d, want both non-zero", differRight, differLeft)
	}
}

func TestFilletWithinAllowanceFallsBackToStraightWall(t *testing.T) {
	p := filletParams("0", "0")
	p.Allowance = "2.0"
	base := Calculate(p)
	assertValid(t, base)
	q := p
	for _, radius := range []string{"0.8", "1.0", "   "} {
		q.R1 = radius
		res := Calculate(q)
		assertValid(t, res)
		if res.Geometry.RightFillet.EffectiveRadius != 0 {
			t.Fatalf("R1=%q effective radius = %v, want 0", radius, res.Geometry.RightFillet.EffectiveRadius)
		}
		if res.GCodeText != base.GCodeText {
			t.Fatalf("R1=%q within the allowance changed the G-code output", radius)
		}
		for i, layer := range res.Layers {
			if layer != base.Layers[i] {
				t.Fatalf("R1=%q layer %d = %+v, want %+v", radius, i+1, layer, base.Layers[i])
			}
			for _, v := range []float64{layer.TargetX, layer.RetractX, layer.ZLeftBound, layer.ZRightBound, layer.ZProgMin, layer.ZProgMax, layer.ZMid, layer.AvailableW} {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("R1=%q layer %d has a non-finite value: %+v", radius, i+1, layer)
				}
			}
		}
	}

	q.R1 = "1.2"
	res := Calculate(q)
	assertValid(t, res)
	if !approx(res.Geometry.RightFillet.EffectiveRadius, 0.2, 1e-9) {
		t.Fatalf("R1=1.2 effective radius = %v, want 0.2", res.Geometry.RightFillet.EffectiveRadius)
	}
	if res.GCodeText == base.GCodeText {
		t.Fatal("R1=1.2 exceeds A/2 and must narrow the arc-zone layers")
	}
	changed := 0
	for i, layer := range res.Layers {
		if layer.TargetX < 2*res.Geometry.RightFillet.AllowanceWallTanR {
			changed++
			if !(layer.ZRightBound < base.Layers[i].ZRightBound-1e-6) {
				t.Fatalf("layer %d inside the arc zone keeps the straight-wall bound %v", i+1, layer.ZRightBound)
			}
		} else if layer.ZRightBound != base.Layers[i].ZRightBound {
			t.Fatalf("layer %d above the arc zone changed", i+1)
		}
	}
	if changed == 0 {
		t.Fatal("no layer reached the arc zone")
	}
}

func TestFilletProgramsNeverGougeFinishedProfile(t *testing.T) {
	for _, c := range filletSweepCases() {
		for _, mode := range []model.AllowanceMode{model.AllowanceHorizontal, model.AllowanceNormal} {
			ctx := fmt.Sprintf("%s/%s", c.name, mode)
			p := c.params
			p.AllowanceMode = mode
			res := Calculate(p)
			assertValid(t, res)
			assertProgramConsistent(t, res, 0)
			shape := shapeOf(p)
			shape.mode = mode
			cuts := 0
			for _, st := range res.Steps {
				if st.MoveType != model.MoveG01 {
					continue
				}
				cuts++
				r := st.ToX / 2
				assertEdgeClear(t, ctx, shape, 1, st.ToZ+shape.w, r, roundingSlack)
				assertEdgeClear(t, ctx, shape, -1, st.ToZ, r, roundingSlack)
			}
			if cuts != res.TotalCuts {
				t.Fatalf("%s: G01 steps = %d, total cuts = %d", ctx, cuts, res.TotalCuts)
			}
		}
	}
}

func TestFilletNarrowedBottomTruncatesDeepLayers(t *testing.T) {
	cases := []struct {
		name       string
		r1, r2     string
		layers     int
		lastTarget float64
	}{
		{"对称小圆角", "1", "1", 22, 28.5},
		{"仅右侧圆角", "6", "0", 22, 28.5},
	}
	for _, c := range cases {
		p := filletParams(c.r1, c.r2)
		p.L3, p.L4 = "23.5", "26.5"
		p.ProgramFooter = "M05\nM09\nM30"
		res := Calculate(p)
		assertValid(t, res)
		assertProgramConsistent(t, res, 0)
		if !res.Truncated {
			t.Fatalf("%s: expected truncated=true", c.name)
		}
		if res.LayerCount != c.layers || len(res.Layers) != c.layers {
			t.Fatalf("%s: layer count = %d/%d, want %d", c.name, res.LayerCount, len(res.Layers), c.layers)
		}
		if last := res.Layers[len(res.Layers)-1]; !approx(last.TargetX, c.lastTarget, 1e-9) {
			t.Fatalf("%s: last target X = %v, want %v", c.name, last.TargetX, c.lastTarget)
		}
		is, ok := issueByCode(res.Issues, "WARN_DEEP_LAYER_TRUNCATED")
		if !ok {
			t.Fatalf("%s: missing WARN_DEEP_LAYER_TRUNCATED: %+v", c.name, res.Issues)
		}
		if is.Level != model.LevelWarning || is.Field != "w" {
			t.Fatalf("%s: truncation issue = %+v", c.name, is)
		}
		wantPrefix := fmt.Sprintf("第 %d 层（目标直径 X%s）可用槽宽 ", c.layers+1, formatCoord(decimal.NewFromFloat(c.lastTarget-1)))
		if !strings.HasPrefix(is.Message, wantPrefix) || !strings.HasSuffix(is.Message, " mm 小于刀宽 W，已自动停止更深层切削") {
			t.Fatalf("%s: truncation message = %q, want prefix %q", c.name, is.Message, wantPrefix)
		}
		var width float64
		if _, err := fmt.Sscanf(strings.TrimSuffix(strings.TrimPrefix(is.Message, wantPrefix), " mm 小于刀宽 W，已自动停止更深层切削"), "%f", &width); err != nil || width >= 4 {
			t.Fatalf("%s: truncated width not below W: %q", c.name, is.Message)
		}
		for _, layer := range res.Layers {
			if layer.AvailableW < 4-1e-9 {
				t.Fatalf("%s: layer %d kept a %.3f mm slot narrower than W", c.name, layer.LayerIndex, layer.AvailableW)
			}
		}
		for _, line := range res.GCodeLines {
			if strings.HasPrefix(line, "G01 X27.") {
				t.Fatalf("%s: unexpected cut into the truncated depth: %q", c.name, line)
			}
		}
		n := len(res.GCodeLines)
		wantTail := []string{"G00 X150.5", "G00 Z100.0", "M05", "M09", "M30"}
		for i, want := range wantTail {
			if res.GCodeLines[n-len(wantTail)+i] != want {
				t.Fatalf("%s: tail = %q, want %q", c.name, res.GCodeLines[n-len(wantTail):], wantTail)
			}
		}
	}
}

func TestFilletValidationErrors(t *testing.T) {
	steep := filletParams("6", "6")
	steep.L3, steep.L4 = "30", "32"
	cases := []struct {
		name    string
		params  model.GrooveParams
		field   string
		code    string
		message string
	}{
		{"R1 为负", filletParams("-0.1", ""), "r1", "ERR_R1_NON_NEG", "右底圆弧 R1 不能为负数"},
		{"R2 为负", filletParams("", "-1"), "r2", "ERR_R2_NON_NEG", "左底圆弧 R2 不能为负数"},
		{"R1 非数字", filletParams("abc", ""), "r1", "ERR_PARSE_DECIMAL", "请输入有效的数值"},
		{"R1 超出右斜壁", filletParams("16", ""), "r1", "ERR_R1_EXCEEDS_WALL", "右底圆弧 R1 过大，切点已超出右斜壁范围，请减小 R1"},
		{"R2 超出左斜壁", filletParams("", "16"), "r2", "ERR_R2_EXCEEDS_WALL", "左底圆弧 R2 过大，切点已超出左斜壁范围，请减小 R2"},
		{"左右圆弧槽底交叉", steep, "r1", "ERR_BOTTOM_ARCS_OVERLAP", "槽底左右圆弧 R1、R2 相交（所需槽底跨度超过 L4 - L3），请减小圆弧半径或增大槽底宽度"},
	}
	for _, c := range cases {
		res := Calculate(c.params)
		if res.Valid {
			t.Fatalf("%s: expected an invalid result", c.name)
		}
		is, ok := issueByCode(res.Issues, c.code)
		if !ok {
			t.Fatalf("%s: missing %s: %+v", c.name, c.code, res.Issues)
		}
		if is.Level != model.LevelError || is.Field != c.field || is.Message != c.message {
			t.Fatalf("%s: issue = %+v, want {error %s %s %s}", c.name, is, c.field, c.code, c.message)
		}
		same := 0
		for _, other := range res.Issues {
			if other.Code == c.code {
				same++
			}
			if other.Code == "ERR_BOTTOM_ARCS_OVERLAP" && c.code != "ERR_BOTTOM_ARCS_OVERLAP" {
				t.Fatalf("%s: overlap error reported alongside a wall error: %+v", c.name, res.Issues)
			}
		}
		if same != 1 {
			t.Fatalf("%s: %s reported %d times, want once", c.name, c.code, same)
		}
		if len(res.Steps) != 0 || len(res.GCodeLines) != 0 || res.GCodeText != "" || res.Geometry != nil || len(res.Layers) != 0 || res.TotalCuts != 0 {
			t.Fatalf("%s: stale result not cleared: steps=%d lines=%d layers=%d", c.name, len(res.Steps), len(res.GCodeLines), len(res.Layers))
		}
	}

	// 左右圆弧在槽底恰好相切（T1 + T2 == L4 - L3）合法通过；直壁下切线长等于半径，便于取到等号
	tangent := filletParams("3.5", "1.5")
	tangent.L1, tangent.L3, tangent.L4, tangent.L2 = "5", "5", "10", "10"
	res := Calculate(tangent)
	assertValid(t, res)
	for _, is := range res.Issues {
		if is.Code == "ERR_BOTTOM_ARCS_OVERLAP" {
			t.Fatalf("tangent arcs rejected: %+v", res.Issues)
		}
	}
	if !approx(res.Geometry.RightFillet.CenterZ, res.Geometry.LeftFillet.CenterZ, 1e-9) {
		t.Fatalf("tangent arcs should share the bottom tangent point: %v vs %v", res.Geometry.RightFillet.CenterZ, res.Geometry.LeftFillet.CenterZ)
	}
	tangent.R2 = "1.501"
	if _, ok := issueByCode(Calculate(tangent).Issues, "ERR_BOTTOM_ARCS_OVERLAP"); !ok {
		t.Fatal("arcs crossing by 0.001 mm should be rejected")
	}
}

func TestFilletTopWidthTooNarrow(t *testing.T) {
	shallow := model.GrooveParams{
		D1: "50", D2: "40", L1: "0", L3: "0", L4: "5", L2: "6.5", R1: "0", R2: "0",
		W:             "4",
		LayerDepth:    "8",
		StepOver:      "3",
		Allowance:     "1",
		Feed:          "0.1",
		ZStart:        "3.0",
		AllowanceMode: model.AllowanceHorizontal,
		SafeRetract:   true,
	}
	assertValid(t, Calculate(shallow))

	// 圆弧延伸到首层：X42 处右边界从 -0.5 收到 -1.5，可用槽宽 4.3 降到 3.3，小于刀宽 4
	shallow.R1 = "3"
	res := Calculate(shallow)
	is, ok := issueByCode(res.Issues, "ERR_TOP_WIDTH_TOO_NARROW")
	if !ok {
		t.Fatalf("missing ERR_TOP_WIDTH_TOO_NARROW: %+v", res.Issues)
	}
	if res.Valid || is.Field != "w" || is.Level != model.LevelError {
		t.Fatalf("top width issue = %+v, valid = %v", is, res.Valid)
	}
}
