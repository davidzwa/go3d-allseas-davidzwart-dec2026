
$ErrorActionPreference = "Stop"

# Configuration
$ApiUrl = "http://localhost:8080/api/print-file/upload"
$FilePath = Join-Path $PSScriptRoot "./sample-25mm_0.4n_0.2mm_PLA_MK4ISMMU3_5h59m.gcode"

if (-not (Test-Path -LiteralPath $FilePath -PathType Leaf)) {
    throw "G-code file not found: $FilePath"
}

Write-Host "G-code file: $FilePath" -ForegroundColor Green

# Upload
Add-Type -AssemblyName System.Net.Http

$Client = New-Object System.Net.Http.HttpClient
$Multipart = New-Object System.Net.Http.MultipartFormDataContent

try {
    $FileBytes = [System.IO.File]::ReadAllBytes($FilePath)

    $FileContent = New-Object System.Net.Http.ByteArrayContent(,$FileBytes)

    $FileContent.Headers.ContentType =
        [System.Net.Http.Headers.MediaTypeHeaderValue]::Parse("application/octet-stream")

    $Multipart.Add(
        $FileContent,
        "file",
        [System.IO.Path]::GetFileName($FilePath)
    )

    Write-Host "Uploading..." -ForegroundColor Cyan

    $Response = $Client.PostAsync(
        $ApiUrl,
        $Multipart
    ).GetAwaiter().GetResult()

    $Body = $Response.Content.ReadAsStringAsync().GetAwaiter().GetResult()

    if ($Response.IsSuccessStatusCode) {
        Write-Host "Upload successful!" -ForegroundColor Green
    }
    else {
        Write-Host "Upload failed: $([int]$Response.StatusCode)" -ForegroundColor Red
    }

    Write-Host $Body
}
finally {
    $Multipart.Dispose()
    $Client.Dispose()
}
