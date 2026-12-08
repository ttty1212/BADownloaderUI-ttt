#requires -Version 5.1
[CmdletBinding()]
param(
    [switch]$Full
)

$ErrorActionPreference = 'Stop'
$Root = Split-Path -Parent $PSScriptRoot
$Frontend = Join-Path $Root 'frontend'

function Invoke-Step {
    param(
        [Parameter(Mandatory = $true)][string]$Name,
        [Parameter(Mandatory = $true)][scriptblock]$Action
    )

    Write-Host ""
    Write-Host "==> $Name" -ForegroundColor Cyan
    & $Action
    if ($LASTEXITCODE -ne 0) {
        throw "$Name failed (exit code $LASTEXITCODE)"
    }
}

function Assert-Command {
    param([Parameter(Mandatory = $true)][string]$Name)

    if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
        throw "Required command not found: $Name"
    }
}

Assert-Command go
Assert-Command npm
if ($Full) {
    Assert-Command wails
}

Push-Location $Root
try {
    if (-not (Test-Path (Join-Path $Frontend 'node_modules'))) {
        Push-Location $Frontend
        try {
            Invoke-Step 'Install frontend dependencies' { npm install --no-audit --no-fund }
        }
        finally {
            Pop-Location
        }
    }

    Push-Location $Frontend
    try {
        Invoke-Step 'Build frontend' { npm run build }
    }
    finally {
        Pop-Location
    }

    Invoke-Step 'Go build' { go build ./... }
    Invoke-Step 'Go vet' { go vet ./... }
    Invoke-Step 'Go test' { go test -count=1 ./... }

    if ($Full) {
        Invoke-Step 'Wails build' { wails build }
    }

    Write-Host ""
    Write-Host "All checks passed." -ForegroundColor Green
}
finally {
    Pop-Location
}
