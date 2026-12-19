# GrooveCode

外圆倒梯形细腰槽粗加工 G 代码生成工具。GrooveCode 是面向 FANUC 数控车床的 Windows 桌面应用，输入零件几何、切槽刀与切削参数后，自动规划分层扩切刀路，生成纯 `G00` / `G01` 粗加工程序，并支持二维刀路仿真、代码联动、复制导出与在线更新。

## 核心特性

- **参数化粗加工规划**：支持直底、左右斜壁可不对称的外圆倒梯形“细腰槽”，自上而下逐层下切，层内按“中点下切 → 向左扩切 → 向右扩切”顺序走刀，最后一层与层内边界余数自动补切。
- **十进制计算与安全格式**：全程十进制运算并按 `0.001 mm` 输出，`X` / `Z` 固定 3 位小数并强制带小数点，`F` 始终带小数点，避免 FANUC 将整数坐标按最小设定单位解析。
- **校验与工艺保护**：内置几何、可达性和数值校验，错误级问题阻止生成并清空旧结果；提供 Z 向水平偏置与斜壁法向偏置两种余量口径，以及 `n ≥ 2.0 mm` 时的安全抬刀保护。
- **刀路仿真与代码联动**：Canvas 2D 剖面动画展示 `G00` 空移、`G01` 切削、余量边界与左刃口基准，支持播放、单步、拖动时间轴、倍速、缩放平移、槽区特写与全程视图切换；点击 G 代码行可跳转到对应刀步。
- **导出与记忆**：支持一键复制和原生对话框导出 `.nc` / `.txt` 文件（CRLF、无 BOM）；自动记住上次成功计算参数和上次导出目录。
- **桌面体验与更新**：单实例运行并唤醒已有窗口，首次启动显示欢迎说明，顶栏提供关于与手动检查更新入口；更新流程强制校验 `SHA256SUMS.txt` 中的 SHA-256 后静默安装并自动重启。

## 使用边界

本软件仅用于生成外圆直底倒梯形槽的粗加工 `G00` / `G01` 走刀代码，不包含以下内容：

- 精加工光刀路径、圆角、倒角；
- `G02` / `G03` 圆弧指令与 `G41` / `G42` 刀尖半径补偿；
- 程序号 `Oxxxx`、行号 `Nxx`、换刀 `T`、主轴启停与转速 `M03` / `S`、冷却液 `M08`、程序结束 `M30` 等头尾辅助代码；
- 矩形槽、圆弧槽或其它异形槽。

使用前请确认对刀口径为“右端面 `Z=0`、X 直径编程、平头切槽刀左刃口对零”，并自行补全程序头尾及辅助指令。首次正式切削前必须经过仿真验证或在机床上抬高刀偏、空运行核对。

## 用户文档

完整的操作说明见 [用户使用手册](docs/user-guide.md)，包含：

- 软件定位、坐标系与对刀口径；
- 各输入参数的含义、单位与约束；
- 标准操作流程、仿真交互与导出说明；
- 常见校验错误与工艺警示处理；
- 参数记忆、单实例唤醒、关于与更新入口、SHA-256 更新校验及安全声明。

## 获取与使用

1. 在 [Gitee Releases](https://gitee.com/liyihan11/groove-gcode-gen/releases) 下载对应版本的 `GrooveCode-<版本号>-amd64-installer.exe` 和 `SHA256SUMS.txt`。
2. 使用 `SHA256SUMS.txt` 核对安装包完整性（Windows PowerShell 示例）：

   ```powershell
   Get-FileHash .\GrooveCode-<版本号>-amd64-installer.exe -Algorithm SHA256
   ```

   将输出的哈希值与 `SHA256SUMS.txt` 中同名文件的 64 位十六进制值比对，确认一致后再运行安装程序。

3. 运行安装程序。安装包面向 64 位 Windows 10/11，采用当前用户安装模式，无需管理员权限，默认安装到 `%LOCALAPPDATA%\Programs\GrooveCode`，安装界面可选择自定义安装目录。
4. 首次启动会显示欢迎说明；关闭后可在顶栏右侧「关于与更新」中查看版本、更新渠道、手动检查更新或重新查看使用说明。
5. 默认更新渠道为 Gitee。发现新版本并下载后，软件会先在 `SHA256SUMS.txt` 中查找并校验目标安装包的 SHA-256，校验通过才执行静默安装并自动重启。

运行环境需要 Microsoft Edge WebView2 Runtime（Windows 11 通常已自带）。用户数据保存在 `%APPDATA%\GrooveCode`，更新缓存与日志位于 `%LOCALAPPDATA%\GrooveCode\updates`，卸载时默认保留用户配置。

## 本地开发与测试

环境要求：

- Go 1.23 或更高版本；
- Node.js 20 或更高版本；
- Wails v2 CLI 2.12.0：`go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0`；
- 构建 NSIS 安装包时需要安装 NSIS，并将其加入 `PATH`。

首次准备与开发预览：

```bash
cd frontend && npm install
cd ..
wails dev
```

测试与前端构建：

```bash
go test ./...
cd frontend && npm test
cd frontend && npm run build
```

可选的静态检查：

```bash
go vet ./...
```

## 发布构建与安全声明

本地发布构建（启用 `-trimpath` 与符号裁剪，构建 AMD64 单文件程序及 NSIS 安装包）：

```bash
wails build -clean -trimpath -ldflags "-s -w" -nsis
```

产物位于 `build/bin/GrooveCode.exe` 与 `build/bin/GrooveCode-amd64-installer.exe`。发布版本可通过 `-X main.appVersion=<版本号>` 注入版本号。

推送形如 `vX.Y.Z` 的标签时，仓库中的 GitHub Actions（`.github/workflows/release.yml`）与 Gitee Go 流水线（`.workflow/release-pipeline.yml`）会构建 AMD64 架构 NSIS 安装包，生成包含安装包 SHA-256 的 `SHA256SUMS.txt` 并发布到对应 Release。客户端更新流程会校验 `SHA256SUMS.txt`，缺少校验文件、格式无效或哈希不匹配时会中止更新且不启动安装程序。

> **安全操作声明**：数控车床加工涉及人身与设备安全。自动生成的 G 代码仅包含粗加工 `G00` / `G01` 走刀指令。首次正式切削前，必须先在数控仿真软件中验证，或在机床上抬高刀偏、空运行核对轨迹无误后再装夹试切；操作人员应结合机床、刀具、毛坯和工艺复核全部参数与代码，并自行补全程序头尾、换刀、主轴、冷却及程序结束等辅助指令。

## 许可证

本项目基于 [Apache License 2.0](LICENSE) 发布，Copyright 2026 themarchrain。
