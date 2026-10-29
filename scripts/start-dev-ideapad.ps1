# Brings MindForge dev up with frontend + backend running natively on Windows (hot reload) and
# everything else on the ideapad dev box: a dev database, a throwaway Redis, the cluster's MinIO and
# Piston, labproxy, and the k3s API that the backend uses to start lab Pods. Nothing here touches the
# live release: the backend gets a namespace-scoped kubeconfig (mindforge-labs only) and its own database.
#
# One-time setup:
#   - `ssh ideapad` works non-interactively (key auth).
#   - C:\Users\jaisw\OneDrive\Documents\secrets\MF_IDEAPAD_KUBECONFIG holds the kubeconfig for the
#     mindforge-backend service account (30-day token; recreate with `kubectl create token`).
#
# Usage: powershell -ExecutionPolicy Bypass -File scripts\start-dev-ideapad.ps1
# (scripts\start-dev-native.ps1 is the WSL-cluster variant of the same idea.)

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
$boxHost = "ideapad"
$boxState = ".mindforge-dev-ideapad"
$kubeconfig = Join-Path $env:USERPROFILE "OneDrive\Documents\secrets\MF_IDEAPAD_KUBECONFIG"
$backendPort = 8080
$appOrigin = "http://localhost:3000"

if (-not (Test-Path $kubeconfig)) { throw "Missing $kubeconfig (see the header of this script)." }

function Invoke-Box([string]$command) {
    $out = & ssh -o BatchMode=yes $boxHost $command
    if ($LASTEXITCODE -ne 0) { throw "ssh $boxHost failed: $command" }
    return $out
}

Write-Host "-- Stopping leftovers from a previous run --" -ForegroundColor Cyan
Get-Process -Name server, air -ErrorAction SilentlyContinue | Stop-Process -Force
Get-NetTCPConnection -LocalPort 3000 -State Listen -ErrorAction SilentlyContinue |
    ForEach-Object { Stop-Process -Id $_.OwningProcess -Force }
Get-CimInstance Win32_Process -Filter "Name='ssh.exe'" |
    Where-Object { $_.CommandLine -match '16443:127\.0\.0\.1:6443' } |
    ForEach-Object { Stop-Process -Id $_.ProcessId -Force }

Write-Host "-- Building labproxy for the box (same code as this tree) --" -ForegroundColor Cyan
$labproxyBin = Join-Path $env:TEMP "mindforge-labproxy-linux"
Push-Location "$repoRoot\backend"
try {
    $env:GOOS = "linux"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
    go build -o $labproxyBin ./cmd/labproxy
    if ($LASTEXITCODE -ne 0) { throw "labproxy build failed" }
} finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
    Pop-Location
}
Invoke-Box "mkdir -p ~/$boxState" | Out-Null
& scp -q -o BatchMode=yes $labproxyBin "${boxHost}:$boxState/labproxy.new"
if ($LASTEXITCODE -ne 0) { throw "scp labproxy failed" }
Invoke-Box "cd ~/$boxState && mv -f labproxy.new labproxy && chmod 700 labproxy" | Out-Null
Remove-Item $labproxyBin -Force

Write-Host "-- Starting dev services on the box (database, Redis, forwards, labproxy) --" -ForegroundColor Cyan
# cmd's redirect feeds the script to ssh byte for byte; piping through PowerShell 5.1 would add a BOM.
cmd /c "ssh -o BatchMode=yes $boxHost ""APP_ORIGIN=$appOrigin bash -s"" < ""$repoRoot\scripts\ideapad-dev-services.sh"""
if ($LASTEXITCODE -ne 0) { throw "box services failed to start" }

Write-Host "-- Reading the box's env (kept in memory, never written here) --" -ForegroundColor Cyan
$boxEnv = @{}
foreach ($line in (Invoke-Box "cat ~/$boxState/env")) {
    $i = $line.IndexOf("=")
    if ($i -gt 0) { $boxEnv[$line.Substring(0, $i)] = $line.Substring($i + 1) }
}

Write-Host "-- Opening the tunnel (k3s API, Postgres, Redis, MinIO, Piston, labproxy) --" -ForegroundColor Cyan
$tunnelArgs = "-N -o BatchMode=yes -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 " +
    "-L 16443:127.0.0.1:6443 -L 15432:127.0.0.1:15432 -L 16379:127.0.0.1:16379 " +
    "-L 19000:127.0.0.1:19000 -L 12000:127.0.0.1:2000 -L 18081:127.0.0.1:18081 $boxHost"   # local 2000 is reserved on this PC
Start-Process ssh -ArgumentList $tunnelArgs -WindowStyle Hidden
Start-Sleep -Seconds 3
foreach ($p in 16443, 15432, 16379, 19000, 12000, 18081) {
    $ok = (Test-NetConnection -ComputerName 127.0.0.1 -Port $p -WarningAction SilentlyContinue).TcpTestSucceeded
    if (-not $ok) { Write-Warning "Port $p is not reachable yet - check ~/$boxState/*.log on the box" }
}

# backend/.env supplies everything the box does not (JWT, AI keys, ...); the box's values win for
# infrastructure. godotenv never overrides variables already in the environment, so setting them here
# means a stale backend/.env line can't point this run at the shared production database.
Get-Content "$repoRoot\backend\.env" | ForEach-Object {
    if ($_ -match '^([A-Z_][A-Z0-9_]*)=(.*)$') { Set-Item -Path "Env:$($Matches[1])" -Value $Matches[2] }
}
foreach ($k in $boxEnv.Keys) { Set-Item -Path "Env:$k" -Value $boxEnv[$k] }
$env:LABS_RUNTIME = "kubernetes"
$env:LABS_K8S_NAMESPACE = "mindforge-labs"
if (-not $env:PRESENCE_ID_SECRET) {
    # Signs guest ids on public pages; random per run is fine for dev (guests just get new ids).
    $bytes = New-Object byte[] 32
    [System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
    $env:PRESENCE_ID_SECRET = -join ($bytes | ForEach-Object { $_.ToString("x2") })
}
if (-not $env:DIGEST_UNSUBSCRIBE_SECRET) {
    # Signs the recap unsubscribe links; random per run is fine for dev (old dev links just stop working).
    $bytes = New-Object byte[] 32
    [System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
    $env:DIGEST_UNSUBSCRIBE_SECRET = -join ($bytes | ForEach-Object { $_.ToString("x2") })
}
$env:PISTON_URL = "http://127.0.0.1:12000"
$env:KUBECONFIG = $kubeconfig
$env:PORT = "$backendPort"
$env:FRONTEND_URL = $appOrigin
$env:TURNSTILE_SECRET_KEY = ""   # unset: the captcha is a no-op, and its site key is tied to the production domain

Write-Host "-- Starting backend (air hot-reload) in a new window --" -ForegroundColor Cyan
$airPath = Join-Path (go env GOPATH) "bin\air.exe"
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$repoRoot\backend'; & '$airPath' 2>&1 | Tee-Object -FilePath tmp\backend.log" -WindowStyle Normal   # tmp/ is air's gitignored build dir

# Process env outranks frontend/.env*.local, so these win over a stale .env.development.local.
# Next reads PORT too, so the backend's value must not leak into the frontend window.
$env:PORT = "3000"
$env:BACKEND_URL = "http://localhost:$backendPort"
$env:NEXT_PUBLIC_API_URL = "http://localhost:$backendPort"
$env:NEXT_PUBLIC_LAB_PROXY_URL = "ws://localhost:18081"
$env:NEXT_PUBLIC_LAB_IDE_PATH_MODE = "1"
$env:NEXT_PUBLIC_TURNSTILE_SITE_KEY = ""

Write-Host "-- Starting frontend (bun dev) in a new window --" -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$repoRoot\frontend'; bun run dev" -WindowStyle Normal

Write-Host ""
Write-Host "Backend:  http://localhost:$backendPort/health" -ForegroundColor Green
Write-Host "Frontend: $appOrigin" -ForegroundColor Green
Write-Host "(close a window, or Ctrl+C inside it, to stop that piece; kill the hidden ssh.exe to drop the tunnel)"
