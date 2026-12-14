
$ErrorActionPreference = "Stop"

# Configuration
$ApiUrl = "http://localhost:8080/api/print-file/upload"
$FilePath = Join-Path $PSScriptRoot "../docs/drzak-na-sampon-25mm_0.4n_0.2mm_PLA_MK4ISMMU3_5h59m.gcode"

# Generate fake G-code if it doesn't exist
if (-not (Test-Path $FilePath)) {
    $GCode = @"
; Fake 3D printer test file
G21
G90
M82
M104 S200
M140 S60
G28
G1 Z0.2 F3000
G1 X10 Y10 F1500
G1 X100 Y10 E5
G1 X100 Y100 E10
G1 X10 Y100 E15
G1 X10 Y10 E20
M104 S0
M140 S0
M84
"@

    Set-Content -Path $FilePath -Value $GCode -Encoding ASCII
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
