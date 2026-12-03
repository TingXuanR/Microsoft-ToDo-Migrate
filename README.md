# Microsoft To Do 导出工具 (`todo-migrate`)

基于 **Go 纯标准库（零第三方依赖）** 构建的本地导出工具（中/英双语，默认中文），通过 Microsoft Graph API v1.0 只读导出 Microsoft To Do 清单、任务、备注、子步骤（Checklist）、重复规则、关联来源与附件元信息。

---

## 核心特性

- **无黑框静默启动 + 关网页自动退出**：
  - Windows 双击 `todo-migrate.exe` 直接以无控制台（GUI）模式运行并自动打开浏览器，不弹出 CMD 黑框。
  - 关闭所有已打开的工具浏览器页面约 **4 秒** 后，后台程序自动退出（刷新页面、下载导出文件或开多个标签页不会误退出）。
  - 若已有实例运行在默认端口 `8765`，再次双击会直接唤醒已有页面；若 `8765` 被其他软件占用，则自动分配空闲端口。
- **跨平台支持（Windows + Mac M 芯片）**：提供体积裁剪后的 Windows `amd64` 与 macOS Apple Silicon (`arm64`) `.app` 应用包。
- **零配置直连**：仅需从微软官方 Graph Explorer 复制 Access token 即可使用（工具内嵌标注图解）。
- **默认系统本地时区**：自动将微软接口返回的 UTC 时间转为当前系统本地时区，CSV 去除 `(UTC)` / `Z` 后缀及 `0001-01-01` 占位符，Excel 可直接排序。
- **重复默认清单自动去重**：自动识别并隐藏微软 Graph 接口因历史 Exchange 同步返回的重复默认清单副本。
- **多格式导出**：全量 JSON、UTF-8 BOM Excel 兼容 CSV、以及打包 ZIP（含 `todo-full.json`、`todo-all-tasks.csv` 与按清单拆分的 `lists/*.csv`）。

---

## 直接运行

### Windows
双击运行 `todo-migrate.exe` 即可（无 CMD 窗口，自动打开默认浏览器；关闭页面约 4 秒后自动退出）。

### macOS（Apple Silicon M1–M4 等 M 芯片）
1. 解压 `dist\ToDo-Exporter-macOS-arm64.zip` 得到 `ToDo-Exporter.app`。
2. 因为这是本地编译的未签名应用，首次运行前在终端执行一次移除隔离标记即可直接双击启动（不会弹出终端窗口）：
   ```bash
   xattr -cr ToDo-Exporter.app
   open ToDo-Exporter.app
   ```
3. 如偏好在终端直接运行命令行二进制文件，也可使用 `dist\todo-migrate-macos-arm64`（同样需要 `chmod +x` / `xattr -cr`）。

### 可选命令行参数
- `-port 8765`：指定本地 HTTP 服务端口（默认 `8765`）
- `-no-open`：启动时不自动打开浏览器
- `-auto-exit=false`：禁用关闭网页自动退出（适合需要长期后台挂起服务的场景）

---

## 使用步骤

1. 打开界面后，点击右上角 **打开 Graph Explorer ↗**（自动预填 `/v1.0/me/todo/lists`）并登录微软账号。
2. 对照界面内嵌图解操作三步：
   - **1**：切换到 **Modify Permissions**
   - **2**：在 `Tasks.Read` 右侧点击 **Consent** 授权
   - **3**：切换到 **Access token** 标签页复制完整令牌
3. 粘贴令牌点击 **连接账号**，勾选清单拉取后即可按需筛选、分页查看并导出 `JSON` / `CSV` / `ZIP`。

---

## 本地交叉编译（Windows + macOS M 芯片）

需要 Go 1.24+（已验证 Go 1.27.4，零外部依赖）：

```powershell
# 一键生成裁剪版 Windows exe、macOS arm64 二进制与 macOS .app 压缩包
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

产物位于：
- `todo-migrate.exe`（与 `dist\todo-migrate-windows-amd64.exe`）
- `dist\todo-migrate-macos-arm64`
- `dist\ToDo-Exporter-macOS-arm64.zip`

---

## 官方 API 已知限制

- Microsoft Graph To Do API 暂不暴露 **“我的一天（My Day）”** 视图标记与清单 **“分组/文件夹”** 层级。
- 导出包含附件的 **元信息**（文件名、大小、类型），不下载附件二进制文件。
