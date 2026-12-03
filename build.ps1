$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Push-Location $root

$origGOOS = $env:GOOS
$origGOARCH = $env:GOARCH
$origCGO = $env:CGO_ENABLED

try {
    New-Item -ItemType Directory -Force -Path "dist" | Out-Null

    Write-Host "Building Windows amd64 (windowless GUI, stripped)..."
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    $env:CGO_ENABLED = "0"
    go build -trimpath -ldflags="-s -w -H=windowsgui" -o "todo-migrate.exe" .
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    Copy-Item -Force "todo-migrate.exe" "dist\todo-migrate-windows-amd64.exe"

    Write-Host "Building macOS Apple Silicon (darwin/arm64, stripped)..."
    $env:GOOS = "darwin"
    $env:GOARCH = "arm64"
    $env:CGO_ENABLED = "0"
    go build -trimpath -ldflags="-s -w" -o "dist\todo-migrate-macos-arm64" .
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    Write-Host "Packaging macOS .app bundle ZIP..."
    $pyScript = @'
import os, zipfile

plist = """<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key>
  <string>ToDo Exporter</string>
  <key>CFBundleDisplayName</key>
  <string>Microsoft To Do Exporter</string>
  <key>CFBundleIdentifier</key>
  <string>local.todo-migrate.exporter</string>
  <key>CFBundleVersion</key>
  <string>1.0.0</string>
  <key>CFBundleShortVersionString</key>
  <string>1.0.0</string>
  <key>CFBundleExecutable</key>
  <string>todo-migrate</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>LSMinimumSystemVersion</key>
  <string>12.0</string>
  <key>LSUIElement</key>
  <true/>
</dict>
</plist>
"""

bin_path = os.path.join("dist", "todo-migrate-macos-arm64")
zip_path = os.path.join("dist", "ToDo-Exporter-macOS-arm64.zip")

with zipfile.ZipFile(zip_path, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=9) as zf:
    zi_plist = zipfile.ZipInfo("ToDo-Exporter.app/Contents/Info.plist")
    zi_plist.create_system = 3
    zi_plist.compress_type = zipfile.ZIP_DEFLATED
    zi_plist.external_attr = (0o100644) << 16
    zf.writestr(zi_plist, plist.encode("utf-8"))

    zi_bin = zipfile.ZipInfo("ToDo-Exporter.app/Contents/MacOS/todo-migrate")
    zi_bin.create_system = 3
    zi_bin.compress_type = zipfile.ZIP_DEFLATED
    zi_bin.external_attr = (0o100755) << 16
    with open(bin_path, "rb") as f:
        zf.writestr(zi_bin, f.read())

print("Packaged:", zip_path)
'@
    $pyScript | python -
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    Write-Host ""
    Write-Host "Build artifacts:"
    Get-Item "todo-migrate.exe", "dist\todo-migrate-windows-amd64.exe", "dist\todo-migrate-macos-arm64", "dist\ToDo-Exporter-macOS-arm64.zip" |
        Select-Object Name, Length, @{Name="MB";Expression={[math]::Round($_.Length / 1MB, 2)}} |
        Format-Table -AutoSize
}
finally {
    $env:GOOS = $origGOOS
    $env:GOARCH = $origGOARCH
    $env:CGO_ENABLED = $origCGO
    Pop-Location
}
