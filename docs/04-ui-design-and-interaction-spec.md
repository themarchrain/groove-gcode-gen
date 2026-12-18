# 04 — UI 视觉审美规范与交互设计详案（Naive UI）

## 1. 视觉定位与色彩系统

本软件定位为**精密工业桌面端工作台**，采用“外围冷灰高可读浅色控制区 + 深炭蓝 CAD/CAM 工程仿真视口”的复合视觉方案，兼顾车间强光屏幕可读性与刀路图形高对比度。

### 1.1 Design Tokens（设计变量）

| 类别 | Token 名称 | 色值 | 用途 |
| :--- | :--- | :--- | :--- |
| **工作台表面** | `--bg-app` | `#F4F6F9` | 主窗口底色 |
| | `--bg-panel` | `#FFFFFF` | 参数卡片、工具栏、G 代码面板背景 |
| | `--border-subtle` | `#E2E8F0` | 面板分割线、1px 结构边框 |
| **品牌与交互** | `--color-primary` | `#2563EB` | 主操作按钮、激活边框、聚焦态 |
| | `--color-primary-hover` | `#1D4ED8` | 悬浮状态 |
| | `--color-primary-pressed` | `#1E40AF` | 按下状态 |
| **语义警示** | `--color-error` | `#DC2626` | Error 级校验拦截 |
| | `--color-warning` | `#D97706` | Warning 级工艺风险提示与安全横幅强调 |
| | `--color-success` | `#059669` | 复制/导出成功反馈 |
| **仿真画布（深色）** | `--canvas-bg` | `#0B1120` | Canvas 2D 画布背景 |
| | `--canvas-grid` | `#1E293B` | 背景毫米参考网格 |
| | `--canvas-stock` | `#475569` | 毛坯外圆轮廓与中心线 |
| | `--canvas-target` | `#E2E8F0` | 最终倒梯形槽理论轮廓 `a-c-d-b` |
| | `--canvas-allowance` | `#F59E0B` | 粗加工留余量安全边界线（虚线） |
| | `--canvas-g00` | `#64748B` | `G00` 空移轨迹（虚线） |
| | `--canvas-g01` | `#22D3EE` | `G01` 切削进给轨迹（实线） |
| | `--canvas-active` | `#FB7185` | 当前正在执行的轨迹段高亮 |
| | `--canvas-tool-body` | `rgba(56, 189, 248, 0.28)` | 切槽刀体 `W` 填充 |
| | `--canvas-tool-edge` | `#34D399` | 切槽刀**左侧刃口**对零基准线（高亮加粗） |

### 1.2 字体与排版规则
- 引入 `vfonts/Lato.css`（或系统优先无衬线体 `"Microsoft YaHei UI", "Segoe UI", sans-serif`）与 `vfonts/FiraCode.css`（等宽字体 `"Fira Code", "Consolas", monospace`）。
- 所有 `NInputNumber`、HUD 坐标读数、层参数摘要及 G 代码文本区统一启用 `font-variant-numeric: tabular-nums`，保证数字宽度对齐。

---

## 2. Naive UI 主题配置（`frontend/src/theme/naiveTheme.ts`）

根组件 `App.vue` 必须以 `NConfigProvider` 包裹全应用，注入中文语言包（`zhCN`, `dateZhCN`）与 `GlobalThemeOverrides`：

```ts
import type { GlobalThemeOverrides } from 'naive-ui'

export const camThemeOverrides: GlobalThemeOverrides = {
  common: {
    primaryColor: '#2563EB',
    primaryColorHover: '#1D4ED8',
    primaryColorPressed: '#1E40AF',
    primaryColorSuppl: '#3B82F6',
    borderRadius: '6px',
    fontSize: '13px',
    heightMedium: '32px',
    heightSmall: '28px',
    bodyColor: '#F4F6F9',
    cardColor: '#FFFFFF',
    borderColor: '#E2E8F0',
  },
  Card: {
    paddingSmall: '12px 14px',
    titleFontSizeSmall: '13px',
    titleFontWeight: '600',
  },
  Form: {
    labelFontSizeTopMedium: '12px',
    feedbackFontSizeMedium: '11px',
  },
  InputNumber: {
    paddingSmall: '0 8px',
  },
}
```

> 根容器同时嵌套 `<n-message-provider>`，用于剪贴板复制、文件导出、示例载入等轻量反馈。

---

## 3. 工作台三区空间布局

窗口默认尺寸 `1360 × 840`（最小 `1120 × 720`），采用全屏无全局滚动条的桌面应用布局（内部面板独立滚动）：

```text
+-----------------------------------------------------------------------------+
| [顶部工具栏 HeaderBar 44px]                                                  |
|  标题 | 余量模式开关(Z向水平/斜壁法向) | 载入测试算例 | 重置默认 | 安全提示徽章   |
+-------------------------------+---------------------------------------------+
| [左侧参数区 ParamForm 370px]   | [右上 仿真画布区 ToolpathCanvas 占 ~62% 高度] |
|  1. 交互式 SVG 剖面图例         |   - 左上悬浮 HUD：当前层/指令/Z/X/[Z, Z+W]     |
|     (悬停输入框高亮对应尺寸符号)  |   - 右上悬浮图例：G00/G01/余量/左刃口           |
|  2. 零件几何尺寸 (D, d, L1..L2) |   - 主画布 (自适应 ResizeObserver)            |
|  3. 刀具与切削 (W, n, S, A, F)  |   - 底部播放条：播放/暂停/重播/单步/倍速/进度/视角 |
|  4. 安全与防撞 (Z_start, 保护)  +---------------------------------------------+
|  5. 校验汇总区 (Error/Warning)  | [右下 G 代码区 GCodeViewer 占 ~38% 高度]      |
|  [主按钮: 计算并生成 G 代码]    |   - 统计条(总层数/总刀数/截断状态) + 复制 + 导出  |
|                               |   - 带行号纯代码列表 (点击跳转刀位，播放自动滚动)  |
+-------------------------------+---------------------------------------------+
| [底部常驻安全声明横幅 SafetyBanner 34px]                                      |
|  安全提示：数控车床加工涉及人身与设备安全，生成代码首次正式切削前务必仿真或空运行核对 |
+-----------------------------------------------------------------------------+
```

---

## 4. 各区域交互细节规范

### 4.1 交互式几何示意图（`GrooveDiagramSvg.vue`）
- 位于左侧面板顶部（高度约 `130px`），以简洁工程线框标出：`O`、`F` 基准端面、`D`、`d`、`a / b / c / d` 四拐点、`L1`、`N1`、`N2`、`L2` 以及右端上方待命切槽刀 `W`（突出显示左刃口基准）。
- **聚焦联动**：当用户聚焦或鼠标悬停于左侧表单的任一几何参数框（如 `N1`）时，SVG 中对应标注线与字母切换为高亮蓝色（`#2563EB`），辅助零基础操作员核对方向，降低填错率。

### 4.2 参数表单规范（`ParamForm.vue`）
采用双列紧凑栅格（`NGrid :cols="2" :x-gap="10"`）排布，节省垂直空间，减少滚动：
1. **零件几何尺寸**：`D`（大径）、`d`（小径）、`L1`、`N1`、`L2`、`N2`（6 个参数 3 行 2 列；其中 `L1/N1` 左右对应，或按左/右逻辑配对，每项右侧带单位后缀 `mm`）。
2. **刀具与切削参数**：`W`（刀宽）、`n`（每层切深）、`S`（横向步距）、`A`（直径总余量）、`F`（进给速度，单位 `mm/r`）。
3. **安全与策略参数**：
   - `Z_start`（初始安全 Z，默认 `3.0`）
   - `SafeRetract` 开关（当 `n ≥ 2.0` 时自动保护抬刀高度，默认开启）
   - `AllowanceMode`（位于工具栏或参数区，单选 `Z 向水平偏置（默认）` / `斜壁法向偏置`，附 `NTooltip` 说明公式差异）。
4. **数值输入防呆**：
   - 使用 `NInputNumber`，禁用科学计数法展示，精度步长合理（`step: 0.1`），支持键盘上下微调与直接键入，禁止滚动鼠标滚轮误改输入框数值（在 `wheel` 事件中当未刻意操作或失焦时不改变，或统一监听并 blur 防误触）。
   - 支持按 `Enter` 快捷触发“计算并生成 G 代码”。
5. **校验展示**：
   - 存在 `error` 时，对应表单项边框变红并在下方显示错误文案，主画布与 G 代码区显示明确的拦截提示（清空旧代码，防止误导出旧参数产物！）。
   - 存在 `warning` 时，在表单底部的紧凑警告折叠条/Alert 中列出全部警示（黄色 `type="warning"`），但不阻止预览与导出。

### 4.3 右侧 G 代码与联动区（`GCodeViewer.vue`）
- **标题栏与摘要**：显示 `共 X 层 · Y 刀 · Z 行指令`；若触发深层宽度截断，显示橙色 Tag `已于第 k 层截断`。
- **操作按钮**：
  - `复制代码`（次按钮，图标 `CopyOutline`）
  - `导出 G 代码`（主按钮，图标 `DownloadOutline`，调起 Go 原生保存对话框）
- **代码列表区**：
  - 左侧行号列（灰色不可选），右侧纯指令列（如 `G00 X52.500 Z3.000`）。
  - 为 `G00` 与 `G01` 添加轻微语义着色（如 `G00` 关键字浅灰蓝，`G01` 关键字深青色，`F` 值琥珀色），文本复制与导出仍为纯无格式文本。
  - **双向联动**：
    1. 播放仿真时，当前执行步对应的 `lineNumber` 行高亮浅蓝背景，并自动平滑滚动至视口可见范围（`scrollIntoView({ block: 'nearest' })`）。
    2. 暂停或播放状态下，点击代码区任意一行，仿真画布立即跳转至该行指令结束状态（或高亮该行运动轨迹段），便于逐行查错。

### 4.4 底部安全声明（`SafetyBanner.vue`）
- 常驻窗口底部，不可关闭、不可折叠。
- 固定文案：
  > **安全操作声明**：数控车床加工涉及人身与设备安全，所有自动生成的 G 代码在首次正式切削前，务必先经过数控仿真软件验证，或在机床上抬高刀偏、空运行核对轨迹无误后再装夹试切。
