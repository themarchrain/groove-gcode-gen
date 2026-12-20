package model

// AllowanceMode 斜壁余量偏置计算模式
type AllowanceMode string

const (
	// AllowanceHorizontal Z向水平偏置 a_side（默认）
	AllowanceHorizontal AllowanceMode = "horizontal"
	// AllowanceNormal 垂直于斜壁的法向偏置 a_side / cos(alpha)
	AllowanceNormal AllowanceMode = "normal"
)

// IssueLevel 校验问题严重级别
type IssueLevel string

const (
	LevelError   IssueLevel = "error"
	LevelWarning IssueLevel = "warning"
)

// MoveType G指令运动类型
type MoveType string

const (
	MoveG00 MoveType = "G00"
	MoveG01 MoveType = "G01"
)

// GrooveParams 用户输入参数（十进制数字字符串，单位 mm 与 mm/r）
type GrooveParams struct {
	D1            string        `json:"d1"`
	D2            string        `json:"d2"`
	L1            string        `json:"l1"`
	L2            string        `json:"l2"`
	L3            string        `json:"l3"`
	L4            string        `json:"l4"`
	R1            string        `json:"r1"`
	R2            string        `json:"r2"`
	W             string        `json:"w"`
	LayerDepth    string        `json:"layerDepth"`
	StepOver      string        `json:"stepOver"`
	Allowance     string        `json:"allowance"`
	Feed          string        `json:"feed"`
	ZStart        string        `json:"zStart"`
	AllowanceMode AllowanceMode `json:"allowanceMode"`
	SafeRetract   bool          `json:"safeRetract"`
	ProgramHeader string        `json:"programHeader"`
	ProgramFooter string        `json:"programFooter"`
}

// ValidationIssue 参数校验错误或警示
type ValidationIssue struct {
	Level   IssueLevel `json:"level"`
	Field   string     `json:"field"`
	Code    string     `json:"code"`
	Message string     `json:"message"`
}

// ToolStep 单条刀路运动步（一条指令对应一行 G 代码，驱动仿真与代码高亮同步）
type ToolStep struct {
	Index      int      `json:"index"`
	LineNumber int      `json:"lineNumber"`
	LayerIndex int      `json:"layerIndex"`
	MoveType   MoveType `json:"moveType"`
	Phase      string   `json:"phase"`
	FromZ      float64  `json:"fromZ"`
	FromX      float64  `json:"fromX"`
	ToZ        float64  `json:"toZ"`
	ToX        float64  `json:"toX"`
	GCodeLine  string   `json:"gcodeLine"`
}

// LayerSummary 每一层的几何计算快照（用于 UI 展示与仿真底图余量辅助信息）
type LayerSummary struct {
	LayerIndex  int     `json:"layerIndex"`
	TargetX     float64 `json:"targetX"`
	RetractX    float64 `json:"retractX"`
	ZLeftBound  float64 `json:"zLeftBound"`
	ZRightBound float64 `json:"zRightBound"`
	ZProgMin    float64 `json:"zProgMin"`
	ZProgMax    float64 `json:"zProgMax"`
	ZMid        float64 `json:"zMid"`
	CutCount    int     `json:"cutCount"`
	AvailableW  float64 `json:"availableW"`
}

// CornerFilletPreview 槽底单侧圆角的几何快照（Z 为轴向坐标，R 类字段为半径而非直径）
type CornerFilletPreview struct {
	Radius            float64 `json:"radius"`            // 理论圆角半径 Rk（0 表示无圆角）
	CenterZ           float64 `json:"centerZ"`           // 圆心 Z
	CenterR           float64 `json:"centerR"`           // 圆心半径 R（非直径）
	WallTanZ          float64 `json:"wallTanZ"`          // 斜壁理论切点 Z
	WallTanR          float64 `json:"wallTanR"`          // 斜壁理论切点半径
	BottomTanZ        float64 `json:"bottomTanZ"`        // 槽底理论切点 Z
	EffectiveRadius   float64 `json:"effectiveRadius"`   // 等距余量圆弧半径 max(Rk - a_side, 0)
	AllowanceWallTanZ float64 `json:"allowanceWallTanZ"` // 等距圆弧上端切点 Z
	AllowanceWallTanR float64 `json:"allowanceWallTanR"` // 等距圆弧上端切点半径
	AllowanceBotTanZ  float64 `json:"allowanceBotTanZ"`  // 等距圆弧底端切点 Z（等于 CenterZ）
}

// GeometryPreview 供 Canvas 绘制静态轮廓与余量线的数值快照
type GeometryPreview struct {
	DMajor                float64             `json:"dMajor"`
	DMinor                float64             `json:"dMinor"`
	XTarget               float64             `json:"xTarget"`
	ZPointA               float64             `json:"zPointA"`
	ZPointB               float64             `json:"zPointB"`
	ZPointC               float64             `json:"zPointC"`
	ZPointD               float64             `json:"zPointD"`
	ZRightAllowanceTop    float64             `json:"zRightAllowanceTop"`
	ZLeftAllowanceTop     float64             `json:"zLeftAllowanceTop"`
	ZRightAllowanceBottom float64             `json:"zRightAllowanceBottom"`
	ZLeftAllowanceBottom  float64             `json:"zLeftAllowanceBottom"`
	ToolWidth             float64             `json:"toolWidth"`
	ZStart                float64             `json:"zStart"`
	RightFillet           CornerFilletPreview `json:"rightFillet"`
	LeftFillet            CornerFilletPreview `json:"leftFillet"`
}

// CalculateResult 计算接口总响应
type CalculateResult struct {
	Valid      bool              `json:"valid"`
	Issues     []ValidationIssue `json:"issues"`
	Geometry   *GeometryPreview  `json:"geometry"`
	Layers     []LayerSummary    `json:"layers"`
	Steps      []ToolStep        `json:"steps"`
	GCodeLines []string          `json:"gcodeLines"`
	GCodeText  string            `json:"gcodeText"`
	TotalCuts  int               `json:"totalCuts"`
	LayerCount int               `json:"layerCount"`
	Truncated  bool              `json:"truncated"`
}
