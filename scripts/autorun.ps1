param(
    [switch]$SkipInstall
)

$ErrorActionPreference = "Stop"

$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$apiDir = Join-Path $root "API"
$requirements = Join-Path $apiDir "requirements.txt"

Write-Host "==> Root path: $root"

if (-not $SkipInstall) {
    Write-Host "==> Installing Python dependencies..."
    python -m pip install -r "$requirements"
}

Write-Host "==> Starting Detoxify API on port 8000..."
$apiProcess = Start-Process -FilePath "python" -ArgumentList "-m","uvicorn","run:app","--host","127.0.0.1","--port","8000","--workers","1" -WorkingDirectory "$apiDir" -PassThru

Start-Sleep -Seconds 2
if ($apiProcess.HasExited) {
    throw "Detoxify API gagal start. Cek dependensi Python/Detoxify."
}

Write-Host "==> Starting Dragonfly server..."
try {
    Push-Location "$root"
    go run .
}
finally {
    Pop-Location
    if (-not $apiProcess.HasExited) {
        Write-Host "==> Stopping Detoxify API..."
        Stop-Process -Id $apiProcess.Id -ErrorAction SilentlyContinue
    }
}
