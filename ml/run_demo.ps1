# TrustLayer laptop media demo
# From TrustLayerOS:  powershell -ExecutionPolicy Bypass -File ml\run_demo.ps1

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $Root

if (-not (Get-Command python -ErrorAction SilentlyContinue)) {
    Write-Error "Python is not on PATH. Install Python 3.11+ and retry."
}

if (-not (Test-Path ".venv")) {
    Write-Host "Creating virtualenv..."
    python -m venv .venv
}

$py = Join-Path $Root ".venv\Scripts\python.exe"
& $py -m pip install --upgrade pip
& $py -m pip install -r requirements.txt
& $py download_models.py

Write-Host ""
Write-Host "Starting ML service on http://127.0.0.1:8001/demo"
Write-Host "Leave this window open. Ctrl+C to stop."
Write-Host ""

Start-Process "http://127.0.0.1:8001/demo"
& $py -m uvicorn main:app --host 127.0.0.1 --port 8001
