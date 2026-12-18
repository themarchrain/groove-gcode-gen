# 数控车床外圆倒梯形细腰槽粗加工 G 代码生成工具 — 架构与开发文档集

## 1. 文档定位

本文档集为 `groove-gcode-gen` 从 0 到 1 开发的技术架构说明、算法规格、界面设计标准及分阶段验收依据。开发阶段以本系列文档作为唯一需求与技术真源；验收阶段按第 06 篇验收清单逐项核验。

## 2. 产品定位与严格边界

本工具面向 Windows PC 端，用于生成 FANUC（发那科）数控车床加工**外圆倒梯形“细腰槽”**的粗加工走刀 G 代码。

### 2.1 核心业务闭环
1. 参数输入：在表单中输入零件几何尺寸、切槽刀参数、切削步距及安全参数。
2. 校验与计算：执行几何合法性、工艺防呆与防撞校验，生成结构化刀路序列与 FANUC 格式 G 代码。
3. 动态仿真：在 2D 剖面画布中动态演示从上至下分层、层内“中 → 左 → 右”切削过程，区分 `G00` 与 `G01`。
4. 预览与导出：支持 G 代码行与仿真刀位双向联动、一键复制及导出本地文本/数控程序文件。

### 2.2 明确不纳入范围的功能
- 仅支持“直底、左右斜壁（允许左右不对称）外圆倒梯形槽”，不扩展圆弧槽、矩形槽或异形槽。
- 仅生成粗加工走刀代码，不包含精加工光刀路径。
- 不使用 `G02`、`G03` 圆弧指令，不涉及刀尖圆弧半径补偿（`G41`、`G42`）。
- 仅输出纯 `G00` 与 `G01` 走刀代码，不自动添加程序号（`Oxxxx`）、行号（`Nxx`）、换刀指令、主轴启停与转速、冷却液开关及 `M30` 结束符。

## 3. 锁定技术栈

| 层级 | 选型 | 版本/包名要求 | 用途说明 |
| :--- | :--- | :--- | :--- |
| 桌面容器 | Wails v2 | `github.com/wailsapp/wails/v2` | Windows 原生窗口壳，调用系统 WebView2，输出单文件 `.exe` |
| 后端语言 | Go | Go 1.25+ | 几何计算内核、校验引擎、G 代码格式化、原生文件保存与配置持久化 |
| 十进制精度 | shopspring/decimal | `github.com/shopspring/decimal` | 消除二进制浮点误差，防止漏切最后一刀或产生无效空切 |
| 前端框架 | Vue 3 + TypeScript | Vue 3.4+ / Vite 5+ | 参数表单状态管理、仿真播放控制、代码预览界面 |
| UI 组件库 | Naive UI | `naive-ui` + `vfonts` + `@vicons/ionicons5` | 表单、输入框、提示、主题配置（`NConfigProvider`） |
| 图形仿真 | HTML5 Canvas 2D | 浏览器原生 2D Context | 零件回转体剖面绘制、矩形切槽刀实体渲染、`G00`/`G01` 动态轨迹播放 |

## 4. 文档目录索引

| 序号 | 文件 | 核心内容 |
| :--- | :--- | :--- |
| 01 | [01-architecture-and-setup.md](./01-architecture-and-setup.md) | 系统分层架构、工程目录结构、Wails v2 + Naive UI 初始化步骤、前后端接口契约 |
| 02 | [02-domain-math-and-cam-spec.md](./02-domain-math-and-cam-spec.md) | 坐标系与对刀口径、十进制精度策略、斜壁余量计算、分层与“中→左→右”算法、防撞规则与标准算例 |
| 03 | [03-validation-and-gcode-spec.md](./03-validation-and-gcode-spec.md) | Error/Warning 校验规则矩阵、FANUC 强制小数点格式规范、导出与预设持久化规范 |
| 04 | [04-ui-design-and-interaction-spec.md](./04-ui-design-and-interaction-spec.md) | 视觉系统与 Design Tokens、Naive UI 主题配置、三区工作台布局、交互细节与安全声明 |
| 05 | [05-canvas-simulation-spec.md](./05-canvas-simulation-spec.md) | 物理与屏幕坐标映射、双视口模式、6 层绘制管线、刀具实体渲染与播放状态机 |
| 06 | [06-implementation-plan-and-acceptance.md](./06-implementation-plan-and-acceptance.md) | M1~M4 里程碑开发计划、开发者自测要求与架构师逐项验收清单 |
