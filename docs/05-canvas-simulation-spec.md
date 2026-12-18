# 05 — HTML5 Canvas 2D 剖面渲染与动态仿真规格书

## 1. 渲染与视口设计目标

Canvas 仿真画布（`ToolpathCanvas.vue`）用于将 Go 内核输出的 `GeometryPreview`、`LayerSummary[]` 与 `ToolStep[]` 可视化为可交互、可逐帧查错的数控车床回转体剖面刀路动画。

---

## 2. 物理坐标与画布坐标映射

### 2.1 机床物理空间到画布空间变换
在零件剖面图上，以物理坐标 `(z, r)` 表示位置，其中 `z` 为轴向程序坐标（向右为正、向左为负），`r = x / 2` 为径向半径（`x` 为直径编程值）：
- 设物理视口矩形为 `[zMin, zMax] × [rMin, rMax]`。
- 画布显示区域（扣除内边距 `padding = 36px`）宽高为 `viewW × viewH`。
- **等比例缩放因子 `scale`**（保证斜壁角度与刀宽比例不失真）：
  $$\text{scale} = \min\left(\frac{\text{viewW}}{z_{\max} - z_{\min}}, \frac{\text{viewH}}{r_{\max} - r_{\min}}\right) \times \text{userZoom}$$
- **屏幕坐标转换函数 `worldToScreen(z, x)`**（将直径 `x` 转为半径 `r = x / 2`）：
  $$\text{screenX} = \text{centerX} + (z - z_{\text{center}}) \cdot \text{scale} + \text{panX}$$
  $$\text{screenY} = \text{centerY} - \left(\frac{x}{2} - r_{\text{center}}\right) \cdot \text{scale} + \text{panY}$$
  其中 `(z_center, r_center)` 为视口物理中心，屏幕 Y 轴向下，故半径正方向向上取负号。

### 2.2 双视口模式（解决退刀跨度过大问题）
由于结束退刀指令将移动至 `X = D + 100`、`Z = 100`，若始终按全部轨迹包络框自动缩放，主槽体会被压缩到角落极小区域。因此画布提供两种视角一键切换：
1. **槽区特写模式（默认，`focus-groove`）**：
   - `zMin = -L2 - 8`，`zMax = max(Z_start + 5, 10)`
   - `rMin = -(D / 2) - 4`（展示下对称半剖面），`rMax = (D / 2) + 8`
   - 当退刀线段超出此视口时，画布自动裁剪并沿边缘绘制方向箭头指示退出方向。
2. **全程退刀视图（`fit-all`）**：
   - 包裹包含 `Z100.000` 与 `X(D + 100.000)` 在内的全范围坐标，用于核对最终两段式分离退刀路径是否远离端面凸台。

### 2.3 高 DPI（Retina / 4K 缩放）适配
每次容器尺寸变化（通过 `ResizeObserver` 监听）时：
```ts
const dpr = window.devicePixelRatio || 1
canvas.width = Math.floor(rect.width * dpr)
canvas.height = Math.floor(rect.height * dpr)
ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
```

---

## 3. 6 层绘制管线（从底到顶 Z-Order）

每一帧重绘按以下固定顺序执行，确保关键线条不被遮挡：

1. **Layer 0：背景与毫米坐标网格**
   - 填充底色 `#0B1120`。
   - 根据当前 `scale` 自适应网格间距（`1mm` / `5mm` / `10mm`），绘制主次参考网格；在 `Z = 0`（端面 `F`）绘制垂直基准线，在 `X = 0`（主轴中心 `O`）绘制点划线（`setLineDash([12, 4, 2, 4])`）。

2. **Layer 1：零件回转体剖面轮廓**
   - **下半对称轮廓（`-R` 侧）**：绘制成品槽下侧镜像线（低透明度 `#475569` + 内部微弱剖面斜线填充），建立圆柱回转体空间感。
   - **上半毛坯原始外圆（`+R` 侧）**：用暗灰虚线绘制原毛坯轮廓线（`X = D`, `Z ∈ [-L2 - 8, 0]`）。
   - **上半成品目标轮廓（`+R` 侧）**：以高亮实线 `#E2E8F0`（线宽 `2px`）绘制右端面线、外圆、拐点 `a-c-d-b` 连线与左侧外圆；在关键点位标注小圆点与符号 `O`、`F`、`a`、`b`、`c`、`d`。

3. **Layer 2：粗加工留余量边界线**
   - 使用虚线 `#F59E0B`（`setLineDash([5, 4])`）连接 `(ZRightAllowanceTop, D) → (ZRightAllowanceBottom, XTarget) → (ZLeftAllowanceBottom, XTarget) → (ZLeftAllowanceTop, D)`，直观呈现预留给精刀的余量厚度。

4. **Layer 3：历史已执行刀路轨迹**
   - 遍历 `steps[0 .. activeStepIndex - 1]`：
     - `G00`：虚线（`setLineDash([4, 4])`）、线宽 `1.2px`、颜色 `#64748B`。
     - `G01`：实线、线宽 `2.0px`、颜色 `#22D3EE`。
   - **已切除区域视觉提示（可选增强）**：将已完成加工的 `G01` 切槽段以刀宽 `W` 的半透明遮罩或等宽条带在槽内淡色覆盖（`rgba(34, 211, 238, 0.08)`），可直观看出每刀横向步距 `S < W` 时相邻刀痕的重叠效果，无残筋留存。

5. **Layer 4：当前正在执行的轨迹段**
   - 绘制 `steps[activeStepIndex]` 从 `(FromZ, FromX)` 到当前插值点 `(curZ, curX)` 的高亮线段（颜色 `#FB7185`，线宽 `2.5px`），端点画发光圆点。

6. **Layer 5：切槽刀实体 `W` 与左刃口锚点**
   - 当前刀具程序坐标为 `(curZ, curX)`，上半剖面对应 Y 坐标为 `curR = curX / 2`。
   - 刀体矩形范围：物理 Z 区间 `[curZ, curZ + W]`，物理半径区间 `[curR, curR + toolBodyHeight]`（`toolBodyHeight` 设为固定视觉高度，例如 `14mm` 或随槽深比例显示，确保刃口清晰）。
   - 填充半透明钢青色 `rgba(56, 189, 248, 0.28)`，外框描边 `#38BDF8`。
   - **左侧刃口高亮**：在 `Z = curZ` 的左侧刃边绘制 `2.5px` 亮绿色实线（`#34D399`），在刃尖 `(curZ, curX)` 绘制红色/绿色十字准星，明确传达“左刃口对零”基准。

---

## 4. 动画插值与播放状态机（`usePlayback.ts`）

### 4.1 播放状态模型
```ts
interface PlaybackState {
  isPlaying: boolean
  activeStepIndex: number      // 0 .. steps.length - 1
  segmentProgress: number      // 0.0 .. 1.0 当前步插值进度
  speedMultiplier: number      // 倍速档位：0.5 | 1 | 2 | 5 | 10
  viewportMode: 'groove' | 'all'
}
```

### 4.2 基于物理长度与指令类型的时间插值
为保证观感真实，`requestAnimationFrame` 每帧根据 `deltaTime` 计算推进距离，而非固定帧数跳步：
- `G00` 空移基准速度：例如 `120 mm/s`（视觉上快移迅速）；但最小单步视觉时长不低于 `40ms`，防止极短移动一闪而过看不清。
- `G01` 切削基准速度：例如 `25 mm/s`（视觉上稳步下切），乘以 `speedMultiplier`。
- 实际几何长度：$\Delta L = \sqrt{(\text{ToZ} - \text{FromZ})^2 + \left(\frac{\text{ToX} - \text{FromX}}{2}\right)^2}$（注意 `X` 需除以 `2` 转为半径长度，与 `Z` 等量纲）。

### 4.3 交互操作清单
1. **播放 / 暂停**：切换动画推进。若当前已在最后一步终点且点击播放，自动归零从第 0 步重新开始。
2. **重播**：重置 `activeStepIndex = 0, segmentProgress = 0` 并开始播放。
3. **上一步 / 下一步**：暂停播放并直接切换 `activeStepIndex ± 1`，`segmentProgress = 1`（停在该步终点便于核对坐标）。
4. **时间轴滑块**：绑定总步数 `0 .. steps.length - 1`，支持拖动实时预览任意加工时刻与刀位。
5. **画布平移与缩放**：支持鼠标滚轮以光标为中心缩放，左键按住拖拽平移，工具栏点击“复位视角”或双击画布恢复默认自适应视口。
6. **HUD 实时数据叠层**：画布左上角半透明浮层实时显示：
   - `层号: Layer k / N`
   - `指令: G01 X49.500 F0.1`
   - `左刃口 Z: -39.000 mm` · `刀体区间: [-39.000, -35.000]`
   - `当前直径 X: 49.500 mm`
