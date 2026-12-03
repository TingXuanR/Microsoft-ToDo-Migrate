# Microsoft To Do 导出工具

本地导出 Microsoft To Do 的清单、任务、备注与子步骤，支持导出 JSON、Excel 可直接打开的 CSV 以及打包 ZIP。纯 Go 标准库编写，内置中英双语界面。

## 下载使用

前往 [Releases](https://github.com/TingXuanR/Microsoft-ToDo-Migrate/releases) 下载对应版本：

- **Windows (x64)**：下载 `todo-migrate-windows-amd64.exe`，双击自动打开浏览器，关闭页面后自动退出。
- **macOS (M 芯片)**：解压 `ToDo-Exporter-macOS-arm64.zip` 得到 `ToDo-Exporter.app`，未签名应用首次运行前先执行：
  ```bash
  xattr -cr ToDo-Exporter.app
  open ToDo-Exporter.app
  ```

打开页面后，按界面图示前往微软 Graph Explorer 授权 `Tasks.Read` 并复制 Access token 粘贴即可拉取和导出。

## 启动参数（可选）

```text
-port 8765        指定监听端口（默认 8765）
-no-open          启动时不自动打开浏览器
-auto-exit=false  关闭页面后保持后台运行
```

## 自行编译

需要 Go 1.24+：

```bash
go build -trimpath -ldflags="-s -w" .
```

Windows 下同时打包 Windows 与 macOS (arm64) 版本：

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

## 说明

受微软 Graph API 限制，不包含「我的一天」标记与清单分组，附件仅导出元信息（不下载原文件）。
