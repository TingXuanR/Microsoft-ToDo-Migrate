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
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleDisplayName</key>
  <string>Microsoft To Do Exporter</string>
  <key>CFBundleExecutable</key>
  <string>todo-migrate</string>
  <key>CFBundleIconFile</key>
  <string>AppIcon</string>
  <key>CFBundleIdentifier</key>
  <string>local.todo-migrate.exporter</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>ToDo Exporter</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>1.0.1</string>
  <key>CFBundleVersion</key>
  <string>1.0.1</string>
  <key>LSMinimumSystemVersion</key>
  <string>12.0</string>
  <key>LSUIElement</key>
  <true/>
  <key>NSHighResolutionCapable</key>
  <true/>
</dict>
</plist>
"""

bin_path = os.path.join("dist", "todo-migrate-macos-arm64")
icns_path = os.path.join("assets", "AppIcon.icns")
zip_path = os.path.join("dist", "ToDo-Exporter-macOS-arm64.zip")

def add_dir(zf, rel_dir):
    zi = zipfile.ZipInfo(rel_dir)
    zi.create_system = 3
    zi.external_attr = (0o040755) << 16
    zf.writestr(zi, b"")

def add_file(zf, rel_path, data, mode):
    zi = zipfile.ZipInfo(rel_path)
    zi.create_system = 3
    zi.compress_type = zipfile.ZIP_DEFLATED
    zi.external_attr = mode << 16
    zf.writestr(zi, data)

with zipfile.ZipFile(zip_path, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=9) as zf:
    add_dir(zf, "ToDo-Exporter.app/")
    add_dir(zf, "ToDo-Exporter.app/Contents/")
    add_dir(zf, "ToDo-Exporter.app/Contents/MacOS/")
    add_dir(zf, "ToDo-Exporter.app/Contents/Resources/")

    add_file(zf, "ToDo-Exporter.app/Contents/Info.plist", plist.encode("utf-8"), 0o100644)
    add_file(zf, "ToDo-Exporter.app/Contents/PkgInfo", b"APPL????", 0o100644)
    with open(icns_path, "rb") as f:
        add_file(zf, "ToDo-Exporter.app/Contents/Resources/AppIcon.icns", f.read(), 0o100644)
    with open(bin_path, "rb") as f:
        add_file(zf, "ToDo-Exporter.app/Contents/MacOS/todo-migrate", f.read(), 0o100755)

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
