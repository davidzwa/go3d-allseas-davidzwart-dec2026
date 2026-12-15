$ErrorActionPreference = "Stop"

$ApiUrl = "http://localhost:8080/api/print-control/resume"
Add-Type -AssemblyName System.Net.Http
$Client = New-Object System.Net.Http.HttpClient

try {
    Write-Host "Calling..." -ForegroundColor Cyan
    $Response = $Client.PostAsync($ApiUrl, $null).GetAwaiter().GetResult()
    $Body = $Response.Content.ReadAsStringAsync().GetAwaiter().GetResult()

    if (-not $Response.IsSuccessStatusCode) {
        throw "Resume failed: $([int]$Response.StatusCode) $Body"
    }

    Write-Host "Resume successful!" -ForegroundColor Green
    Write-Host $Body
}
finally {
    $Client.Dispose()
}
