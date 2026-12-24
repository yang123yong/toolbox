# Performance and resource baseline sampler for Toolbox.
# Launches the built exe, measures time until the main window title appears,
# then samples memory / CPU / threads / handles of the main process and its
# WebView2 child processes at a fixed interval.
#
# Usage:
#   powershell -ExecutionPolicy Bypass -File scripts\perf-baseline.ps1
#   powershell -ExecutionPolicy Bypass -File scripts\perf-baseline.ps1 -Mode pet -DurationSec 30
#   powershell -ExecutionPolicy Bypass -File scripts\perf-baseline.ps1 -Mode tool -Tool code-editor -DurationSec 15
#   powershell -ExecutionPolicy Bypass -File scripts\perf-baseline.ps1 -DataDir D:\tmp\perf-data -CsvPath docs_dev\perf.csv
param(
  [string]$Exe = '',
  [ValidateSet('main', 'pet', 'tool')]
  [string]$Mode = 'main',
  [string]$Tool = '',
  [int]$DurationSec = 30,
  [int]$SampleIntervalSec = 5,
  [string]$DataDir = '',
  [string]$CsvPath = ''
)

$ErrorActionPreference = 'Stop'

$root = $PSScriptRoot
if ($root) { $root = Split-Path -Parent $root } else { $root = (Get-Location).Path }
if (-not $Exe) { $Exe = Join-Path $root 'build\bin\toolbox-fixed.exe' }
if (-not (Test-Path $Exe)) { throw "Executable not found: $Exe" }
$exeName = [System.IO.Path]::GetFileName($Exe)

$startArgs = @()
if ($Mode -eq 'pet') {
  $startArgs += '--pet'
} elseif ($Mode -eq 'tool') {
  if (-not $Tool) { throw '-Tool is required when -Mode tool' }
  $startArgs += "--tool=$Tool"
}

$oldDataDir = $env:TOOLBOX_DATA_DIR
if ($DataDir) {
  New-Item -ItemType Directory -Force -Path $DataDir | Out-Null
  $env:TOOLBOX_DATA_DIR = $DataDir
}

function Get-WebViewProcesses {
  param([string]$Name)
  $result = @()
  $wv = Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'" |
    Where-Object { $_.CommandLine -like "*$Name*" }
  foreach ($item in $wv) {
    $gp = Get-Process -Id $item.ProcessId -ErrorAction SilentlyContinue
    if ($gp) { $result += $gp }
  }
  return $result
}

function Get-CpuTotal {
  param($MainProc, $WebViewProcs)
  $sum = 0.0
  if ($MainProc) { $sum += [double]$MainProc.CPU }
  foreach ($w in $WebViewProcs) { $sum += [double]$w.CPU }
  return $sum
}

$samples = @()
$exitReason = ''
$startupMs = $null
$title = ''

$sw = [System.Diagnostics.Stopwatch]::StartNew()
if ($startArgs.Count -gt 0) {
  $proc = Start-Process -FilePath $Exe -ArgumentList $startArgs -PassThru
} else {
  $proc = Start-Process -FilePath $Exe -PassThru
}

while ($sw.Elapsed.TotalSeconds -lt 20) {
  Start-Sleep -Milliseconds 100
  $gp = Get-Process -Id $proc.Id -ErrorAction SilentlyContinue
  if (-not $gp) { break }
  if ($gp.MainWindowTitle) {
    $title = $gp.MainWindowTitle
    $startupMs = [math]::Round($sw.Elapsed.TotalMilliseconds)
    break
  }
}

if ($null -eq $startupMs) {
  $exitReason = 'window_title_not_found'
} else {
  $prevCpu = $null
  $prevTime = $null
  $deadline = $sw.Elapsed.TotalSeconds + $DurationSec
  while ($true) {
    $main = Get-Process -Id $proc.Id -ErrorAction SilentlyContinue
    if (-not $main) {
      $exitReason = 'process_exited_early'
      break
    }
    $wv = Get-WebViewProcesses -Name $exeName
    $now = $sw.Elapsed.TotalSeconds
    $cpuTotal = Get-CpuTotal -MainProc $main -WebViewProcs $wv
    $cpuPct = $null
    if ($null -ne $prevCpu -and ($now - $prevTime) -gt 0.2) {
      $cpuPct = [math]::Round((($cpuTotal - $prevCpu) / ($now - $prevTime)) * 100, 2)
    }
    $prevCpu = $cpuTotal
    $prevTime = $now

    $mainWs = [math]::Round($main.WorkingSet64 / 1MB, 1)
    $mainPriv = [math]::Round($main.PrivateMemorySize64 / 1MB, 1)
    $wvWs = 0.0
    $wvPriv = 0.0
    $wvCpu = 0.0
    foreach ($w in $wv) {
      $wvWs += $w.WorkingSet64
      $wvPriv += $w.PrivateMemorySize64
      $wvCpu += [double]$w.CPU
    }
    $wvWsMb = [math]::Round($wvWs / 1MB, 1)
    $wvPrivMb = [math]::Round($wvPriv / 1MB, 1)
    $row = [pscustomobject]@{
      ElapsedSec      = [math]::Round($now, 2)
      MainWS_MB       = $mainWs
      MainPrivate_MB  = $mainPriv
      MainCPU_s       = [math]::Round([double]$main.CPU, 2)
      Threads         = $main.Threads.Count
      Handles         = $main.HandleCount
      WebViewCount    = $wv.Count
      WebViewWS_MB    = $wvWsMb
      WebViewPriv_MB  = $wvPrivMb
      WebViewCPU_s    = [math]::Round($wvCpu, 2)
      TotalWS_MB      = [math]::Round($mainWs + $wvWsMb, 1)
      TotalPrivate_MB = [math]::Round($mainPriv + $wvPrivMb, 1)
      CPUCorePct      = $cpuPct
    }
    $samples += $row
    if ($sw.Elapsed.TotalSeconds -ge $deadline) { break }
    Start-Sleep -Seconds $SampleIntervalSec
  }
}

# Graceful close, then force kill if needed
$main = Get-Process -Id $proc.Id -ErrorAction SilentlyContinue
if ($main) {
  try { $main.CloseMainWindow() | Out-Null } catch {}
  for ($i = 0; $i -lt 25; $i++) {
    Start-Sleep -Milliseconds 200
    if (-not (Get-Process -Id $proc.Id -ErrorAction SilentlyContinue)) { break }
  }
  if (Get-Process -Id $proc.Id -ErrorAction SilentlyContinue) {
    Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
    if (-not $exitReason) { $exitReason = 'forced_kill_after_timeout' }
  }
}
Start-Sleep -Milliseconds 800
$leftover = Get-WebViewProcesses -Name $exeName
foreach ($w in $leftover) { Stop-Process -Id $w.Id -Force -ErrorAction SilentlyContinue }

if ($DataDir) {
  $env:TOOLBOX_DATA_DIR = $oldDataDir
}

$header = [pscustomobject]@{
  Exe            = $exeName
  Mode           = $Mode
  Tool           = $Tool
  StartupMs      = $startupMs
  WindowTitle    = $title
  DurationSec    = $DurationSec
  SampleSec      = $SampleIntervalSec
  ExitReason     = $exitReason
  LeftoverWV     = $leftover.Count
}
$header | Format-List | Out-String -Width 400 | Write-Output
$samples | Format-Table -AutoSize | Out-String -Width 400 | Write-Output

if ($CsvPath) {
  $csvDir = Split-Path -Parent $CsvPath
  if ($csvDir -and -not (Test-Path $csvDir)) { New-Item -ItemType Directory -Force -Path $csvDir | Out-Null }
  $samples | Export-Csv -Path $CsvPath -NoTypeInformation -Encoding UTF8
  Write-Output "CSV written: $CsvPath"
}
