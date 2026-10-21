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
if ($LASTEXITCODE -ne 0) {
    Write-Error "download_models.py failed. voice_wav2vec2.onnx is required before the demo starts."
}

Write-Host ""
Write-Host "Starting ML service on http://127.0.0.1:8001/demo"
Write-Host "Leave this window open. Ctrl+C to stop."
Write-Host ""
Write-Host "Presenter view: paste an API key and the camera fills the screen."
Write-Host "Face, voice, and AI checks run behind it. A fake or AI finding shows as a toast."
Write-Host "The button lab (scenes 1-4) is still at http://127.0.0.1:8001/demo?lab=1"
Write-Host "Attack demo (agent swarm blocks a login): http://127.0.0.1:8001/static/demo2.html"
Write-Host ""
Write-Host "Scene runs are logged only when the API is up:"
Write-Host "  docker compose up --build   (from the TrustLayerOS root)"
Write-Host "Then sign in to http://localhost:3000 as demo@trustlayer.local / trustlayer-demo"
Write-Host "to see each run under Sessions. To log into a different org, paste that org's"
Write-Host "public key into the demo page, or open /demo?key=tl_public_..."
Write-Host ""
Write-Host "NOTE: /demo is disabled when ENVIRONMENT=production."
Write-Host ""

$env:ENVIRONMENT = if ($env:ENVIRONMENT) { $env:ENVIRONMENT } else { "development" }
if ($env:ENVIRONMENT -eq "production") {
    Write-Error "Refusing to start the media demo with ENVIRONMENT=production."
}

Start-Process "http://127.0.0.1:8001/demo"
& $py -m uvicorn main:app --host 127.0.0.1 --port 8001
