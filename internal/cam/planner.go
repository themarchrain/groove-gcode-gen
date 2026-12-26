package cam

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"

	"groove-gcode-gen/internal/model"
)

const maxTotalSteps = 100000

// programLines 按 CRLF / LF 拆分程序头或程序尾，逐行去掉首尾空白并忽略空行。
func programLines(text string) []string {
	var lines []string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

type stepEmitter struct {
	steps      []model.ToolStep
	lines      []string
	curZ       decimal.Decimal
	curX       decimal.Decimal
	hasPos     bool
	feedTxt    string
	lineOffset int
}

// lineOffset 为程序头行数，刀步行号从 lineOffset + 1 起，与最终 G 代码的 1-based 行号保持一致。
func newStepEmitter(feedTxt string, lineOffset int) *stepEmitter {
	return &stepEmitter{feedTxt: feedTxt, lineOffset: lineOffset}
}

func (e *stepEmitter) emit(moveType model.MoveType, phase string, layerIndex int, toZ, toX decimal.Decimal) bool {
	z := round2(toZ)
	x := round2(toX)
	if e.hasPos && z.Equal(e.curZ) && x.Equal(e.curX) {
		return true
	}
	if len(e.steps) >= maxTotalSteps {
		return false
	}

	fromZ, fromX := decimal.Zero, decimal.Zero
	if e.hasPos {
		fromZ, fromX = e.curZ, e.curX
	}

	parts := []string{string(moveType)}
	if moveType == model.MoveG00 {
		if !e.hasPos || !x.Equal(fromX) {
			parts = append(parts, "X"+formatCoord(x))
		}
		if !e.hasPos || !z.Equal(fromZ) {
			parts = append(parts, "Z"+formatCoord(z))
		}
	} else {
		parts = append(parts, "X"+formatCoord(x))
		if !e.hasPos || !z.Equal(fromZ) {
			parts = append(parts, "Z"+formatCoord(z))
		}
		parts = append(parts, "F"+e.feedTxt)
	}
	line := strings.Join(parts, " ")

	fromZF, _ := fromZ.Float64()
	fromXF, _ := fromX.Float64()
	toZF, _ := z.Float64()
	toXF, _ := x.Float64()
	idx := len(e.steps)
	e.steps = append(e.steps, model.ToolStep{
		Index:      idx,
		LineNumber: e.lineOffset + idx + 1,
		LayerIndex: layerIndex,
		MoveType:   moveType,
		Phase:      phase,
		FromZ:      fromZF,
		FromX:      fromXF,
		ToZ:        toZF,
		ToX:        toXF,
		GCodeLine:  line,
	})
	e.lines = append(e.lines, line)
	e.curZ, e.curX, e.hasPos = z, x, true
	return true
}

func stepLimitExceededResult() model.CalculateResult {
	return model.CalculateResult{
		Valid: false,
		Issues: []model.ValidationIssue{
			{
				Level:   model.LevelError,
				Field:   "",
				Code:    "ERR_STEP_LIMIT_EXCEEDED",
				Message: "刀路总步数超过 100,000 步安全上限，请增大每层切深 n 或横向步距 S 后重试",
			},
		},
	}
}

func computeOffsets(p parsedParams) (offsetRight, offsetLeft decimal.Decimal) {
	aSide := p.allowance.Div(two)
	if p.mode != model.AllowanceNormal {
		return aSide, aSide
	}
	deltaR := p.d1.Sub(p.d2).Div(two)
	if !deltaR.GreaterThan(decimal.Zero) {
		return aSide, aSide
	}
	cosFactor := func(deltaZ decimal.Decimal) decimal.Decimal {
		if !deltaZ.GreaterThan(decimal.Zero) {
			return one
		}
		ratio := deltaZ.Div(deltaR)
		root, err := one.Add(ratio.Mul(ratio)).Sqrt()
		if err != nil {
			return one
		}
		return root
	}
	return aSide.Mul(cosFactor(p.l3.Sub(p.l1))), aSide.Mul(cosFactor(p.l2.Sub(p.l4)))
}

func nominalWalls(x decimal.Decimal, p parsedParams) (zLeftNom, zRightNom decimal.Decimal) {
	t := p.d1.Sub(x).Div(p.d1.Sub(p.d2))
	zRightNom = p.l1.Add(t.Mul(p.l3.Sub(p.l1))).Neg()
	zLeftNom = p.l2.Sub(t.Mul(p.l2.Sub(p.l4))).Neg()
	return zLeftNom, zRightNom
}

func wallBounds(x decimal.Decimal, p parsedParams, offsetRight, offsetLeft decimal.Decimal) (zLeftBound, zRightBound decimal.Decimal) {
	zLeftNom, zRightNom := nominalWalls(x, p)
	zRightBound = p.rightFillet.boundZ(x, zRightNom.Sub(offsetRight))
	zLeftBound = p.leftFillet.boundZ(x, zLeftNom.Add(offsetLeft))
	return zLeftBound, zRightBound
}

func retractDiameter(xTarget, xPrev decimal.Decimal, p parsedParams) decimal.Decimal {
	base := xTarget.Add(two)
	if base.GreaterThan(xPrev) {
		return base
	}
	if p.safeRetract {
		return xPrev.Add(two)
	}
	return base
}

func buildGeometryPreview(p parsedParams, xTarget, offsetRight, offsetLeft decimal.Decimal) *model.GeometryPreview {
	zRightTop := p.l1.Neg().Sub(offsetRight)
	zLeftTop := p.l2.Neg().Add(offsetLeft)
	zLeftBottom, zRightBottom := wallBounds(xTarget, p, offsetRight, offsetLeft)
	return &model.GeometryPreview{
		DMajor:                coordFloat(p.d1),
		DMinor:                coordFloat(p.d2),
		XTarget:               coordFloat(xTarget),
		ZPointA:               coordFloat(p.l1.Neg()),
		ZPointB:               coordFloat(p.l2.Neg()),
		ZPointC:               coordFloat(p.l3.Neg()),
		ZPointD:               coordFloat(p.l4.Neg()),
		ZRightAllowanceTop:    coordFloat(zRightTop),
		ZLeftAllowanceTop:     coordFloat(zLeftTop),
		ZRightAllowanceBottom: coordFloat(zRightBottom),
		ZLeftAllowanceBottom:  coordFloat(zLeftBottom),
		ToolWidth:             coordFloat(p.w),
		ZStart:                coordFloat(p.zStart),
		RightFillet:           p.rightFillet.preview(),
		LeftFillet:            p.leftFillet.preview(),
	}
}

// Calculate 校验参数并生成刀路与 G 代码
func Calculate(params model.GrooveParams) model.CalculateResult {
	p, issues, hasError := validate(params)
	res := model.CalculateResult{Valid: !hasError, Issues: issues}
	if hasError {
		return res
	}

	offsetRight, offsetLeft := computeOffsets(p)
	xTarget := p.d2.Add(p.allowance)
	res.Geometry = buildGeometryPreview(p, xTarget, offsetRight, offsetLeft)

	headerLines := programLines(params.ProgramHeader)
	footerLines := programLines(params.ProgramFooter)
	emitter := newStepEmitter(formatFeed(p.feed), len(headerLines))
	if !emitter.emit(model.MoveG00, "approach", 0, p.zStart, p.d1.Add(two)) {
		return stepLimitExceededResult()
	}

	xCur := p.d1
	xPrev := p.d1
	layerIndex := 0
	for {
		xNext := xCur.Sub(p.layerDepth)
		isLast := false
		var target decimal.Decimal
		if xNext.LessThanOrEqual(xTarget.Add(minStepEps)) {
			target = xTarget
			isLast = true
		} else {
			target = xNext
		}

		zLeftBound, zRightBound := wallBounds(target, p, offsetRight, offsetLeft)
		zProgMin := zLeftBound
		zProgMax := zRightBound.Sub(p.w)
		availableW := zRightBound.Sub(zLeftBound)

		if zProgMin.GreaterThan(zProgMax) {
			k := layerIndex + 1
			msg := fmt.Sprintf("第 %d 层（目标直径 X%s）可用槽宽 %s mm 小于刀宽 W，已自动停止更深层切削",
				k, formatCoord(target), formatCoord(availableW))
			res.Issues = append(res.Issues, model.ValidationIssue{
				Level:   model.LevelWarning,
				Field:   "w",
				Code:    "WARN_DEEP_LAYER_TRUNCATED",
				Message: msg,
			})
			res.Truncated = true
			break
		}

		layerIndex++
		zMid := zProgMin.Add(zProgMax).Div(two)
		retract := retractDiameter(target, xPrev, p)
		cutCount := 0

		if !emitter.emit(model.MoveG00, "approach", layerIndex, zMid, emitter.curX) {
			return stepLimitExceededResult()
		}
		if !emitter.emit(model.MoveG01, "plunge_mid", layerIndex, zMid, target) {
			return stepLimitExceededResult()
		}
		cutCount++
		if !emitter.emit(model.MoveG00, "retract", layerIndex, zMid, retract) {
			return stepLimitExceededResult()
		}

		zWalk := zMid
		for zWalk.Sub(zProgMin).GreaterThan(minStepEps) {
			zNext := zWalk.Sub(p.stepOver)
			if zNext.Sub(zProgMin).LessThanOrEqual(minStepEps) {
				zNext = zProgMin
			}
			if !emitter.emit(model.MoveG00, "step_left", layerIndex, zNext, retract) {
				return stepLimitExceededResult()
			}
			if !emitter.emit(model.MoveG01, "step_left", layerIndex, zNext, target) {
				return stepLimitExceededResult()
			}
			if !emitter.emit(model.MoveG00, "retract", layerIndex, zNext, retract) {
				return stepLimitExceededResult()
			}
			cutCount++
			zWalk = zNext
		}

		if zProgMax.Sub(zMid).GreaterThan(minStepEps) {
			zWalk = zMid
			for zProgMax.Sub(zWalk).GreaterThan(minStepEps) {
				zNext := zWalk.Add(p.stepOver)
				if zProgMax.Sub(zNext).LessThanOrEqual(minStepEps) {
					zNext = zProgMax
				}
				if !emitter.emit(model.MoveG00, "step_right", layerIndex, zNext, retract) {
					return stepLimitExceededResult()
				}
				if !emitter.emit(model.MoveG01, "step_right", layerIndex, zNext, target) {
					return stepLimitExceededResult()
				}
				if !emitter.emit(model.MoveG00, "retract", layerIndex, zNext, retract) {
					return stepLimitExceededResult()
				}
				cutCount++
				zWalk = zNext
			}
		}

		res.Layers = append(res.Layers, model.LayerSummary{
			LayerIndex:  layerIndex,
			TargetX:     coordFloat(target),
			RetractX:    coordFloat(retract),
			ZLeftBound:  coordFloat(zLeftBound),
			ZRightBound: coordFloat(zRightBound),
			ZProgMin:    coordFloat(zProgMin),
			ZProgMax:    coordFloat(zProgMax),
			ZMid:        coordFloat(zMid),
			CutCount:    cutCount,
			AvailableW:  coordFloat(availableW),
		})
		res.TotalCuts += cutCount
		xPrev = target

		if isLast {
			break
		}
		xCur = target
	}

	exitX := p.d1.Add(hundred)
	if !emitter.emit(model.MoveG00, "exit", 0, emitter.curZ, exitX) {
		return stepLimitExceededResult()
	}
	if !emitter.emit(model.MoveG00, "exit", 0, hundred, exitX) {
		return stepLimitExceededResult()
	}

	lines := make([]string, 0, len(headerLines)+len(emitter.lines)+len(footerLines))
	lines = append(lines, headerLines...)
	lines = append(lines, emitter.lines...)
	lines = append(lines, footerLines...)
	res.Steps = emitter.steps
	res.GCodeLines = lines
	res.GCodeText = strings.Join(lines, "\n")
	res.LayerCount = len(res.Layers)
	return res
}
