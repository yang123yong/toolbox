param([string]$target)
if (-not $target -or -not (Test-Path $target)) {
    $target = "toolbox.exe"
}
if (!(Get-Command upx -ErrorAction SilentlyContinue)) {
    Write-Host "[UPX] upx not found in PATH, skipping."
    exit 0
}
$testResult = upx -t $target 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "[UPX] Compressing $target with UPX..."
    upx -9 $target
} else {
    Write-Host "[UPX] $target is already compressed by UPX."
}

