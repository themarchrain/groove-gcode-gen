package cam

import (
	"math"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"groove-gcode-gen/internal/model"
)

func standardParams() model.GrooveParams {
	return model.GrooveParams{
		D1:            "50.5",
		D2:            "27",
		L1:            "3.2",
		L2:            "70.8",
		L3:            "6",
		L4:            "68",
		W:             "4.0",
		LayerDepth:    "1.0",
		StepOver:      "3.0",
		Allowance:     "0.4",
		Feed:          "0.1",
		ZStart:        "3.0",
		AllowanceMode: model.AllowanceHorizontal,
		SafeRetract:   true,
	}
}

func assertValid(t *testing.T, res model.CalculateResult) {
	t.Helper()
	if !res.Valid {
		t.Fatalf("expected valid result, got invalid; issues=%+v", res.Issues)
	}
	for _, is := range res.Issues {
		if is.Level == model.LevelError {
			t.Fatalf("unexpected error issue: %+v", is)
		}
	}
	if res.Geometry == nil {
		t.Fatal("expected geometry preview to be non-nil")
	}
}

func issueByCode(issues []model.ValidationIssue, code string) (model.ValidationIssue, bool) {
	for _, is := range issues {
		if is.Code == code {
			return is, true
		}
	}
	return model.ValidationIssue{}, false
}

func approx(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

// assertProgramConsistent 校验刀步与 G 代码行的对应关系，headerLines 为程序头行数，刀步之后的行一律视为程序尾。
func assertProgramConsistent(t *testing.T, res model.CalculateResult, headerLines int) {
	t.Helper()
	if len(res.GCodeLines) < headerLines+len(res.Steps) {
		t.Fatalf("gcode lines %d cannot hold %d header lines and %d steps", len(res.GCodeLines), headerLines, len(res.Steps))
	}
	if res.GCodeText != strings.Join(res.GCodeLines, "\n") {
		t.Fatal("gcode text is not newline-joined gcode lines")
	}
	for i, st := range res.Steps {
		if st.Index != i {
			t.Fatalf("step %d has index %d", i, st.Index)
		}
		if st.LineNumber != headerLines+i+1 {
			t.Fatalf("step %d has line number %d, want %d", i, st.LineNumber, headerLines+i+1)
		}
		if st.GCodeLine != res.GCodeLines[headerLines+i] {
			t.Fatalf("step %d gcode %q != line %d %q", i, st.GCodeLine, headerLines+i+1, res.GCodeLines[headerLines+i])
		}
		if st.FromX == st.ToX && st.FromZ == st.ToZ {
			t.Fatalf("step %d is zero-length: %+v", i, st)
		}
		if i > 0 {
			prev := res.Steps[i-1]
			if st.FromX != prev.ToX || st.FromZ != prev.ToZ {
				t.Fatalf("step %d start (%v,%v) does not match previous end (%v,%v)", i, st.FromX, st.FromZ, prev.ToX, prev.ToZ)
			}
		}
	}
}

func assertStepsConsistent(t *testing.T, res model.CalculateResult) {
	t.Helper()
	if len(res.Steps) != len(res.GCodeLines) {
		t.Fatalf("steps length %d != gcode lines length %d", len(res.Steps), len(res.GCodeLines))
	}
	assertProgramConsistent(t, res, 0)
}

func layerSteps(res model.CalculateResult, layerIndex int) []model.ToolStep {
	var out []model.ToolStep
	for _, st := range res.Steps {
		if st.LayerIndex == layerIndex {
			out = append(out, st)
		}
	}
	return out
}

func TestTC01_StandardExample(t *testing.T) {
	res := Calculate(standardParams())
	assertValid(t, res)
	assertStepsConsistent(t, res)
	if len(res.Issues) != 0 {
		t.Fatalf("standard example should not emit issues: %+v", res.Issues)
	}
	if res.Truncated {
		t.Fatal("standard example should not truncate")
	}
	if res.LayerCount != 24 || len(res.Layers) != 24 {
		t.Fatalf("expected 24 layers, got layerCount=%d len=%d", res.LayerCount, len(res.Layers))
	}
	if !approx(res.Layers[0].TargetX, 49.5, 1e-9) {
		t.Fatalf("layer 1 target X = %v, want 49.5", res.Layers[0].TargetX)
	}
	if !approx(res.Layers[23].TargetX, 27.4, 1e-9) {
		t.Fatalf("layer 24 target X = %v, want 27.4", res.Layers[23].TargetX)
	}
	if res.TotalCuts != 530 {
		t.Fatalf("total cuts = %d, want 530", res.TotalCuts)
	}
	if len(res.Steps) != 1593 {
		t.Fatalf("total steps = %d, want 1593", len(res.Steps))
	}

	wantHead := []string{
		"G00 X52.5 Z3.0",
		"G00 Z-39.0",
		"G01 X49.5 F0.1",
		"G00 X51.5",
		"G00 Z-42.0",
		"G01 X49.5 F0.1",
		"G00 X51.5",
		"G00 Z-45.0",
		"G01 X49.5 F0.1",
		"G00 X51.5",
	}
	if len(res.GCodeLines) < len(wantHead) {
		t.Fatalf("too few gcode lines: %d", len(res.GCodeLines))
	}
	for i, want := range wantHead {
		if res.GCodeLines[i] != want {
			t.Fatalf("line %d = %q, want %q", i+1, res.GCodeLines[i], want)
		}
	}

	l1 := res.Layers[0]
	if l1.CutCount != 23 {
		t.Fatalf("layer 1 cut count = %d, want 23", l1.CutCount)
	}
	if !approx(l1.RetractX, 51.5, 1e-9) {
		t.Fatalf("layer 1 retract X = %v, want 51.5", l1.RetractX)
	}
	if !approx(l1.ZProgMax, -7.52, 1e-9) || !approx(l1.ZProgMin, -70.48, 1e-9) {
		t.Fatalf("layer 1 bounds = [%v, %v], want [-70.48, -7.52]", l1.ZProgMin, l1.ZProgMax)
	}
	if !approx(l1.ZMid, -39.0, 1e-9) {
		t.Fatalf("layer 1 mid = %v, want -39", l1.ZMid)
	}

	l24 := res.Layers[23]
	if !approx(l24.RetractX, 29.4, 1e-9) {
		t.Fatalf("layer 24 retract X = %v, want 29.4", l24.RetractX)
	}
	if !approx(l24.ZProgMax, -10.15, 1e-9) || !approx(l24.ZProgMin, -67.85, 1e-9) {
		t.Fatalf("layer 24 bounds = [%v, %v], want [-67.85, -10.15]", l24.ZProgMin, l24.ZProgMax)
	}
	if !approx(l24.AvailableW, 61.7, 0.001) {
		t.Fatalf("layer 24 available width = %v, want 61.7", l24.AvailableW)
	}

	// 每层从 -39.0 中点起刀，先左后右，左右分别补切到边界
	for _, layer := range res.Layers {
		if !approx(layer.ZMid, -39.0, 1e-9) {
			t.Fatalf("layer %d mid = %v, want -39", layer.LayerIndex, layer.ZMid)
		}
		ls := layerSteps(res, layer.LayerIndex)
		if len(ls) < 3 {
			t.Fatalf("layer %d has too few steps: %d", layer.LayerIndex, len(ls))
		}
		if ls[0].Phase != "approach" || ls[0].MoveType != model.MoveG00 {
			t.Fatalf("layer %d first step = %+v, want G00 approach", layer.LayerIndex, ls[0])
		}
		if ls[1].Phase != "plunge_mid" || ls[1].MoveType != model.MoveG01 || !approx(ls[1].ToZ, -39.0, 1e-9) {
			t.Fatalf("layer %d plunge step = %+v, want G01 plunge_mid at -39", layer.LayerIndex, ls[1])
		}
		if ls[2].Phase != "retract" || ls[2].MoveType != model.MoveG00 {
			t.Fatalf("layer %d retract step = %+v, want G00 retract", layer.LayerIndex, ls[2])
		}

		seenRight := false
		leftIdx, rightIdx := -1, -1
		leftCuts, rightCuts := 0, 0
		lastLeftZ, lastRightZ := 0.0, 0.0
		for i, st := range ls {
			if st.Phase == "step_left" {
				if seenRight {
					t.Fatalf("layer %d: step_left appears after step_right", layer.LayerIndex)
				}
				if leftIdx == -1 {
					leftIdx = i
				}
				if st.MoveType == model.MoveG01 {
					leftCuts++
					lastLeftZ = st.ToZ
				}
			}
			if st.Phase == "step_right" {
				seenRight = true
				if rightIdx == -1 {
					rightIdx = i
				}
				if st.MoveType == model.MoveG01 {
					rightCuts++
					lastRightZ = st.ToZ
				}
			}
			if st.Phase != "approach" && st.Phase != "plunge_mid" && st.Phase != "retract" &&
				st.Phase != "step_left" && st.Phase != "step_right" {
				t.Fatalf("layer %d unexpected phase %q", layer.LayerIndex, st.Phase)
			}
		}
		if leftCuts+rightCuts+1 != layer.CutCount {
			t.Fatalf("layer %d cut count %d != 1+%d+%d", layer.LayerIndex, layer.CutCount, leftCuts, rightCuts)
		}
		if leftCuts > 0 && rightCuts > 0 && leftIdx > rightIdx {
			t.Fatalf("layer %d right cut before left cut", layer.LayerIndex)
		}
		if leftCuts > 0 && !approx(lastLeftZ, layer.ZProgMin, 1e-9) {
			t.Fatalf("layer %d left end Z = %v, want %v", layer.LayerIndex, lastLeftZ, layer.ZProgMin)
		}
		if rightCuts > 0 && !approx(lastRightZ, layer.ZProgMax, 1e-9) {
			t.Fatalf("layer %d right end Z = %v, want %v", layer.LayerIndex, lastRightZ, layer.ZProgMax)
		}
	}

	// 第 1 层左侧完整刀路：11 次左扩，最后一刀为 -70.48；右侧首刀 -36.0，末刀 -7.52
	checkLayer1Cuts := func(phase string) []float64 {
		var zs []float64
		for _, st := range layerSteps(res, 1) {
			if st.Phase == phase && st.MoveType == model.MoveG01 {
				zs = append(zs, st.ToZ)
			}
		}
		return zs
	}
	leftZs := checkLayer1Cuts("step_left")
	rightZs := checkLayer1Cuts("step_right")
	if len(leftZs) != 11 || len(rightZs) != 11 {
		t.Fatalf("layer 1 left/right cut counts = %d/%d, want 11/11", len(leftZs), len(rightZs))
	}
	if !approx(leftZs[0], -42.0, 1e-9) || !approx(leftZs[10], -70.48, 1e-9) {
		t.Fatalf("layer 1 left cuts = %v", leftZs)
	}
	if !approx(rightZs[0], -36.0, 1e-9) || !approx(rightZs[10], -7.52, 1e-9) {
		t.Fatalf("layer 1 right cuts = %v", rightZs)
	}

	// 结尾两行严格为 G00 X150.5 与 G00 Z100.0
	n := len(res.GCodeLines)
	if res.GCodeLines[n-2] != "G00 X150.5" || res.GCodeLines[n-1] != "G00 Z100.0" {
		t.Fatalf("exit lines = %q, %q", res.GCodeLines[n-2], res.GCodeLines[n-1])
	}
	lastTwo := res.Steps[len(res.Steps)-2:]
	for _, st := range lastTwo {
		if st.Phase != "exit" || st.LayerIndex != 0 || st.MoveType != model.MoveG00 {
			t.Fatalf("exit step malformed: %+v", st)
		}
	}

	// GeometryPreview 关键点
	g := res.Geometry
	if !approx(g.DMajor, 50.5, 1e-9) || !approx(g.DMinor, 27, 1e-9) || !approx(g.XTarget, 27.4, 1e-9) {
		t.Fatalf("geometry D1/D2/XTarget = %v/%v/%v", g.DMajor, g.DMinor, g.XTarget)
	}
	if !approx(g.ZPointA, -3.2, 1e-9) || !approx(g.ZPointB, -70.8, 1e-9) ||
		!approx(g.ZPointC, -6, 1e-9) || !approx(g.ZPointD, -68, 1e-9) {
		t.Fatalf("geometry points = %v/%v/%v/%v", g.ZPointA, g.ZPointB, g.ZPointC, g.ZPointD)
	}
	if !approx(g.ZRightAllowanceTop, -3.4, 1e-9) || !approx(g.ZLeftAllowanceTop, -70.6, 1e-9) {
		t.Fatalf("geometry top allowance = %v/%v", g.ZRightAllowanceTop, g.ZLeftAllowanceTop)
	}
	if !approx(g.ZRightAllowanceBottom, -6.15, 1e-3) || !approx(g.ZLeftAllowanceBottom, -67.85, 1e-3) {
		t.Fatalf("geometry bottom allowance = %v/%v", g.ZRightAllowanceBottom, g.ZLeftAllowanceBottom)
	}
	if !approx(g.ToolWidth, 4, 1e-9) || !approx(g.ZStart, 3, 1e-9) {
		t.Fatalf("geometry tool width/zstart = %v/%v", g.ToolWidth, g.ZStart)
	}
}

func TestTC02_AsymmetricWalls(t *testing.T) {
	p := standardParams()
	p.L1 = "2"
	p.L3 = "5"
	p.L4 = "40"
	p.L2 = "55"
	res := Calculate(p)
	assertValid(t, res)
	assertStepsConsistent(t, res)
	if res.LayerCount != 24 {
		t.Fatalf("layer count = %d, want 24", res.LayerCount)
	}
	const (
		dMajor = 50.5
		dMinor = 27.0
		aSide  = 0.2
	)
	for _, layer := range res.Layers {
		x := layer.TargetX
		tPos := (dMajor - x) / (dMajor - dMinor)
		rightNom := -(2 + tPos*(5-2))
		leftNom := -(55 - tPos*(55-40))
		wantRightBound := rightNom - aSide
		wantLeftBound := leftNom + aSide
		if !approx(layer.ZRightBound, wantRightBound, 0.011) {
			t.Fatalf("layer %d right bound = %v, want %v", layer.LayerIndex, layer.ZRightBound, wantRightBound)
		}
		if !approx(layer.ZLeftBound, wantLeftBound, 0.011) {
			t.Fatalf("layer %d left bound = %v, want %v", layer.LayerIndex, layer.ZLeftBound, wantLeftBound)
		}
		if !approx(layer.ZProgMax, wantRightBound-4, 0.011) {
			t.Fatalf("layer %d prog max = %v, want %v", layer.LayerIndex, layer.ZProgMax, wantRightBound-4)
		}
		if !approx(layer.ZProgMin, wantLeftBound, 0.011) {
			t.Fatalf("layer %d prog min = %v, want %v", layer.LayerIndex, layer.ZProgMin, wantLeftBound)
		}
		wantMid := (layer.ZProgMin + layer.ZProgMax) / 2
		if !approx(layer.ZMid, wantMid, 0.011) {
			t.Fatalf("layer %d mid = %v, want %v", layer.LayerIndex, layer.ZMid, wantMid)
		}
		if !approx(layer.AvailableW, wantRightBound-wantLeftBound, 0.011) {
			t.Fatalf("layer %d available = %v, want %v", layer.LayerIndex, layer.AvailableW, wantRightBound-wantLeftBound)
		}

		minZ, maxZ := math.Inf(1), math.Inf(-1)
		for _, st := range layerSteps(res, layer.LayerIndex) {
			if st.MoveType != model.MoveG01 {
				continue
			}
			if st.ToZ < layer.ZProgMin-0.002 || st.ToZ > layer.ZProgMax+0.002 {
				t.Fatalf("layer %d cut at Z=%v outside [%v, %v]", layer.LayerIndex, st.ToZ, layer.ZProgMin, layer.ZProgMax)
			}
			if st.ToZ < minZ {
				minZ = st.ToZ
			}
			if st.ToZ > maxZ {
				maxZ = st.ToZ
			}
		}
		if !approx(minZ, layer.ZProgMin, 0.011) || !approx(maxZ, layer.ZProgMax, 0.011) {
			t.Fatalf("layer %d cuts range [%v,%v] does not reach bounds [%v,%v]", layer.LayerIndex, minZ, maxZ, layer.ZProgMin, layer.ZProgMax)
		}
	}
	if !approx(res.Layers[0].ZMid, -30.2447, 0.006) {
		t.Fatalf("layer 1 mid = %v, want -30.2447", res.Layers[0].ZMid)
	}
	if !approx(res.Layers[23].ZMid, -24.6021, 0.006) {
		t.Fatalf("layer 24 mid = %v, want -24.6021", res.Layers[23].ZMid)
	}
	if approx(res.Layers[0].ZMid, res.Layers[23].ZMid, 0.01) {
		t.Fatal("asymmetric walls should shift Z_mid across layers")
	}
}

func TestTC03_DepthAndHorizontalRemainders(t *testing.T) {
	p := model.GrooveParams{
		D1:            "30",
		D2:            "20",
		L1:            "2",
		L2:            "11",
		L3:            "2",
		L4:            "11",
		W:             "2.0",
		LayerDepth:    "3",
		StepOver:      "1.7",
		Allowance:     "0",
		Feed:          "0.1",
		ZStart:        "3.0",
		AllowanceMode: model.AllowanceHorizontal,
		SafeRetract:   true,
	}
	res := Calculate(p)
	assertValid(t, res)
	assertStepsConsistent(t, res)
	if res.Truncated {
		t.Fatal("should not truncate")
	}
	if res.LayerCount != 4 || len(res.Layers) != 4 {
		t.Fatalf("layer count = %d, want 4", res.LayerCount)
	}
	wantTargets := []float64{27, 24, 21, 20}
	for i, want := range wantTargets {
		if !approx(res.Layers[i].TargetX, want, 1e-9) {
			t.Fatalf("layer %d target = %v, want %v", i+1, res.Layers[i].TargetX, want)
		}
	}
	if res.TotalCuts != 28 {
		t.Fatalf("total cuts = %d, want 28", res.TotalCuts)
	}
	for _, layer := range res.Layers {
		if layer.CutCount != 7 {
			t.Fatalf("layer %d cut count = %d, want 7", layer.LayerIndex, layer.CutCount)
		}
		if !approx(layer.ZMid, -7.5, 1e-9) || !approx(layer.ZProgMin, -11, 1e-9) || !approx(layer.ZProgMax, -4, 1e-9) {
			t.Fatalf("layer %d geometry = mid %v min %v max %v", layer.LayerIndex, layer.ZMid, layer.ZProgMin, layer.ZProgMax)
		}
	}

	var cutZs []float64
	for _, st := range layerSteps(res, 1) {
		if st.MoveType == model.MoveG01 {
			cutZs = append(cutZs, st.ToZ)
		}
	}
	wantZs := []float64{-7.5, -9.2, -10.9, -11.0, -5.8, -4.1, -4.0}
	if len(cutZs) != len(wantZs) {
		t.Fatalf("layer 1 cuts = %v, want %v", cutZs, wantZs)
	}
	for i := range wantZs {
		if !approx(cutZs[i], wantZs[i], 1e-9) {
			t.Fatalf("layer 1 cut %d = %v, want %v", i, cutZs[i], wantZs[i])
		}
	}
	seen := map[float64]bool{}
	for _, z := range cutZs {
		if seen[z] {
			t.Fatalf("duplicate cut Z %v in layer 1", z)
		}
		seen[z] = true
	}

	lineSet := map[string]bool{}
	for _, line := range res.GCodeLines {
		lineSet[line] = true
	}
	for _, want := range []string{"G00 Z-10.9", "G00 Z-11.0", "G00 Z-4.1", "G00 Z-4.0", "G01 X20.0 F0.1"} {
		if !lineSet[want] {
			t.Fatalf("missing expected gcode line %q", want)
		}
	}
	for _, line := range res.GCodeLines {
		if strings.Contains(line, "X19.") {
			t.Fatalf("unexpected deeper cut line %q", line)
		}
	}
}

func TestTC04_DecimalPrecisionTrap(t *testing.T) {
	p := model.GrooveParams{
		D1:            "50.3",
		D2:            "49.0",
		L1:            "1",
		L2:            "11",
		L3:            "2",
		L4:            "10",
		W:             "2.0",
		LayerDepth:    "0.1",
		StepOver:      "1.0",
		Allowance:     "0",
		Feed:          "0.1",
		ZStart:        "3.0",
		AllowanceMode: model.AllowanceHorizontal,
		SafeRetract:   true,
	}
	res := Calculate(p)
	assertValid(t, res)
	assertStepsConsistent(t, res)
	if res.LayerCount != 13 || len(res.Layers) != 13 {
		t.Fatalf("layer count = %d, want 13", res.LayerCount)
	}
	if !approx(res.Layers[0].TargetX, 50.2, 1e-9) {
		t.Fatalf("layer 1 target = %v, want 50.2", res.Layers[0].TargetX)
	}
	if !approx(res.Layers[12].TargetX, 49.0, 1e-9) {
		t.Fatalf("layer 13 target = %v, want 49.0", res.Layers[12].TargetX)
	}
	seen := map[float64]bool{}
	for _, layer := range res.Layers {
		if seen[layer.TargetX] {
			t.Fatalf("duplicate target X %v", layer.TargetX)
		}
		seen[layer.TargetX] = true
		if layer.TargetX < 49.0-1e-9 {
			t.Fatalf("layer %d target %v below 49.0", layer.LayerIndex, layer.TargetX)
		}
		wantCuts := 9
		if layer.LayerIndex == 13 {
			wantCuts = 7
		}
		if layer.CutCount != wantCuts {
			t.Fatalf("layer %d cut count = %d, want %d", layer.LayerIndex, layer.CutCount, wantCuts)
		}
	}
	if res.TotalCuts != 115 {
		t.Fatalf("total cuts = %d, want 115", res.TotalCuts)
	}
	lastCount := 0
	for _, line := range res.GCodeLines {
		if strings.HasPrefix(line, "G01 X49.0 ") {
			lastCount++
		}
	}
	if lastCount != 7 {
		t.Fatalf("final X49.0 cuts = %d, want 7", lastCount)
	}
}

func TestTC05_DeepLayerTruncation(t *testing.T) {
	p := model.GrooveParams{
		D1:            "40",
		D2:            "20",
		L1:            "2",
		L2:            "16",
		L3:            "8",
		L4:            "10",
		W:             "3.0",
		LayerDepth:    "1",
		StepOver:      "1.5",
		Allowance:     "0",
		Feed:          "0.1",
		ZStart:        "3.0",
		AllowanceMode: model.AllowanceHorizontal,
		SafeRetract:   true,
	}
	res := Calculate(p)
	assertValid(t, res)
	assertStepsConsistent(t, res)
	if !res.Truncated {
		t.Fatal("expected truncated=true")
	}
	if res.LayerCount != 18 || len(res.Layers) != 18 {
		t.Fatalf("layer count = %d, want 18", res.LayerCount)
	}
	if !approx(res.Layers[17].TargetX, 22.0, 1e-9) {
		t.Fatalf("last generated layer target = %v, want 22.0", res.Layers[17].TargetX)
	}
	is, ok := issueByCode(res.Issues, "WARN_DEEP_LAYER_TRUNCATED")
	if !ok {
		t.Fatalf("missing WARN_DEEP_LAYER_TRUNCATED issue: %+v", res.Issues)
	}
	if is.Level != model.LevelWarning || is.Field != "w" {
		t.Fatalf("truncation issue = %+v", is)
	}
	wantMsg := "第 19 层（目标直径 X21.0）可用槽宽 2.6 mm 小于刀宽 W，已自动停止更深层切削"
	if is.Message != wantMsg {
		t.Fatalf("truncation message = %q, want %q", is.Message, wantMsg)
	}
	for _, layer := range res.Layers {
		if layer.TargetX <= 21.0 {
			t.Fatalf("unexpected deep layer %d target %v", layer.LayerIndex, layer.TargetX)
		}
	}
	for _, line := range res.GCodeLines {
		if strings.Contains(line, "X21.0") || strings.Contains(line, "X20.") {
			t.Fatalf("unexpected deep cut line %q", line)
		}
	}
	n := len(res.GCodeLines)
	if res.GCodeLines[n-2] != "G00 X140.0" || res.GCodeLines[n-1] != "G00 Z100.0" {
		t.Fatalf("exit lines = %q, %q", res.GCodeLines[n-2], res.GCodeLines[n-1])
	}
}

func TestTC06_SingleCutWhenWidthEqualsTool(t *testing.T) {
	p := model.GrooveParams{
		D1:            "30",
		D2:            "20",
		L1:            "5",
		L2:            "9",
		L3:            "5",
		L4:            "9",
		W:             "4.0",
		LayerDepth:    "1",
		StepOver:      "2.0",
		Allowance:     "0",
		Feed:          "0.1",
		ZStart:        "3.0",
		AllowanceMode: model.AllowanceHorizontal,
		SafeRetract:   true,
	}
	res := Calculate(p)
	assertValid(t, res)
	assertStepsConsistent(t, res)
	if res.Truncated {
		t.Fatal("width == W must not truncate")
	}
	if res.LayerCount != 10 {
		t.Fatalf("layer count = %d, want 10", res.LayerCount)
	}
	if res.TotalCuts != 10 {
		t.Fatalf("total cuts = %d, want 10", res.TotalCuts)
	}
	for _, layer := range res.Layers {
		if layer.CutCount != 1 {
			t.Fatalf("layer %d cut count = %d, want 1", layer.LayerIndex, layer.CutCount)
		}
		if !approx(layer.ZProgMin, -9, 1e-9) || !approx(layer.ZProgMax, -9, 1e-9) || !approx(layer.ZMid, -9, 1e-9) {
			t.Fatalf("layer %d bounds = [%v, %v], mid %v", layer.LayerIndex, layer.ZProgMin, layer.ZProgMax, layer.ZMid)
		}
		if !approx(layer.AvailableW, 4, 1e-9) {
			t.Fatalf("layer %d available width = %v, want 4", layer.LayerIndex, layer.AvailableW)
		}
		plunges := 0
		for _, st := range layerSteps(res, layer.LayerIndex) {
			if st.Phase == "step_left" || st.Phase == "step_right" {
				t.Fatalf("layer %d generated unwanted expansion step %+v", layer.LayerIndex, st)
			}
			if st.Phase == "plunge_mid" {
				plunges++
				if !approx(st.ToZ, -9, 1e-9) {
					t.Fatalf("layer %d plunge Z = %v, want -9", layer.LayerIndex, st.ToZ)
				}
			}
		}
		if plunges != 1 {
			t.Fatalf("layer %d plunges = %d, want 1", layer.LayerIndex, plunges)
		}
	}
}

func TestTC07_RetractCollisionProtection(t *testing.T) {
	makeParams := func(safe bool) model.GrooveParams {
		p := standardParams()
		p.LayerDepth = "2.5"
		p.SafeRetract = safe
		return p
	}

	safeRes := Calculate(makeParams(true))
	assertValid(t, safeRes)
	assertStepsConsistent(t, safeRes)
	is, ok := issueByCode(safeRes.Issues, "WARN_RETRACT_COLLISION")
	if !ok {
		t.Fatalf("missing WARN_RETRACT_COLLISION: %+v", safeRes.Issues)
	}
	if is.Level != model.LevelWarning || is.Field != "layerDepth" {
		t.Fatalf("retract collision issue = %+v", is)
	}
	wantWarn := "每层切深 n ≥ 2.0 mm（常规直径抬刀量），G00 横移存在撞刀风险；建议启用安全抬刀保护或调小切深"
	if is.Message != wantWarn {
		t.Fatalf("retract collision message = %q, want %q", is.Message, wantWarn)
	}
	if safeRes.LayerCount != 10 {
		t.Fatalf("layer count = %d, want 10", safeRes.LayerCount)
	}
	if !approx(safeRes.Layers[0].RetractX, 52.5, 1e-9) {
		t.Fatalf("safe layer 1 retract = %v, want 52.5", safeRes.Layers[0].RetractX)
	}
	if !approx(safeRes.Layers[1].RetractX, 50.0, 1e-9) {
		t.Fatalf("safe layer 2 retract = %v, want 50.0", safeRes.Layers[1].RetractX)
	}
	if !approx(safeRes.Layers[2].RetractX, 47.5, 1e-9) {
		t.Fatalf("safe layer 3 retract = %v, want 47.5", safeRes.Layers[2].RetractX)
	}
	if !approx(safeRes.Layers[9].TargetX, 27.4, 1e-9) {
		t.Fatalf("safe last layer target = %v, want 27.4", safeRes.Layers[9].TargetX)
	}
	ls1 := layerSteps(safeRes, 1)
	if ls1[1].Phase != "plunge_mid" || !approx(ls1[1].ToX, 48.0, 1e-9) {
		t.Fatalf("safe layer 1 plunge = %+v", ls1[1])
	}
	if ls1[2].Phase != "retract" || !approx(ls1[2].ToX, 52.5, 1e-9) {
		t.Fatalf("safe layer 1 retract step = %+v", ls1[2])
	}

	unsafeRes := Calculate(makeParams(false))
	assertValid(t, unsafeRes)
	assertStepsConsistent(t, unsafeRes)
	if _, ok := issueByCode(unsafeRes.Issues, "WARN_RETRACT_COLLISION"); !ok {
		t.Fatalf("unsafe mode missing WARN_RETRACT_COLLISION: %+v", unsafeRes.Issues)
	}
	if !approx(unsafeRes.Layers[0].RetractX, 50.0, 1e-9) {
		t.Fatalf("unsafe layer 1 retract = %v, want 50.0", unsafeRes.Layers[0].RetractX)
	}
	if !approx(unsafeRes.Layers[1].RetractX, 47.5, 1e-9) {
		t.Fatalf("unsafe layer 2 retract = %v, want 47.5", unsafeRes.Layers[1].RetractX)
	}
	if !approx(unsafeRes.Layers[2].RetractX, 45.0, 1e-9) {
		t.Fatalf("unsafe layer 3 retract = %v, want 45.0", unsafeRes.Layers[2].RetractX)
	}
	if !approx(unsafeRes.Layers[9].TargetX, 27.4, 1e-9) {
		t.Fatalf("unsafe last layer target = %v, want 27.4", unsafeRes.Layers[9].TargetX)
	}
	uls1 := layerSteps(unsafeRes, 1)
	if uls1[2].Phase != "retract" || !approx(uls1[2].ToX, 50.0, 1e-9) {
		t.Fatalf("unsafe layer 1 retract step = %+v", uls1[2])
	}
}

func TestTC08_NormalAllowanceMode(t *testing.T) {
	base := model.GrooveParams{
		D1:            "50",
		D2:            "30",
		L1:            "3",
		L2:            "80",
		L3:            "20",
		L4:            "50",
		W:             "4.0",
		LayerDepth:    "1",
		StepOver:      "3.0",
		Allowance:     "2.0",
		Feed:          "0.1",
		ZStart:        "3.0",
		AllowanceMode: model.AllowanceHorizontal,
		SafeRetract:   true,
	}
	hRes := Calculate(base)
	assertValid(t, hRes)
	assertStepsConsistent(t, hRes)
	base.AllowanceMode = model.AllowanceNormal
	nRes := Calculate(base)
	assertValid(t, nRes)
	assertStepsConsistent(t, nRes)

	if hRes.LayerCount != 18 || nRes.LayerCount != 18 {
		t.Fatalf("layer counts horizontal/normal = %d/%d, want 18/18", hRes.LayerCount, nRes.LayerCount)
	}
	if !approx(hRes.Layers[0].ZRightBound, -4.85, 0.006) || !approx(hRes.Layers[0].ZLeftBound, -77.5, 0.006) {
		t.Fatalf("horizontal layer 1 bounds = [%v, %v], want [-77.5, -4.85]", hRes.Layers[0].ZLeftBound, hRes.Layers[0].ZRightBound)
	}
	wantNormalRight := -3.85 - math.Sqrt(1+1.7*1.7)
	wantNormalLeft := -78.5 + math.Sqrt(10)
	if !approx(nRes.Layers[0].ZRightBound, wantNormalRight, 0.006) {
		t.Fatalf("normal layer 1 right bound = %v, want %v", nRes.Layers[0].ZRightBound, wantNormalRight)
	}
	if !approx(nRes.Layers[0].ZLeftBound, wantNormalLeft, 0.006) {
		t.Fatalf("normal layer 1 left bound = %v, want %v", nRes.Layers[0].ZLeftBound, wantNormalLeft)
	}
	wantReduction := (math.Sqrt(1+1.7*1.7) - 1) + (math.Sqrt(10) - 1)
	gotReduction := hRes.Layers[0].AvailableW - nRes.Layers[0].AvailableW
	if !approx(gotReduction, wantReduction, 0.011) {
		t.Fatalf("normal mode width reduction = %v, want %v", gotReduction, wantReduction)
	}
	for i := range hRes.Layers {
		hl, nl := hRes.Layers[i], nRes.Layers[i]
		if nl.ZRightBound >= hl.ZRightBound {
			t.Fatalf("layer %d normal right bound %v not tighter than horizontal %v", i+1, nl.ZRightBound, hl.ZRightBound)
		}
		if nl.ZLeftBound <= hl.ZLeftBound {
			t.Fatalf("layer %d normal left bound %v not tighter than horizontal %v", i+1, nl.ZLeftBound, hl.ZLeftBound)
		}
		if nl.AvailableW >= hl.AvailableW {
			t.Fatalf("layer %d normal available %v not less than horizontal %v", i+1, nl.AvailableW, hl.AvailableW)
		}
	}

	base.AllowanceMode = model.AllowanceHorizontal
	hRes2 := Calculate(base)
	base.AllowanceMode = ""
	emptyRes := Calculate(base)
	assertValid(t, emptyRes)
	if emptyRes.Layers[0].ZProgMin != hRes2.Layers[0].ZProgMin || emptyRes.Layers[0].ZProgMax != hRes2.Layers[0].ZProgMax {
		t.Fatalf("empty allowance mode should default to horizontal: %+v vs %+v", emptyRes.Layers[0], hRes2.Layers[0])
	}
}

func TestTC09_ValidationErrors(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(p *model.GrooveParams)
		code    string
		field   string
		message string
	}{
		{
			name:    "invalid decimal",
			mutate:  func(p *model.GrooveParams) { p.D1 = "abc" },
			code:    "ERR_PARSE_DECIMAL",
			field:   "d1",
			message: "请输入有效的数值",
		},
		{
			name:    "empty decimal",
			mutate:  func(p *model.GrooveParams) { p.W = "" },
			code:    "ERR_PARSE_DECIMAL",
			field:   "w",
			message: "请输入有效的数值",
		},
		{
			name:    "small diameter not positive",
			mutate:  func(p *model.GrooveParams) { p.D2 = "0" },
			code:    "ERR_D_MINOR_POSITIVE",
			field:   "d2",
			message: "槽底小径 D2 必须大于 0",
		},
		{
			name:    "major not greater than minor",
			mutate:  func(p *model.GrooveParams) { p.D1 = "27" },
			code:    "ERR_D_MAJOR_GT_MINOR",
			field:   "d1",
			message: "零件大径 D1 必须严格大于槽底小径 D2",
		},
		{
			name:    "tool width not positive",
			mutate:  func(p *model.GrooveParams) { p.W = "0" },
			code:    "ERR_W_POSITIVE",
			field:   "w",
			message: "切槽刀宽度 W 必须大于 0",
		},
		{
			name:    "layer depth not positive",
			mutate:  func(p *model.GrooveParams) { p.LayerDepth = "0" },
			code:    "ERR_N_POSITIVE",
			field:   "layerDepth",
			message: "每层切深 n 必须大于 0",
		},
		{
			name:    "step over zero",
			mutate:  func(p *model.GrooveParams) { p.StepOver = "0" },
			code:    "ERR_STEP_RANGE",
			field:   "stepOver",
			message: "横向步距 S 必须满足 0 < S < W，否则会留下未切断残筋或无效移动",
		},
		{
			name:    "step over equals width",
			mutate:  func(p *model.GrooveParams) { p.StepOver = "4.0" },
			code:    "ERR_STEP_RANGE",
			field:   "stepOver",
			message: "横向步距 S 必须满足 0 < S < W，否则会留下未切断残筋或无效移动",
		},
		{
			name:    "allowance negative",
			mutate:  func(p *model.GrooveParams) { p.Allowance = "-0.1" },
			code:    "ERR_ALLOWANCE_NON_NEG",
			field:   "allowance",
			message: "粗加工留余量 A 不能为负数",
		},
		{
			name:    "feed not positive",
			mutate:  func(p *model.GrooveParams) { p.Feed = "0" },
			code:    "ERR_FEED_POSITIVE",
			field:   "feed",
			message: "切削进给速度 F 必须大于 0",
		},
		{
			name:    "l1 negative",
			mutate:  func(p *model.GrooveParams) { p.L1 = "-1" },
			code:    "ERR_GEOMETRY_ORDER",
			field:   "l1",
			message: "轴向距离必须满足 0 ≤ L1 ≤ L3 < L4 ≤ L2，当前参数存在倒扣或边界交叉，直柄切槽刀无法加工",
		},
		{
			name:    "l1 greater than l3",
			mutate:  func(p *model.GrooveParams) { p.L1 = "7" },
			code:    "ERR_GEOMETRY_ORDER",
			field:   "l3",
			message: "轴向距离必须满足 0 ≤ L1 ≤ L3 < L4 ≤ L2，当前参数存在倒扣或边界交叉，直柄切槽刀无法加工",
		},
		{
			name:    "l4 not greater than l3",
			mutate:  func(p *model.GrooveParams) { p.L4 = "6" },
			code:    "ERR_GEOMETRY_ORDER",
			field:   "l4",
			message: "轴向距离必须满足 0 ≤ L1 ≤ L3 < L4 ≤ L2，当前参数存在倒扣或边界交叉，直柄切槽刀无法加工",
		},
		{
			name:    "l2 less than l4",
			mutate:  func(p *model.GrooveParams) { p.L2 = "60" },
			code:    "ERR_GEOMETRY_ORDER",
			field:   "l2",
			message: "轴向距离必须满足 0 ≤ L1 ≤ L3 < L4 ≤ L2，当前参数存在倒扣或边界交叉，直柄切槽刀无法加工",
		},
		{
			name:    "no cut depth",
			mutate:  func(p *model.GrooveParams) { p.Allowance = "24" },
			code:    "ERR_NO_CUT_DEPTH",
			field:   "allowance",
			message: "槽底小径加留余量 (D2 + A) 已达到或超过大径 D1，无有效切削深度",
		},
		{
			name: "top width too narrow",
			mutate: func(p *model.GrooveParams) {
				p.L1 = "10"
				p.L3 = "10"
				p.L4 = "11"
				p.L2 = "11"
			},
			code:    "ERR_TOP_WIDTH_TOO_NARROW",
			field:   "w",
			message: "槽口可用宽度（扣除斜壁余量后）小于切槽刀宽度 W，无法下刀",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := standardParams()
			tc.mutate(&p)
			res := Calculate(p)
			if res.Valid {
				t.Fatalf("expected invalid result")
			}
			is, ok := issueByCode(res.Issues, tc.code)
			if !ok {
				t.Fatalf("missing issue code %s: %+v", tc.code, res.Issues)
			}
			if is.Level != model.LevelError {
				t.Fatalf("issue %s level = %s, want error", tc.code, is.Level)
			}
			if is.Field != tc.field {
				t.Fatalf("issue %s field = %q, want %q", tc.code, is.Field, tc.field)
			}
			if is.Message != tc.message {
				t.Fatalf("issue %s message = %q, want %q", tc.code, is.Message, tc.message)
			}
			if res.Geometry != nil || len(res.Layers) != 0 || len(res.Steps) != 0 ||
				len(res.GCodeLines) != 0 || res.GCodeText != "" || res.LayerCount != 0 || res.TotalCuts != 0 {
				t.Fatalf("invalid result must not carry stale output: %+v", res)
			}
		})
	}

	t.Run("multiple parse errors collected", func(t *testing.T) {
		p := standardParams()
		p.D1 = ""
		p.W = "oops"
		res := Calculate(p)
		if res.Valid {
			t.Fatal("expected invalid result")
		}
		fields := map[string]bool{}
		for _, is := range res.Issues {
			if is.Code == "ERR_PARSE_DECIMAL" {
				fields[is.Field] = true
			}
		}
		if !fields["d1"] || !fields["w"] {
			t.Fatalf("parse errors fields = %v, want d1 and w", fields)
		}
	})
}

func TestMinimumResolutionValidation(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(p *model.GrooveParams)
		code    string
		field   string
		message string
	}{
		{
			name:    "layer depth below 0.01",
			mutate:  func(p *model.GrooveParams) { p.LayerDepth = "0.009" },
			code:    "ERR_N_MIN_RESOLUTION",
			field:   "layerDepth",
			message: "每层切深 n 不能小于最小分辨率 0.01 mm",
		},
		{
			name:    "step over below 0.01",
			mutate:  func(p *model.GrooveParams) { p.StepOver = "0.009" },
			code:    "ERR_STEP_MIN_RESOLUTION",
			field:   "stepOver",
			message: "横向步距 S 不能小于最小分辨率 0.01 mm",
		},
		{
			name:    "feed 0.004 below 0.01",
			mutate:  func(p *model.GrooveParams) { p.Feed = "0.004" },
			code:    "ERR_FEED_MIN_RESOLUTION",
			field:   "feed",
			message: "切削进给速度 F 不能小于最小分辨率 0.01 mm/r",
		},
		{
			name:    "feed 0.009 below 0.01",
			mutate:  func(p *model.GrooveParams) { p.Feed = "0.009" },
			code:    "ERR_FEED_MIN_RESOLUTION",
			field:   "feed",
			message: "切削进给速度 F 不能小于最小分辨率 0.01 mm/r",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := standardParams()
			tc.mutate(&p)
			_, issues, hasError := validate(p)
			if !hasError {
				t.Fatalf("expected validate() to report error, issues=%+v", issues)
			}
			is, ok := issueByCode(issues, tc.code)
			if !ok {
				t.Fatalf("missing issue code %s: %+v", tc.code, issues)
			}
			if is.Level != model.LevelError || is.Field != tc.field || is.Message != tc.message {
				t.Fatalf("issue = %+v, want error field=%q message=%q", is, tc.field, tc.message)
			}
		})
	}

	boundaries := []struct {
		name   string
		mutate func(p *model.GrooveParams)
	}{
		{name: "layer depth equals 0.01", mutate: func(p *model.GrooveParams) { p.LayerDepth = "0.01" }},
		{name: "step over equals 0.01", mutate: func(p *model.GrooveParams) { p.StepOver = "0.01" }},
		{name: "feed equals 0.01", mutate: func(p *model.GrooveParams) { p.Feed = "0.01" }},
	}
	for _, tc := range boundaries {
		t.Run(tc.name, func(t *testing.T) {
			p := standardParams()
			tc.mutate(&p)
			_, issues, hasError := validate(p)
			if hasError {
				t.Fatalf("expected validate() to accept 0.01, issues=%+v", issues)
			}
		})
	}
}

func TestUpwardRetractStepsUseRetractPhase(t *testing.T) {
	cases := map[string]model.GrooveParams{
		"standard": standardParams(),
		"safe retract": func() model.GrooveParams {
			p := standardParams()
			p.LayerDepth = "2.5"
			return p
		}(),
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			res := Calculate(p)
			assertValid(t, res)
			assertStepsConsistent(t, res)

			retractCount := 0
			for i := 1; i < len(res.Steps); i++ {
				prev, cur := res.Steps[i-1], res.Steps[i]
				if prev.MoveType == model.MoveG01 &&
					cur.MoveType == model.MoveG00 &&
					cur.ToZ == cur.FromZ &&
					cur.ToX > cur.FromX {
					retractCount++
					if cur.Phase != "retract" {
						t.Fatalf("step %d after cut is upward retract but phase = %q, want retract", i, cur.Phase)
					}
				}
			}
			if retractCount == 0 {
				t.Fatal("expected at least one upward retract step")
			}
		})
	}
}

func TestStepLimitExceededClearsResult(t *testing.T) {
	p := model.GrooveParams{
		D1:            "100",
		D2:            "94",
		L1:            "1",
		L2:            "70",
		L3:            "1",
		L4:            "68",
		W:             "2.0",
		LayerDepth:    "1",
		StepOver:      "0.01",
		Allowance:     "0",
		Feed:          "0.1",
		ZStart:        "3.0",
		AllowanceMode: model.AllowanceHorizontal,
		SafeRetract:   true,
	}
	res := Calculate(p)
	if res.Valid {
		t.Fatal("expected result to be invalid when step limit is exceeded")
	}
	is, ok := issueByCode(res.Issues, "ERR_STEP_LIMIT_EXCEEDED")
	if !ok {
		t.Fatalf("missing ERR_STEP_LIMIT_EXCEEDED issue: %+v", res.Issues)
	}
	if is.Level != model.LevelError {
		t.Fatalf("step limit issue level = %q, want error", is.Level)
	}
	wantMsg := "刀路总步数超过 100,000 步安全上限，请增大每层切深 n 或横向步距 S 后重试"
	if is.Message != wantMsg {
		t.Fatalf("step limit message = %q, want %q", is.Message, wantMsg)
	}
	if res.Geometry != nil || len(res.Layers) != 0 || len(res.Steps) != 0 ||
		len(res.GCodeLines) != 0 || res.GCodeText != "" || res.LayerCount != 0 || res.TotalCuts != 0 {
		t.Fatalf("step limit result must clear all generated output: %+v", res)
	}
}

func TestWarnings(t *testing.T) {
	t.Run("z start not positive", func(t *testing.T) {
		p := standardParams()
		p.ZStart = "0"
		res := Calculate(p)
		assertValid(t, res)
		is, ok := issueByCode(res.Issues, "WARN_Z_START_NOT_POS")
		if !ok {
			t.Fatalf("missing WARN_Z_START_NOT_POS: %+v", res.Issues)
		}
		if is.Level != model.LevelWarning || is.Field != "zStart" {
			t.Fatalf("zStart issue = %+v", is)
		}
		want := "初始安全定位 Z_start ≤ 0，刀具可能位于右端面左侧，存在碰撞工件端面风险"
		if is.Message != want {
			t.Fatalf("zStart message = %q, want %q", is.Message, want)
		}
	})
	t.Run("large feed", func(t *testing.T) {
		p := standardParams()
		p.Feed = "0.6"
		res := Calculate(p)
		assertValid(t, res)
		is, ok := issueByCode(res.Issues, "WARN_LARGE_FEED")
		if !ok {
			t.Fatalf("missing WARN_LARGE_FEED: %+v", res.Issues)
		}
		if is.Level != model.LevelWarning || is.Field != "feed" {
			t.Fatalf("feed issue = %+v", is)
		}
		want := "每转进给 F = 0.6 mm/r 偏大，请确认切槽刀片与机床刚性是否支持"
		if is.Message != want {
			t.Fatalf("feed message = %q, want %q", is.Message, want)
		}
	})
	t.Run("feed boundary not warning", func(t *testing.T) {
		p := standardParams()
		p.Feed = "0.5"
		res := Calculate(p)
		assertValid(t, res)
		if _, ok := issueByCode(res.Issues, "WARN_LARGE_FEED"); ok {
			t.Fatalf("F=0.5 should not warn: %+v", res.Issues)
		}
	})
}

func TestTC10_FanucFormatCompliance(t *testing.T) {
	re := regexp.MustCompile(`^(G00|G01)( X-?\d+\.(?:0|\d[1-9]?))?( Z-?\d+\.(?:0|\d[1-9]?))?( F\d+\.(?:0|\d[1-9]?))?$`)
	asym := standardParams()
	asym.L1 = "2"
	asym.L3 = "5"
	asym.L4 = "40"
	asym.L2 = "55"
	norm := standardParams()
	norm.AllowanceMode = model.AllowanceNormal
	cases := []model.GrooveParams{standardParams(), asym, norm, standardParamsWithProgram()}
	for ci, p := range cases {
		res := Calculate(p)
		assertValid(t, res)
		assertProgramConsistent(t, res, len(programLines(p.ProgramHeader)))
		motionStart := len(programLines(p.ProgramHeader))
		motionEnd := motionStart + len(res.Steps)
		for i, line := range res.GCodeLines {
			if strings.IndexFunc(line, func(r rune) bool { return r < 0x20 || r > 0x7E }) >= 0 {
				t.Fatalf("case %d line %d %q contains a character outside visible ASCII", ci, i+1, line)
			}
			isMotion := i >= motionStart && i < motionEnd
			if !isMotion {
				continue
			}
			if !re.MatchString(line) {
				t.Fatalf("case %d line %d %q does not match FANUC format regex", ci, i+1, line)
			}
			if strings.HasPrefix(line, "G01") && !strings.Contains(line, " F") {
				t.Fatalf("case %d line %d %q missing F", ci, i+1, line)
			}
			if strings.HasPrefix(line, "G00") && strings.Contains(line, " F") {
				t.Fatalf("case %d line %d %q must not have F", ci, i+1, line)
			}
			for _, field := range strings.Split(line, " ") {
				if field == "F0.0" {
					t.Fatalf("case %d line %d %q has zero feed", ci, i+1, line)
				}
			}
			for _, ch := range line {
				if !strings.ContainsRune("G0123456789.-XZ F", ch) {
					t.Fatalf("case %d line %d %q has forbidden char %q", ci, i+1, line, ch)
				}
			}
		}
	}
}

const (
	testProgramHeader = "T0101\nG99\nG00 Y0.25\nM03 S180\nM08"
	testProgramFooter = "M05\nM09\nM30"
)

func standardParamsWithProgram() model.GrooveParams {
	p := standardParams()
	p.ProgramHeader = testProgramHeader
	p.ProgramFooter = testProgramFooter
	return p
}

func TestProgramLinesSplitsTrimsAndDropsBlankLines(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{in: "", want: nil},
		{in: "   ", want: nil},
		{in: "\r\n\n \t\n", want: nil},
		{in: "T0101\nG99", want: []string{"T0101", "G99"}},
		{in: "T0101\r\nG99", want: []string{"T0101", "G99"}},
		{in: "  T0101 \r\n\r\n\tG99\t\n\n", want: []string{"T0101", "G99"}},
		{in: "M05\r\nM09\nM30", want: []string{"M05", "M09", "M30"}},
	}
	for _, tc := range cases {
		if got := programLines(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("programLines(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestProgramBlocksWrapMotionLines(t *testing.T) {
	withBlocks := Calculate(standardParamsWithProgram())
	bare := Calculate(standardParams())
	assertValid(t, withBlocks)
	assertValid(t, bare)
	assertProgramConsistent(t, withBlocks, 5)

	wantHeader := []string{"T0101", "G99", "G00 Y0.25", "M03 S180", "M08"}
	wantFooter := []string{"M05", "M09", "M30"}
	got := withBlocks.GCodeLines
	if len(got) != len(wantHeader)+len(bare.GCodeLines)+len(wantFooter) {
		t.Fatalf("total lines = %d, want %d", len(got), len(wantHeader)+len(bare.GCodeLines)+len(wantFooter))
	}
	for i, want := range wantHeader {
		if got[i] != want {
			t.Fatalf("header line %d = %q, want %q", i+1, got[i], want)
		}
	}
	motionEnd := len(wantHeader) + len(bare.GCodeLines)
	if !reflect.DeepEqual(got[len(wantHeader):motionEnd], bare.GCodeLines) {
		t.Fatal("motion lines changed after wrapping with program blocks")
	}
	if !reflect.DeepEqual(got[motionEnd:], wantFooter) {
		t.Fatalf("footer lines = %q, want %q", got[motionEnd:], wantFooter)
	}
	if withBlocks.Steps[0].LineNumber != 6 {
		t.Fatalf("first step line number = %d, want 6", withBlocks.Steps[0].LineNumber)
	}
	last := len(withBlocks.Steps) - 1
	if withBlocks.Steps[last].LineNumber != motionEnd {
		t.Fatalf("last step line number = %d, want %d", withBlocks.Steps[last].LineNumber, motionEnd)
	}
	if len(withBlocks.Steps) != len(bare.Steps) {
		t.Fatalf("steps = %d, want %d", len(withBlocks.Steps), len(bare.Steps))
	}
	for i := range withBlocks.Steps {
		a, b := withBlocks.Steps[i], bare.Steps[i]
		a.LineNumber, b.LineNumber = 0, 0
		if a != b {
			t.Fatalf("step %d differs beyond its line number: %+v vs %+v", i, a, b)
		}
	}
}

func TestProgramBlocksAreSplitTrimmedAndBlankLinesDropped(t *testing.T) {
	p := standardParams()
	p.ProgramHeader = "  T0101 \r\n\r\nG99\n\n"
	p.ProgramFooter = "\r\n M05 \n\nM30  "
	res := Calculate(p)
	assertValid(t, res)
	assertProgramConsistent(t, res, 2)
	if res.GCodeLines[0] != "T0101" || res.GCodeLines[1] != "G99" {
		t.Fatalf("header lines = %q", res.GCodeLines[:2])
	}
	n := len(res.GCodeLines)
	if res.GCodeLines[n-2] != "M05" || res.GCodeLines[n-1] != "M30" {
		t.Fatalf("footer lines = %q", res.GCodeLines[n-2:])
	}
	if res.Steps[0].LineNumber != 3 {
		t.Fatalf("first step line number = %d, want 3", res.Steps[0].LineNumber)
	}
}

func TestEmptyProgramBlocksOutputMotionLinesOnly(t *testing.T) {
	for _, blank := range []string{"", "   ", "\n", " \r\n\t\n"} {
		p := standardParams()
		p.ProgramHeader = blank
		p.ProgramFooter = blank
		res := Calculate(p)
		assertValid(t, res)
		assertStepsConsistent(t, res)
		if len(res.GCodeLines) != 1593 {
			t.Fatalf("program blocks %q: lines = %d, want 1593", blank, len(res.GCodeLines))
		}
	}
}

func fiftyOneLines() string {
	return strings.Repeat("M00\n", 50) + "M01"
}

func TestProgramBlockValidationErrors(t *testing.T) {
	const (
		headerASCII = "程序头仅支持英文、数字及 ASCII 符号，请勿包含中文注释"
		footerASCII = "程序尾仅支持英文、数字及 ASCII 符号，请勿包含中文注释"
	)
	cases := []struct {
		name    string
		header  string
		footer  string
		code    string
		field   string
		message string
	}{
		{
			name:    "chinese comment in header",
			header:  "T0101\n（粗加工）",
			code:    "ERR_HEADER_NON_ASCII",
			field:   "programHeader",
			message: headerASCII,
		},
		{
			name:    "chinese comment in footer",
			footer:  "M30 结束",
			code:    "ERR_FOOTER_NON_ASCII",
			field:   "programFooter",
			message: footerASCII,
		},
		{
			name:    "fullwidth semicolon",
			header:  "G01 X1.0；",
			code:    "ERR_HEADER_NON_ASCII",
			field:   "programHeader",
			message: headerASCII,
		},
		{
			name:    "no-break space",
			header:  "G00 X1.0\u00a0Z2.0",
			code:    "ERR_HEADER_NON_ASCII",
			field:   "programHeader",
			message: headerASCII,
		},
		{
			name:    "tab inside a line",
			header:  "G00\tX1.0",
			code:    "ERR_HEADER_NON_ASCII",
			field:   "programHeader",
			message: headerASCII,
		},
		{
			name:    "delete control character",
			header:  "M08\u007f",
			code:    "ERR_HEADER_NON_ASCII",
			field:   "programHeader",
			message: headerASCII,
		},
		{
			name:    "header over fifty lines",
			header:  fiftyOneLines(),
			code:    "ERR_HEADER_TOO_MANY_LINES",
			field:   "programHeader",
			message: "程序头超过 50 行上限（当前 51 行），请删减后再计算",
		},
		{
			name:    "footer over fifty lines",
			footer:  fiftyOneLines(),
			code:    "ERR_FOOTER_TOO_MANY_LINES",
			field:   "programFooter",
			message: "程序尾超过 50 行上限（当前 51 行），请删减后再计算",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := standardParamsWithProgram()
			if tc.header != "" {
				p.ProgramHeader = tc.header
			}
			if tc.footer != "" {
				p.ProgramFooter = tc.footer
			}
			res := Calculate(p)
			if res.Valid {
				t.Fatal("expected invalid result")
			}
			is, ok := issueByCode(res.Issues, tc.code)
			if !ok {
				t.Fatalf("missing issue code %s: %+v", tc.code, res.Issues)
			}
			if is.Level != model.LevelError || is.Field != tc.field {
				t.Fatalf("issue %s = %+v, want error on %q", tc.code, is, tc.field)
			}
			if is.Message != tc.message {
				t.Fatalf("issue %s message = %q, want %q", tc.code, is.Message, tc.message)
			}
			if res.Geometry != nil || len(res.Layers) != 0 || len(res.Steps) != 0 ||
				len(res.GCodeLines) != 0 || res.GCodeText != "" || res.LayerCount != 0 || res.TotalCuts != 0 {
				t.Fatalf("invalid result must not carry stale output: %+v", res)
			}
		})
	}
}

func TestProgramBlockValidationBoundaries(t *testing.T) {
	t.Run("fifty non-empty lines with blank lines interleaved are accepted", func(t *testing.T) {
		p := standardParams()
		p.ProgramHeader = "\n" + strings.Repeat("M00\n\n", 49) + "M01\n\n"
		p.ProgramFooter = strings.Repeat("M00\r\n", 49) + "M01"
		_, issues, hasError := validate(p)
		if hasError {
			t.Fatalf("expected validate() to accept fifty lines, issues=%+v", issues)
		}
	})

	t.Run("every visible ASCII character is accepted", func(t *testing.T) {
		var builder strings.Builder
		for ch := 0x21; ch <= 0x7E; ch++ {
			builder.WriteRune(rune(ch))
		}
		p := standardParams()
		p.ProgramHeader = builder.String()
		p.ProgramFooter = builder.String()
		res := Calculate(p)
		assertValid(t, res)
		if res.GCodeLines[0] != builder.String() {
			t.Fatalf("first line = %q", res.GCodeLines[0])
		}
	})

	t.Run("non-ascii and too many lines are both reported", func(t *testing.T) {
		p := standardParams()
		p.ProgramHeader = "（注释）\n" + fiftyOneLines()
		_, issues, hasError := validate(p)
		if !hasError {
			t.Fatal("expected validate() to report errors")
		}
		if _, ok := issueByCode(issues, "ERR_HEADER_NON_ASCII"); !ok {
			t.Fatalf("missing ERR_HEADER_NON_ASCII: %+v", issues)
		}
		if _, ok := issueByCode(issues, "ERR_HEADER_TOO_MANY_LINES"); !ok {
			t.Fatalf("missing ERR_HEADER_TOO_MANY_LINES: %+v", issues)
		}
	})

	t.Run("program block error is reported together with numeric parse errors", func(t *testing.T) {
		p := standardParamsWithProgram()
		p.W = "oops"
		p.ProgramFooter = "M30 注释"
		res := Calculate(p)
		if res.Valid {
			t.Fatal("expected invalid result")
		}
		if _, ok := issueByCode(res.Issues, "ERR_PARSE_DECIMAL"); !ok {
			t.Fatalf("missing ERR_PARSE_DECIMAL: %+v", res.Issues)
		}
		if _, ok := issueByCode(res.Issues, "ERR_FOOTER_NON_ASCII"); !ok {
			t.Fatalf("missing ERR_FOOTER_NON_ASCII: %+v", res.Issues)
		}
	})

	t.Run("one non-ascii issue per program block", func(t *testing.T) {
		p := standardParams()
		p.ProgramHeader = "（一）\n（二）\n（三）"
		_, issues, _ := validate(p)
		count := 0
		for _, is := range issues {
			if is.Code == "ERR_HEADER_NON_ASCII" {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("ERR_HEADER_NON_ASCII count = %d, want 1: %+v", count, issues)
		}
	})
}

func TestFeedFormatting(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"0.1", "F0.1"},
		{"0.10", "F0.1"},
		{"1", "F1.0"},
		{"1.00", "F1.0"},
		{"0.125", "F0.13"},
		{"0.13", "F0.13"},
		{"0.15000000000000002", "F0.15"},
		{"0.12000000000000001", "F0.12"},
		{"0.14000000000000001", "F0.14"},
		{"0.123456", "F0.12"},
		{"0.10001", "F0.1"},
		{"1.99999", "F2.0"},
		{"2.5000000000000004", "F2.5"},
	}
	for _, tc := range cases {
		p := standardParams()
		p.Feed = tc.in
		res := Calculate(p)
		assertValid(t, res)
		found := false
		for _, line := range res.GCodeLines {
			if strings.HasPrefix(line, "G01 ") {
				if !strings.HasSuffix(line, " "+tc.want) {
					t.Fatalf("feed %q: line %q does not end with %q", tc.in, line, tc.want)
				}
				found = true
			}
		}
		if !found {
			t.Fatalf("feed %q: no G01 lines found", tc.in)
		}
	}
}

func TestCoordFormatting(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"150", "150.0"},
		{"220", "220.0"},
		{"42.000", "42.0"},
		{"3.000", "3.0"},
		{"17.30", "17.3"},
		{"36.60", "36.6"},
		{"17.05", "17.05"},
		{"56.55", "56.55"},
		{"-42.45", "-42.45"},
		{"2.250", "2.25"},
		{"-12.646", "-12.65"},
		{"12.644", "12.64"},
		{"0", "0.0"},
		{"-0.004", "0.0"},
		{"-0.001", "0.0"},
	}
	for _, tc := range cases {
		d, err := decimal.NewFromString(tc.in)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.in, err)
		}
		if got := formatCoord(d); got != tc.want {
			t.Fatalf("formatCoord(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
