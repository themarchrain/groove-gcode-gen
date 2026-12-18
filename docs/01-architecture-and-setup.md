# 01 — 系统架构与 0→1 工程初始化规范

## 1. 系统分层架构

系统采用前后端分离的本地桌面架构：核心领域逻辑（几何、校验、CAM 规划、G 代码生成、文件 I/O）全部收口于 Go 层；前端仅负责界面展示、表单交互、播放控制与 Canvas 图形插值渲染，禁止在前端独立重算刀路坐标，以保证“画布演示轨迹”与“导出 G 代码”源于同一份结构化数据源。

```mermaid
flowchart TB
    subgraph Frontend["前端层 (Vue 3 + TypeScript + Naive UI)"]
        UI_Form["参数输入与实时校验区 (ParamForm.vue)"]
        UI_Canvas["2D 刀路动态仿真引擎 (ToolpathCanvas.vue)"]
        UI_Code["G 代码同步高亮与控制区 (GCodeViewer.vue)"]
    end

    subgraph Bridge["Wails v2 IPC 绑定层"]
        Bindings["wailsjs/go/main/App (自动生成 TS 绑定)"]
    end

    subgraph Backend["Go 后端应用层 (app.go)"]
        AppService["App 绑定方法 (Calculate / ExportGCode / LoadPreset / SavePreset)"]
        Dialog["Wails Runtime 原生保存对话框"]
    end

    subgraph Domain["Go 领域核心层 (internal/)"]
        Validator["防呆校验器 (internal/cam/validator.go)"]
        Planner["CAM 规划与 G 代码生成器 (internal/cam/planner.go)"]
        Model["领域模型与 DTO (internal/model/types.go)"]
        Config["用户预设本地持久化 (internal/config/preset.go)"]
    end

    UI_Form -->|"GrooveParams"| Bindings
    Bindings --> AppService
    AppService --> Validator
    AppService --> Planner
    AppService --> Dialog
    AppService --> Config
    Validator --> Model
    Planner --> Model
    AppService -->|"CalculateResult (ToolSteps + GCodeLines + Issues)"| Bindings
    Bindings --> UI_Code
    Bindings --> UI_Canvas
```

## 2. 目标工程目录结构

```text
groove-gcode-gen/
├── docs/                                   # 本架构与开发规格文档目录
├── main.go                                 # Wails v2 启动入口、窗口尺寸与 Windows 主题配置
├── app.go                                  # 暴露给前端的绑定方法（不直接编写复杂算法）
├── wails.json                              # Wails 项目构建与前端脚本配置
├── go.mod
├── go.sum
├── internal/
│   ├── model/
│   │   └── types.go                        # 输入参数、校验结果、刀路步骤、返回总结构定义
│   ├── cam/
│   │   ├── decimal_util.go                 # 十进制精度转换与 FANUC 格式化辅助函数
│   │   ├── validator.go                    # Error / Warning 防呆校验逻辑
│   │   ├── planner.go                      # 分层计算、中→左→右走刀规划、抬刀防撞与退刀生成
│   │   └── planner_test.go                 # 单元测试（含标准算例、浮点边界、防撞与余数用例）
│   └── config/
│       └── preset.go                       # 本地 JSON 预设读取与保存（os.UserConfigDir）
└── frontend/
    ├── package.json
    ├── tsconfig.json
    ├── index.html
    └── src/
        ├── main.ts                         # Vue 入口与 vfonts 字体引入
        ├── App.vue                         # NConfigProvider / NMessageProvider 与三区主布局
        ├── theme/
        │   └── naiveTheme.ts               # Naive UI GlobalThemeOverrides 与工程视觉 Token
        ├── types/
        │   └── cam.ts                      # 视图层辅助类型与 Wails 绑定类型别名
        ├── composables/
        │   └── usePlayback.ts              # requestAnimationFrame 播放状态机与时间轴控制
        └── components/
            ├── HeaderBar.vue               # 顶部工具栏（余量模式切换、示例载入、安全提示状态）
            ├── GrooveDiagramSvg.vue        # 静态 SVG 几何符号标注图（辅助理解 D/d/L1/L2/N1/N2/W）
            ├── ParamForm.vue               # 左侧参数填空表单与 Error/Warning 展示
            ├── ToolpathCanvas.vue          # HTML5 Canvas 2D 剖面渲染与刀路动画画布
            ├── PlaybackControls.vue        # 播放、暂停、单步、倍速、进度条与视角切换控件
            ├── GCodeViewer.vue             # G 代码行号视图、同步高亮、一键复制与导出按钮
            └── SafetyBanner.vue            # 底部不可折叠的安全操作声明横幅
```

## 3. 从 0 到 1 环境初始化步骤

### 3.1 前置工具链检查
开发环境需满足：
- Go `1.25+`（确认 `%USERPROFILE%\go\bin` 已加入系统 `PATH`）
- Node.js `20+`（当前环境为 `24.22.1`）
- Wails v2 CLI：

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails version
wails doctor
```

`wails doctor` 需确认 Go、Node、npm、WebView2 及 NSIS（如需制作安装包，单文件 `.exe` 可不装 NSIS）状态正常。

### 3.2 初始化项目骨架
在工作区 `d:\develop\Projects\GoProjects\toys` 下执行：

```powershell
wails init -n groove-gcode-gen -t vue-ts
cd groove-gcode-gen
```

安装 Go 依赖：

```powershell
go get github.com/shopspring/decimal
```

安装前端依赖（在 `frontend/` 目录下执行）：

```powershell
cd frontend
npm install naive-ui vfonts @vicons/ionicons5
```

### 3.3 `wails.json` 基础配置
确认项目根目录 `wails.json` 包含以下核心字段：

```json
{
  "$schema": "https://wails.io/schemas/config.v2.json",
  "name": "groove-gcode-gen",
  "outputfilename": "groove-gcode-gen",
  "frontend:install": "npm install",
  "frontend:build": "npm run build",
  "frontend:dev:watcher": "npm run dev",
  "frontend:dev:server_url": "http://localhost:5173",
  "author": {
    "name": "",
    "email": ""
  }
}
```

### 3.4 `main.go` 窗口与启动配置
桌面端工作台需要足够的水平空间容纳参数区与仿真画布，推荐初始尺寸与最小尺寸限制如下：

```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "外圆倒梯形细腰槽粗加工 G 代码生成工具",
		Width:     1360,
		Height:    840,
		MinWidth:  1120,
		MinHeight: 720,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 244, G: 246, B: 249, A: 255},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			Theme:               windows.Light,
			WindowIsTranslucent: false,
			DisableWebView2Check: false,
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}
```

## 4. 前后端通信契约（Go DTO 定义）

以下结构体定义于 `internal/model/types.go`，由 Wails 自动生成对应的 TypeScript 类型文件至 `frontend/wailsjs/go/models.ts`。

> **设计约束**：所有用户输入数值在 Go 端接收结构体中使用 `string` 或 `float64` 传输时，建议前端以 `string` 或精确十进制数传入，在 Go 端立即通过 `decimal.NewFromString`（或先格式化为短十进制字符串）解析，避免 JSON float64 传参引入二进制舍入误差。以下契约采用 `float64` 与后端清洗或直接采用 `string` 字段均可；为配合 Naive UI `NInputNumber` 并保证小数位保留（如 `F` 参数 `0.10` vs `0.1`），推荐 **`Params` 中的数值使用 `float64`，而进给 `F` 额外支持或以原始输入文本保留显示，或全部数值采用十进制字符串传入**。综合考量，**核心字段全部采用 `float64`（在 Go 端以 `decimal.NewFromFloat` 立即转十进制）+ `FeedDisplay string`（或统一用 `string`）**。
> 为彻底根除 JS 浮点数传参精度问题并忠实保留 `F` 设定小数位，本规格锁定如下方案：**前端表单绑定的计算模型为 `number | null`，调用 Go 接口前转换为十进制字符串（`val.toString()`）传入 `GrooveParams` 的字符串字段，或者在 Go 端对 `float64` 按最多 6 位小数转十进制**。这里统一使用**十进制字符串字段（Decimal String）**作为契约标准，既能用 `decimal.NewFromString` 无损解析，也能完整保留 `F`（例如 `"0.1"` 或 `"0.15"`）的设定小数位。

```go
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
	D             string        `json:"dMajor"`        // 零件大径 D
	SmallD        string        `json:"dMinor"`        // 槽底小径 d
	L1            string        `json:"l1"`            // 右侧槽口距离 L1（正数）
	L2            string        `json:"l2"`            // 左侧槽口距离 L2（正数）
	N1            string        `json:"n1"`            // 右侧槽底距离 N1（正数）
	N2            string        `json:"n2"`            // 左侧槽底距离 N2（正数）
	W             string        `json:"w"`             // 切槽刀宽度 W
	LayerDepth    string        `json:"layerDepth"`    // 每层切深 n（直径方向）
	StepOver      string        `json:"stepOver"`      // 横向步距 S
	Allowance     string        `json:"allowance"`     // 粗加工留余量 A（直径方向总余量）
	Feed          string        `json:"feed"`          // 切削进给速度 F
	ZStart        string        `json:"zStart"`        // 初始进刀安全 Z（默认 "3.0"）
	AllowanceMode AllowanceMode `json:"allowanceMode"` // 余量计算口径：horizontal | normal
	SafeRetract   bool          `json:"safeRetract"`   // 当 n >= 2.0 时是否启用安全抬刀高度保护
}

// ValidationIssue 参数校验错误或警示
type ValidationIssue struct {
	Level   IssueLevel `json:"level"`   // error 或 warning
	Field   string     `json:"field"`   // 关联字段名（对应 GrooveParams json tag，全局问题可为空）
	Code    string     `json:"code"`    // 规则编号，如 ERR_GEOMETRY_ORDER
	Message string     `json:"message"` // 面向操作人员的中文说明
}

// ToolStep 单条刀路运动步（一条指令对应一行 G 代码，驱动仿真与代码高亮同步）
type ToolStep struct {
	Index      int      `json:"index"`      // 从 0 开始的步序号
	LineNumber int      `json:"lineNumber"` // 对应 G 代码行号（从 1 开始）
	LayerIndex int      `json:"layerIndex"` // 所属切削层号（0 表示定位/退刀，1..N 表示第 i 层）
	MoveType   MoveType `json:"moveType"`   // G00 或 G01
	Phase      string   `json:"phase"`      // 阶段标识：approach | plunge_mid | step_left | step_right | retract | exit
	FromZ      float64  `json:"fromZ"`      // 起点 Z（程序坐标，左刃口位置）
	FromX      float64  `json:"fromX"`      // 起点 X（直径值）
	ToZ        float64  `json:"toZ"`        // 终点 Z（程序坐标，左刃口位置）
	ToX        float64  `json:"toX"`        // 终点 X（直径值）
	GCodeLine  string   `json:"gcodeLine"`  // 对应的单行 FANUC G 代码文本
}

// LayerSummary 每一层的几何计算快照（用于 UI 展示与仿真底图余量辅助信息）
type LayerSummary struct {
	LayerIndex   int     `json:"layerIndex"`   // 层号 1..N
	TargetX      float64 `json:"targetX"`      // 当前层目标切削直径 X_i
	RetractX     float64 `json:"retractX"`     // 当前层单刀完成后抬刀高度 X_retract
	ZLeftBound   float64 `json:"zLeftBound"`   // 扣除余量后的槽内左边界（负值）
	ZRightBound  float64 `json:"zRightBound"`  // 扣除余量后的槽内右边界（负值）
	ZProgMin     float64 `json:"zProgMin"`     // 允许的最小 Z 指令（最左）
	ZProgMax     float64 `json:"zProgMax"`     // 允许的最大 Z 指令（最右）
	ZMid         float64 `json:"zMid"`         // 当前层第一刀中点 Z_mid
	CutCount     int     `json:"cutCount"`     // 本层总下刀次数
	AvailableW   float64 `json:"availableW"`   // 当前层可用槽宽（ZRightBound - ZLeftBound）
}

// GeometryPreview 供 Canvas 绘制静态轮廓与余量线的数值快照
type GeometryPreview struct {
	DMajor         float64 `json:"dMajor"`
	DMinor         float64 `json:"dMinor"`
	XTarget        float64 `json:"xTarget"`        // d + A
	ZPointA        float64 `json:"zPointA"`        // -L1
	ZPointB        float64 `json:"zPointB"`        // -L2
	ZPointC        float64 `json:"zPointC"`        // -N1
	ZPointD        float64 `json:"zPointD"`        // -N2
	ZRightAllowanceTop    float64 `json:"zRightAllowanceTop"`    // 大径 D 处右斜壁余量起点 Z
	ZLeftAllowanceTop     float64 `json:"zLeftAllowanceTop"`     // 大径 D 处左斜壁余量起点 Z
	ZRightAllowanceBottom float64 `json:"zRightAllowanceBottom"` // 目标底径 X_target 处右斜壁余量终点 Z
	ZLeftAllowanceBottom  float64 `json:"zLeftAllowanceBottom"`  // 目标底径 X_target 处左斜壁余量终点 Z
	ToolWidth      float64 `json:"toolWidth"`      // 刀宽 W
	ZStart         float64 `json:"zStart"`         // 起始 Z
}

// CalculateResult 计算接口总响应
type CalculateResult struct {
	Valid       bool              `json:"valid"`       // 无 Error 级问题时为 true
	Issues      []ValidationIssue `json:"issues"`      // 错误与警告列表
	Geometry    *GeometryPreview  `json:"geometry"`    // 几何轮廓快照（有 Error 时可为 nil）
	Layers      []LayerSummary    `json:"layers"`      // 各层汇总
	Steps       []ToolStep        `json:"steps"`       // 全部有序刀路步骤
	GCodeLines  []string          `json:"gcodeLines"`  // 纯 G00/G01 文本行列表
	GCodeText   string            `json:"gcodeText"`   // 换行拼接后的完整 G 代码文本
	TotalCuts   int               `json:"totalCuts"`   // 总下刀切削次数
	LayerCount  int               `json:"layerCount"`  // 实际生成层数
	Truncated   bool              `json:"truncated"`   // 是否因深层宽度 < W 提前停止分层
}
```

### 4.1 `App` 暴露方法签名
`app.go` 对前端暴露以下 4 个方法：
1. `Calculate(params model.GrooveParams) model.CalculateResult`：执行校验、CAM 计算并返回完整刀路与 G 代码。
2. `ExportGCode(gcodeText string, defaultName string) (string, error)`：调起系统 `runtime.SaveFileDialog`（默认过滤 `*.nc`, `*.txt`, `*.*`），写入 UTF-8 纯文本并返回保存路径（用户取消时返回 `""` 与 `nil`）。
3. `LoadPreset() (model.GrooveParams, error)`：读取用户配置目录下的上一次保存的参数；首次启动文件不存在时返回默认空值或参考初始值（含 `ZStart: "3.0"`, `AllowanceMode: "horizontal"`, `SafeRetract: true`）。
4. `SavePreset(params model.GrooveParams) error`：持久化当前表单参数，方便连续使用同一把刀或同系列零件参数。
