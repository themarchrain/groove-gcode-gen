# 02 — 几何模型、CAM 走刀算法与数值精度规格书

## 1. 零件坐标系与对刀口径

### 1.1 机床编程坐标系
- **Z 轴（轴向）**：右正左负。编程原点 `Z = 0` 位于右端面 `F`（旋转中心 `O` 所在端面）。槽轮廓全部位于 `F` 左侧，因此槽内所有轮廓点与切削坐标均为**负值**：
  - 右侧槽口拐点 `a`：`Z_a = -L1`
  - 左侧槽口拐点 `b`：`Z_b = -L2`
  - 右侧槽底拐点 `c`：`Z_c = -N1`
  - 左侧槽底拐点 `d`：`Z_d = -N2`
- **X 轴（径向）**：严格采用数控车床**直径编程**。大径为 `D`，槽底目标小径为 `d`，每层切深 `n` 与总余量 `A` 均为直径量。

### 1.2 切槽刀 `W` 的 Z 向对刀模型
- 采用平头直柄切槽刀，刃宽为 `W`。
- **左刃口对零**：当程序指令坐标为 `Z = z` 时，刀具左侧刃口位于 `z`，右侧刃口位于 `z + W`。
- 刀体实际占据轴向区间：`[z, z + W]`。

---

## 2. 数值精度策略（防浮点误差）

为避免二进制浮点数（IEEE-754 `float64`）导致的比较偏差（例如剩余深度 `0.100000000000001` 引发多切空刀，或 `0.99999999999999` 引发漏切最后一刀），计算内核强制遵循以下规则：

1. **全程十进制运算**：所有输入参数通过 `decimal.NewFromString` 解析为 `decimal.Decimal`；除法运算保持 `shopspring/decimal` 默认 16 位有效小数精度。
2. **微米级比较容差 `EPS`**：定义 `EPS = decimal.NewFromFloat(0.000001)`（`1e-6` mm，千分之一微米）。
   - 判定 `a <= b` 时，若上下文允许相等容差（如判定是否已到达边界），使用 `a.Sub(b).Cmp(EPS) <= 0` 或显式处理 `|a - b| <= EPS` 为相等。
   - 步距剩余量判定：只有当剩余待切距离 `rem > EPS` 时才补切余数刀；若 `rem <= EPS`，视为已精确抵达目标边界，禁止产生重复同坐标刀位。
3. **统一输出舍入**：单步目标坐标 `ToZ`、`ToX` 在生成 `ToolStep` 与 `GCodeLine` 时统一执行 `Round(3)`（四舍五入至 `0.001 mm`）。在输出层若因舍入导致连续两刀的 `Round(3)` 后 `Z` 坐标完全一致（仅当剩余量 `< 0.0005 mm` 时发生），需在规划阶段按 `EPS_OUTPUT = 0.0005` 去重或合并至边界。
   - **规范约定**：设定步距余数有效阈值 `MIN_STEP_EPS = 0.001` mm（即剩余量小于机床最小解析单位 `0.001 mm` 时并入上一刀边界，不单独生成与上一刀坐标相同的 G 代码行）；深度方向同理，若最后剩余深度 `< 0.001 mm`，直接将上一层吸附至 `X_target`。

---

## 3. 留余量与斜壁边界计算

设单边余量 `a_side = A / 2`，底部粗加工停止直径 `X_target = d + A`。

### 3.1 任意层直径 `X_i` 处的理论斜壁位置
对于当前层切削直径 `X_i`（满足 `X_target <= X_i < D`）：
- 垂直进度比例（`0 < t <= 1`）：
  $$t = \frac{D - X_i}{D - d}$$
- 右侧斜壁理论位置：
  $$Z_{\text{right\_nom}}(X_i) = -\left( L_1 + t \cdot (N_1 - L_1) \right)$$
- 左侧斜壁理论位置：
  $$Z_{\text{left\_nom}}(X_i) = -\left( L_2 - t \cdot (L_2 - N_2) \right)$$

### 3.2 扣除余量后的安全边界（支持两种偏置口径）
根据参数 `allowanceMode` 分别计算右侧向槽内缩进量 `offset_right` 与左侧向槽内缩进量 `offset_left`：

1. **Z 向水平偏置模式（`horizontal`，默认）**：
   $$\text{offset\_right} = a_{\text{side}}, \quad \text{offset\_left} = a_{\text{side}}$$
2. **斜壁法向偏置模式（`normal`，大斜角选配）**：
   令径向单边总高差 $\Delta R = \frac{D - d}{2} > 0$。
   - 右斜壁轴向跨度 $\Delta Z_R = N_1 - L_1 \ge 0$，斜壁与 X 轴（径向垂直线）夹角 $\alpha_R$ 满足 $\tan(\alpha_R) = \frac{\Delta Z_R}{\Delta R}$，故：
     $$\frac{1}{\cos(\alpha_R)} = \sqrt{1 + \left(\frac{\Delta Z_R}{\Delta R}\right)^2}, \quad \text{offset\_right} = a_{\text{side}} \cdot \frac{1}{\cos(\alpha_R)}$$
   - 左斜壁轴向跨度 $\Delta Z_L = L_2 - N_2 \ge 0$，同理：
     $$\frac{1}{\cos(\alpha_L)} = \sqrt{1 + \left(\frac{\Delta Z_L}{\Delta R}\right)^2}, \quad \text{offset\_left} = a_{\text{side}} \cdot \frac{1}{\cos(\alpha_L)}$$
   - 当斜壁为直壁（$\Delta Z = 0$）时，$\frac{1}{\cos(0)} = 1$，与水平偏置一致。

最终得到当前层金属安全加工区间 `[Z_left_bound, Z_right_bound]`：
- `Z_right_bound = Z_right_nom(X_i) - offset_right`
- `Z_left_bound  = Z_left_nom(X_i) + offset_left`

### 3.3 刀具左刃口可用区间与可加工判定
将刀宽 `W` 折算至左刃口编程坐标：
- 最左允许指令：`Z_prog_min = Z_left_bound`
- 最右允许指令：`Z_prog_max = Z_right_bound - W`
- 可用槽宽：`available_W = Z_right_bound - Z_left_bound`

**终止条件**：若当前层出现 `Z_prog_min > Z_prog_max`（即 `available_W < W`），说明当前深度下扣除余量后已放不下切槽刀 `W`：
- 立即停止生成该层及所有更深层；
- 置位 `CalculateResult.Truncated = true`，并输出 `Warning` 级提示（告知用户在哪一层的目标直径因宽度不足 `W` 而终止）。

---

## 4. 纵向分层规则（从上往下）

1. 初始外径 `X_cur = D`，目标终止直径 `X_target = d + A`。
2. 循环生成各层目标直径 `X_i`：
   - 计算试探深度 `X_next = X_cur - n`。
   - 若 `X_next <= X_target + MIN_STEP_EPS`（包含正好相等与剩余深度不足 `n` 甚至不足 `0.001` 吸附情况）：
     - 本层目标直径直接设为 `X_target`；
     - 将该层加入层列表并结束分层循环。
   - 否则：
     - 本层目标直径设为 `X_next`；
     - 令 `X_cur = X_next`，继续下一层。
3. 以上流程保证：
   - 即使最后剩余 `0.1 mm`（远小于 `n`），也会独立生成落至 `X_target` 的最后一层（余数必切）；
   - 不会因浮点误差产生重复的 `X_target` 层。

---

## 5. 单层内“中 → 左 → 右”动态走刀算法

对第 `i` 层（可用区间 `[Z_prog_min, Z_prog_max]`，目标直径 `X_i`）：

### 5.1 起刀中点
$$Z_{\text{mid}} = \frac{Z_{\text{prog\_min}} + Z_{\text{prog\_max}}}{2}$$

### 5.2 抬刀安全高度 `X_retract(i)` 计算（防撞规则）
- 令上一层已加工完成的直径为 `X_prev`（对于第 1 层，`X_prev = D`）。
- 常规单刀抬高量：`X_base_retract = X_i + 2.0`。
- 若 `n < 2.0`（或 `X_base_retract > X_prev`），常规抬刀高度严格高于上一层底面，横移安全，取 `X_retract = X_base_retract`。
- 若 `n >= 2.0`（即 `X_base_retract <= X_prev`）：
  - 若开启 `SafeRetract = true`（默认开启）：自动提升抬刀高度为 `X_retract = X_prev + 2.0`（等同于 `max(X_i + 2.0, X_prev + 2.0)`），确保 `G00` 横移时高于已加工台阶；同时仍发出 `Warning` 提示用户参数 `n >= 2.0`。
  - 若用户手动关闭 `SafeRetract = false`：按 `X_i + 2.0` 输出，并发出高风险 `Warning`。

### 5.3 单层步序生成伪代码

```text
// 进入第 i 层前，刀具当前位于上一层的安全高度 X_safe_entry（第 1 层为 D + 2.0）
// 1. 第一刀（中点下切）
emit G00 to (Z = Z_mid, X = X_safe_entry)      // phase: "approach" (仅 Z 移动，处于安全高度)
emit G01 to (Z = Z_mid, X = X_i, F = F)        // phase: "plunge_mid"
emit G00 to (Z = Z_mid, X = X_retract)         // phase: "retract"

// 2. 向左扩切（从 Z_mid 向 Z_prog_min）
z_cur = Z_mid
while z_cur - Z_prog_min > MIN_STEP_EPS:
    z_next = z_cur - S
    if z_next - Z_prog_min <= MIN_STEP_EPS:
        z_next = Z_prog_min                    // 余数必切，精确落在最左边界
    emit G00 to (Z = z_next, X = X_retract)    // phase: "step_left"
    emit G01 to (Z = z_next, X = X_i, F = F)   // phase: "step_left"
    emit G00 to (Z = z_next, X = X_retract)    // phase: "retract"
    z_cur = z_next

// 3. 向右扩切（直接跨过 Z_mid，从 Z_mid + S 向 Z_prog_max）
if Z_prog_max - Z_mid > MIN_STEP_EPS:
    z_cur = Z_mid
    while Z_prog_max - z_cur > MIN_STEP_EPS:
        z_next = z_cur + S
        if Z_prog_max - z_next <= MIN_STEP_EPS:
            z_next = Z_prog_max                // 余数必切，精确落在最右边界
        emit G00 to (Z = z_next, X = X_retract)// phase: "step_right"
        emit G01 to (Z = z_next, X = X_i, F = F)// phase: "step_right"
        emit G00 to (Z = z_next, X = X_retract)// phase: "retract"
        z_cur = z_next
```

> **边界特例验证**：
> - 当可用宽度刚好等于刀宽（`Z_prog_max - Z_prog_min <= MIN_STEP_EPS`）时，`Z_mid = Z_prog_min = Z_prog_max`，只切中点 1 刀，左右循环均不进入，无冗余空切。
> - 右半区首刀直接移动至 `min(Z_mid + S, Z_prog_max)`，不重复切 `Z_mid`。

---

## 6. 程序起止定位与安全退刀序列

### 6.1 起始安全定位
在执行第 1 层之前，先定位到毛坯外与端面右侧安全点（`X_entry = D + 2.0`，`Z = Z_start`）：
```text
G00 X(D + 2.000) Z(Z_start)    // phase: "approach"
```
说明：从上一步进入第 1 层第一刀时，仅水平 `G00 Z(Z_mid)` 移至槽上方，此时 X 保持 `D + 2.000` 位于毛坯外圆上方 2mm 处，不刮擦端面与外圆。

### 6.2 结束两段式分离退刀（强制防撞）
所有可用层加工完毕并完成最后一刀抬刀后，严禁 `X` 与 `Z` 同步斜向退刀，必须拆分为两行独立指令：
```text
G00 X(D + 100.000)             // 第一步：先单独抬高 X 至槽外安全高度，phase: "exit"
G00 Z100.000                   // 第二步：再单独向右侧退回 Z+100.0，phase: "exit"
```

---

## 7. 标准测试算例基线（供单元测试对照）

### 7.1 输入参数
- `D = 50.5`, `d = 27`, `L1 = 3.2`, `N1 = 6`, `N2 = 68`, `L2 = 70.8`
- `W = 4.0`, `n = 1.0`, `S = 3.0`, `A = 0.4`, `F = 0.1`, `Z_start = 3.0`
- `AllowanceMode = horizontal`, `SafeRetract = true`

### 7.2 手算核对结果
- 单边余量 `a_side = 0.2`，最终切削直径 `X_target = 27.4`。
- 总深度 `50.5 - 27.4 = 23.1`，共 **24 层**（前 23 层步进 `1.0`，第 24 层余数 `0.1` 落至 `27.4`）。
- **第 1 层（`X_1 = 49.500`, `X_retract = 51.500`）**：
  - `t = 1.0 / 23.5 ≈ 0.04255319`
  - `Z_right_bound ≈ -3.519149` → `Z_prog_max ≈ -7.519149`（输出 `-7.519`）
  - `Z_left_bound ≈ -70.480851` → `Z_prog_min ≈ -70.480851`（输出 `-70.481`）
  - `Z_mid = -39.000`
  - 向左步距 `3.0`：`Z-39.000` → `-42.000` → ... → `-69.000` → 补余数 `-70.481`（共 11 次左扩刀）
  - 向右步距 `3.0`：`Z-36.000` → `-33.000` → ... → `-9.000` → 补余数 `-7.519`（共 11 次右扩刀）
  - 第 1 层总计 `1 + 11 + 11 = 23` 刀。
- **第 24 层（`X_24 = 27.400`, `X_retract = 29.400`）**：
  - `t = 23.1 / 23.5 ≈ 0.98297872`
  - `Z_right_bound ≈ -6.152340` → `Z_prog_max ≈ -10.152340`（输出 `-10.152`）
  - `Z_left_bound ≈ -67.847660` → `Z_prog_min ≈ -67.847660`（输出 `-67.848`）
  - 可用槽宽 `61.695 mm > 4.0 mm`，不会截断，24 层全部正常生成。
- **结尾两行**：
  - `G00 X150.500`
  - `G00 Z100.000`
