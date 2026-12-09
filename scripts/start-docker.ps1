#Requires -Version 5.1

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$versionSource = Join-Path $root 'cmd\package-image\main.go'
$versionMatch = [regex]::Match([IO.File]::ReadAllText($versionSource), '(?m)^\s*version\s*=\s*"(v\d+\.\d+)"\s*$')
if (-not $versionMatch.Success) {
    throw "无法从 $versionSource 读取打包版本"
}

$previousVersion = $env:JIANGUAN_VERSION
Push-Location $root
try {
    $env:JIANGUAN_VERSION = $versionMatch.Groups[1].Value
    Write-Host "==> 构建并启动 jiangguan:$env:JIANGUAN_VERSION"
    & docker build --platform linux/amd64 --tag "jiangguan:$env:JIANGUAN_VERSION" .
    if ($LASTEXITCODE -ne 0) { throw "Docker 镜像构建失败，退出码 ${LASTEXITCODE}" }
    & docker compose -p jiangguan-duel up -d
    if ($LASTEXITCODE -ne 0) { throw "Docker Compose 启动失败，退出码 ${LASTEXITCODE}" }
} finally {
    Pop-Location
    $env:JIANGUAN_VERSION = $previousVersion
}
