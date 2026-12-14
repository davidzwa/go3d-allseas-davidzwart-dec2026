
$ErrorActionPreference = "Stop"

# Configuration
$ApiUrl = "http://localhost:8080/api/print-control/cancel"

$Client = New-Object System.Net.Http.HttpClient

Write-Host "Calling..." -ForegroundColor Cyan
$Response = $Client.PostAsync(
    $ApiUrl,
    $Multipart
).GetAwaiter().GetResult()

$Body = $Response.Content.ReadAsStringAsync().GetAwaiter().GetResult()

if ($Response.IsSuccessStatusCode) {
    Write-Host "Cancel successful!" -ForegroundColor Green
}
else {
    Write-Host "Cancel failed: $([int]$Response.StatusCode)" -ForegroundColor Red
}

Write-Host $Body