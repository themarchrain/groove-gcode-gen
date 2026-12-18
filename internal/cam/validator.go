package cam

import (
	"fmt"

	"github.com/shopspring/decimal"

	"groove-gcode-gen/internal/model"
)

type parsedParams struct {
	d           decimal.Decimal
	smallD      decimal.Decimal
	l1          decimal.Decimal
	l2          decimal.Decimal
	n1          decimal.Decimal
	n2          decimal.Decimal
	w           decimal.Decimal
	layerDepth  decimal.Decimal
	stepOver    decimal.Decimal
	allowance   decimal.Decimal
	feed        decimal.Decimal
	zStart      decimal.Decimal
	mode        model.AllowanceMode
	safeRetract bool
}

func validate(params model.GrooveParams) (parsedParams, []model.ValidationIssue, bool) {
	var p parsedParams
	fields := []struct {
		name   string
		raw    string
		target *decimal.Decimal
	}{
		{"dMajor", params.D, &p.d},
		{"dMinor", params.SmallD, &p.smallD},
		{"l1", params.L1, &p.l1},
		{"l2", params.L2, &p.l2},
		{"n1", params.N1, &p.n1},
		{"n2", params.N2, &p.n2},
		{"w", params.W, &p.w},
		{"layerDepth", params.LayerDepth, &p.layerDepth},
		{"stepOver", params.StepOver, &p.stepOver},
		{"allowance", params.Allowance, &p.allowance},
		{"feed", params.Feed, &p.feed},
		{"zStart", params.ZStart, &p.zStart},
	}

	var issues []model.ValidationIssue
	parseFailed := false
	for _, f := range fields {
		v, ok := parseDecimal(f.raw)
		if !ok {
			parseFailed = true
			issues = append(issues, model.ValidationIssue{
				Level:   model.LevelError,
				Field:   f.name,
				Code:    "ERR_PARSE_DECIMAL",
				Message: "请输入有效的数值",
			})
			continue
		}
		*f.target = v
	}
	if parseFailed {
		return p, issues, true
	}

	p.mode = params.AllowanceMode
	p.safeRetract = params.SafeRetract

	hasError := false
	addError := func(field, code, msg string) {
		hasError = true
		issues = append(issues, model.ValidationIssue{
			Level:   model.LevelError,
			Field:   field,
			Code:    code,
			Message: msg,
		})
	}
	addWarning := func(field, code, msg string) {
		issues = append(issues, model.ValidationIssue{
			Level:   model.LevelWarning,
			Field:   field,
			Code:    code,
			Message: msg,
		})
	}

	if p.smallD.LessThanOrEqual(decimal.Zero) {
		addError("dMinor", "ERR_D_MINOR_POSITIVE", "槽底小径 d 必须大于 0")
	}
	if p.d.LessThanOrEqual(p.smallD) {
		addError("dMajor", "ERR_D_MAJOR_GT_MINOR", "零件大径 D 必须严格大于槽底小径 d")
	}
	if p.w.LessThanOrEqual(decimal.Zero) {
		addError("w", "ERR_W_POSITIVE", "切槽刀宽度 W 必须大于 0")
	}
	if p.layerDepth.LessThanOrEqual(decimal.Zero) {
		addError("layerDepth", "ERR_N_POSITIVE", "每层切深 n 必须大于 0")
	} else if p.layerDepth.LessThan(minStepEps) {
		addError("layerDepth", "ERR_N_MIN_RESOLUTION", "每层切深 n 不能小于最小分辨率 0.001 mm")
	}
	if p.stepOver.LessThanOrEqual(decimal.Zero) ||
		(p.w.GreaterThan(decimal.Zero) && p.stepOver.GreaterThanOrEqual(p.w)) {
		addError("stepOver", "ERR_STEP_RANGE", "横向步距 S 必须满足 0 < S < W，否则会留下未切断残筋或无效移动")
	} else if p.stepOver.LessThan(minStepEps) {
		addError("stepOver", "ERR_STEP_MIN_RESOLUTION", "横向步距 S 不能小于最小分辨率 0.001 mm")
	}
	if p.allowance.IsNegative() {
		addError("allowance", "ERR_ALLOWANCE_NON_NEG", "粗加工留余量 A 不能为负数")
	}
	if p.feed.LessThanOrEqual(decimal.Zero) {
		addError("feed", "ERR_FEED_POSITIVE", "切削进给速度 F 必须大于 0")
	}

	geometryValid := true
	switch {
	case p.l1.IsNegative():
		addError("l1", "ERR_GEOMETRY_ORDER", "轴向距离必须满足 0 ≤ L1 ≤ N1 < N2 ≤ L2，当前参数存在倒扣或边界交叉，直柄切槽刀无法加工")
		geometryValid = false
	case p.n1.LessThan(p.l1):
		addError("n1", "ERR_GEOMETRY_ORDER", "轴向距离必须满足 0 ≤ L1 ≤ N1 < N2 ≤ L2，当前参数存在倒扣或边界交叉，直柄切槽刀无法加工")
		geometryValid = false
	case p.n2.LessThanOrEqual(p.n1):
		addError("n2", "ERR_GEOMETRY_ORDER", "轴向距离必须满足 0 ≤ L1 ≤ N1 < N2 ≤ L2，当前参数存在倒扣或边界交叉，直柄切槽刀无法加工")
		geometryValid = false
	case p.l2.LessThan(p.n2):
		addError("l2", "ERR_GEOMETRY_ORDER", "轴向距离必须满足 0 ≤ L1 ≤ N1 < N2 ≤ L2，当前参数存在倒扣或边界交叉，直柄切槽刀无法加工")
		geometryValid = false
	}

	if p.allowance.GreaterThanOrEqual(decimal.Zero) && p.d.GreaterThan(p.smallD) {
		xTarget := p.smallD.Add(p.allowance)
		if xTarget.GreaterThanOrEqual(p.d) {
			addError("allowance", "ERR_NO_CUT_DEPTH", "槽底小径加留余量 (d + A) 已达到或超过大径 D，无有效切削深度")
		} else if geometryValid && p.w.GreaterThan(decimal.Zero) && p.layerDepth.GreaterThan(decimal.Zero) {
			xFirst := p.d.Sub(p.layerDepth)
			if xFirst.LessThanOrEqual(xTarget.Add(minStepEps)) {
				xFirst = xTarget
			}
			offsetRight, offsetLeft := computeOffsets(p)
			zLeftBound, zRightBound := wallBounds(xFirst, p, offsetRight, offsetLeft)
			availableW := zRightBound.Sub(zLeftBound)
			if availableW.LessThan(p.w) {
				addError("w", "ERR_TOP_WIDTH_TOO_NARROW", "槽口可用宽度（扣除斜壁余量后）小于切槽刀宽度 W，无法下刀")
			}
		}
	}

	if p.layerDepth.GreaterThanOrEqual(two) {
		addWarning("layerDepth", "WARN_RETRACT_COLLISION", "每层切深 n ≥ 2.0 mm（常规直径抬刀量），G00 横移存在撞刀风险；建议启用安全抬刀保护或调小切深")
	}
	if p.zStart.LessThanOrEqual(decimal.Zero) {
		addWarning("zStart", "WARN_Z_START_NOT_POS", "初始安全定位 Z_start ≤ 0，刀具可能位于右端面左侧，存在碰撞工件端面风险")
	}
	if p.feed.GreaterThan(decimal.NewFromFloat(0.5)) {
		addWarning("feed", "WARN_LARGE_FEED", fmt.Sprintf("每转进给 F = %s mm/r 偏大，请确认切槽刀片与机床刚性是否支持", formatFeed(p.feed)))
	}

	return p, issues, hasError
}
