$ErrorActionPreference = "Stop"

Push-Location (Join-Path $PSScriptRoot "..")
try {
    go test -tags="integration,e2e" "-coverpkg=./..." "-coverprofile=coverage.out" "./..."
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    go tool cover "-func=coverage.out"
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    go tool cover "-html=coverage.out" "-o=coverage.html"
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    Write-Host "Coverage report: $((Resolve-Path coverage.html).Path)"
} finally {
    Pop-Location
}
