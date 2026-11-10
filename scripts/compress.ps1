param([string]$target = "toolbox.exe")

if (!(Test-Path $target)) {
    if (Test-Path "build\bin\toolbox.exe") {
        $target = "build\bin\toolbox.exe"
    } elseif (Test-Path "toolbox.exe") {
        $target = "toolbox.exe"
    }
}

if (!(Get-Command upx -ErrorAction SilentlyContinue)) {
    Write-Host "[UPX] upx not found in PATH, skipping."
    exit 0
}

if (Test-Path $target) {
    $testResult = upx -t $target 2>&1
    if ($LASTEXITCODE -ne 0) {
        Write-Host "[UPX] Compressing $target with UPX..."
        upx -9 $target
    } else {
        Write-Host "[UPX] $target is already compressed by UPX."
    }
} else {
    Write-Host "[UPX] Target binary not found: $target"
}